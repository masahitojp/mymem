package p175

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p174"
	"sync/atomic"
	p "unsafe"
)

func Fn447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, b, e, E, F, G, K, L, l, n, c, o, N, O, P i
	var Q, q, r, R, S, f, T, s, t, V, w, W, X, g, x, Y i
	var y, Z, z, aa, A, ab, ac, ad, ae, k i
	var af, C, ag, ah, ai, aj j
	d = 0
	D = m.G0
	b = D - 272
	m.G0 = b
	if l0 == d {
		k = d
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if e != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	if E == 0 {
		k = d
		goto c
	}
d:
	base.MemoryFill(m, b+168, i(0), i(96))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4))) = F
	*I(p.Add(a, v(u(b))+160)) = 1
	*I(p.Add(a, v(u(b))+144)) = 2
	*I(p.Add(a, v(u(b))+132)) = l0 + 72
	*I(p.Add(a, v(u(b))+116)) = l0 + 588
	G = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+164)) = G
	K = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+124)) = K
	L = *I(p.Add(a, v(u(l0))+584))
	*I(p.Add(a, v(u(b))+108)) = L
	if e != 0 {
		goto e
	}
	l = l0 + 712
f:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	c = 0
	*I(p.Add(a, v(u(b))+156)) = c
	*I(p.Add(a, v(u(b))+136)) = c
	*I(p.Add(a, v(u(b))+120)) = c
	o = 8
	N = n<<(uint(o)%32) | i(u(n)>>(uint(o)%32))
	*H(p.Add(a, v(u(b))+142)) = h(N)
	*I(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+152)) = b + 142
	*I(p.Add(a, v(u(b))+168)) = b + 144
	*I(p.Add(a, v(u(b))+176)) = b + 124
	*I(p.Add(a, v(u(b))+180)) = b + 108
	*I(p.Add(a, v(u(b))+100)) = l0 + 624
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4))) = c
	O = *I(p.Add(a, v(u(l0))+620))
	*I(p.Add(a, v(u(b))+92)) = O
	P = *I(p.Add(a, v(u(l0))+672))
	*I(p.Add(a, v(u(b))+216)) = P
	Q = *I(p.Add(a, v(u(l0))+664))
	*I(p.Add(a, v(u(b))+208)) = Q
	af = *J(p.Add(a, v(u(l0))+688))
	C = 1000000000
	ag = base.I64_div_u_s(af, C)
	*J(p.Add(a, v(u(b))+192)) = ag
	ah = *J(p.Add(a, v(u(l0))+680))
	ai = base.I64_div_u_s(ah, C)
	*J(p.Add(a, v(u(b))+200)) = ai
	*I(p.Add(a, v(u(b))+212)) = b + 92
	*I(p.Add(a, v(u(b))+20)) = c
	q = *I(p.Add(a, v(u(l0))+660))
	if q == c {
		goto a
	}
	r = Fn5634(m, q, b+20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = r
	if r < 1 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+20))
	if S == 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+268)) = b + 12
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	if f != 0 {
		goto g
	}
	s = 0
h:
	*I(p.Add(a, v(u(b))+220)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	if t == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+68)) = t
	*I(p.Add(a, v(u(b))+72)) = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 736, 4)))
	*I(p.Add(a, v(u(b))+60)) = V
	*I(p.Add(a, v(u(b))+236)) = b + 60
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 740, 4)))
	if w == 0 {
		goto j
	}
	*J(p.Add(a, v(u(b))+224)) = base.I64_extend_i32_u(w)
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	*I(p.Add(a, v(u(b))+232)) = W
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 772, 4))))
	*J(p.Add(a, v(u(b))+240)) = aj
	X = *I(p.Add(a, v(u(l0))+748))
	*I(p.Add(a, v(u(b))+248)) = X
	g = 0
	x = *I(p.Add(a, v(u(l0))+752))
	if x == g {
		y = g
		goto k
	}
	*I(p.Add(a, v(u(b))+52)) = x
	*I(p.Add(a, v(u(b))+56)) = 0
	Y = *I(p.Add(a, v(u(l0))+756))
	*I(p.Add(a, v(u(b))+44)) = Y
	y = b + 44
k:
	*I(p.Add(a, v(u(b))+252)) = y
	Z = i(*B(p.Add(a, v(u(l0))+760)))
	*I(p.Add(a, v(u(b))+256)) = Z
	z = *I(p.Add(a, v(u(l0))+764))
	if z == 0 {
		A = g
		goto l
	}
	*I(p.Add(a, v(u(b))+36)) = z
	*I(p.Add(a, v(u(b))+40)) = 0
	aa = *I(p.Add(a, v(u(l0))+768))
	*I(p.Add(a, v(u(b))+28)) = aa
	A = b + 28
l:
	*I(p.Add(a, v(u(b))+260)) = A
	ab = Fn1124(m, b+160, l1, 9369728)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(b))+20))
	Fn3734(m, ad, 532274, 221)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	k = ab
c:
	m.G0 = b + 272
	return k
e:
	l = e + 12
	goto f
b:
	return 0
g:
	T = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, v(u(b))+88)) = 0
	*I(p.Add(a, v(u(b))+76)) = T
	*I(p.Add(a, v(u(b))+84)) = f
	s = b + 76
	goto h
}
func Fn466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, b, z, ab, ac, A, ad, ae, l, C, af, ag, ah, ai, D, aj i
	var ak, E, al, am, F, G, an, ao, f, d, n, g, ap, aq, k, ar i
	var o, q, r, H, K, L, N, O, s, as, at, au, P, av, aw, t i
	var Q, ax, ay, w, az, aA, aB, aC, R, aD, aE, aF, S, aG, T, aH i
	var aI, V, aJ, aK, aL, W, aM, aN, aO, aP, aQ, aR, x, aS, y, c i
	var e, X, aT, Y, aU, aV, Z, h i
	var aW, aX j
	_, _, _ = ay, aA, aN
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 1))))
	if ac&8 != 0 {
		goto d
	}
	A = *I(p.Add(a, u(z)))
	if A < 772 {
		goto d
	}
	if A == 65536 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	Fn456(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4))) = 1
	l = 0
	*I(p.Add(a, v(u(l0))+1880)) = l
	C = -1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 4)))
	ag = Fn716(m, l0, 20, 128, af, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		h = C
		goto c
	}
	ai = *I(p.Add(a, v(u(l1))+616))
	D = 0
	aj = Fn716(m, l0, 28, 128, ai, D, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		h = C
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, v(u(b))+12)) = E
	f = E
	d = 0
	n = 1
g:
	g = 0
	if f == g {
		c = g
		e = d
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if ap != aq {
		c = g
		e = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 620, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1844, 4)))
	if k != ar {
		c = g
		e = d
		goto b
	}
	o = 0
	if k == o {
		s = o
		goto h
	}
	q = f + 624
	r = l0 + 1848
	H = k
l:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != L {
		goto m
	}
	N = 1
	O = H + -1
	if O != 0 {
		q = q + N
		r = r + N
		H = O
		goto l
	}
	s = o
h:
	if s != 0 {
		c = g
		e = d
		goto b
	}
	if k != 0 {
		goto i
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	if as&1 == 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 523323, 665, 281657)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 80, 277, P, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = d
j:
	c = -1
	e = y
b:
	X = *I(p.Add(a, v(u(b))+12))
	if X == 0 {
		h = c
		goto c
	}
	Fn456(m, X)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 116, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 1))))
	if aV&8 != 0 {
		goto e
	}
	Z = *I(p.Add(a, u(Y)))
	if Z < 772 {
		goto e
	}
	if Z == 65536 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4))) = 0
e:
	if e != 0 {
		h = c
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4))) = 1
	h = c
c:
	m.G0 = b + 16
	return h
n:
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 523323, 618, 281657)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = 0
	Fn863(m, l0, 80, 786691, x, x)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = x
	goto j
d:
	al = Fn536(m, l0, l1, b+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch al {
	case 0, 1:
		goto n
	case 2, 3:
		goto o
	default:
	}
p:
	ao = *I(p.Add(a, v(u(b))+12))
	f = ao
	d = 0
	n = 1
	goto g
a:
	return 0
o:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if F == 0 {
		goto p
	}
	G = Fn461(m, l0, l1+44, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = G
	f = G
	d = 1
	n = 0
	goto g
m:
	s = K - L
	goto h
i:
	aW = Fn4041(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 696, 8)))
	if v(aW) <= v(aX) {
		goto q
	}
	Q = 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ax, i(96), 4))), base.Ui32(Q)))
	w = 0
	if n == w {
		goto r
	}
	c = w
	e = 0
	goto b
q:
	aC = *I(p.Add(a, v(u(l0))+220))
	R = aC & 512
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 772, 1))))
	if aD&1 == 0 {
		goto s
	}
	if R != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 523323, 683, 281657)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 40, 104, S, S)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = d
	goto j
r:
	az = *I(p.Add(a, v(u(l0))+2264))
	aA = Fn467(m, az, t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = w
	e = Q
	goto b
f:
	T = *I(p.Add(a, v(u(l0))+12))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 1))))
	if aI&8 != 0 {
		goto k
	}
	V = *I(p.Add(a, u(T)))
	if V < 772 {
		goto k
	}
	if V != 65536 {
		goto t
	}
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	Fn456(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+1880)) = aL
t:
	W = 1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aM, i(104), 4))), base.Ui32(W)))
	aO = *I(p.Add(a, v(u(l0))+1880))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 672, 4)))
	*I(p.Add(a, v(u(l0))+1968)) = aP
	h = W
	goto c
s:
	if R != 0 {
		c = g
		e = d
		goto b
	}
	goto f
	goto f
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, o, h, c, V, W, w, x, j, X, Y, y, Z, k, l, z i
	var A, C, D, b, aa, ab, ac, ad, q, ae, af, E, ag, r, F, ah i
	var G, H, d, e, J, K, L, n, N, ai, aj, O, ak, al, P, am i
	var an, Q, ao, ap, R, aq, f, ar, as, at, s, S, au, T, av, aw i
	var U, g i
	_ = ak
	t = -1
	if l1 == 0 {
		g = t
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	h = o&7 ^ 3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1008, 4)))
	if l3 == 0 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2444, 4)))
	j = V
g:
	if j != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 525115, 332, 297978)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	Fn654(m, l0, 80, 786691, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -2
b:
	return g
f:
	if c == 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+1004))
	w = W
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2448, 4))) = 0
	x = o + w
	*I(p.Add(a, v(u(l0))+2444)) = x
	j = x
	goto g
i:
	*I(p.Add(a, v(u(l0))+1004)) = h
	w = h
	goto j
h:
	k = o + h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2448, 4)))
	if l4 != 1 {
		goto c
	}
	if j == k {
		goto c
	}
	z = l + c
	if z == 0 {
		goto k
	}
	base.MemoryCopy(m, k, j, z)
k:
	*I(p.Add(a, v(u(l0))+1004)) = l + h
	*I(p.Add(a, v(u(l0))+2444)) = k
c:
	A = *I(p.Add(a, v(u(l0))+8))
	if A == 0 {
		b = l1
		goto l
	}
	if l3 == 0 {
		goto m
	}
	if c == 0 {
		g = t
		goto b
	}
m:
	if u(l1) < u(c) {
		goto n
	}
	C = c
o:
	if c != 0 {
		goto p
	}
	D = l1
q:
	b = D
l:
	if u(c) < u(b) {
		goto r
	}
	*I(p.Add(a, v(u(l0))+1008)) = c - b
	aa = *I(p.Add(a, v(u(l0))+2448))
	*I(p.Add(a, v(u(l0))+2448)) = aa + b
	ab = *I(p.Add(a, v(u(l0))+1004))
	*I(p.Add(a, v(u(l0))+1004)) = ab + b
	U = b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = U
	g = 1
	goto b
a:
	return 0
n:
	C = l1
	goto o
p:
	D = C
	goto q
r:
	ac = *I(p.Add(a, v(u(l0))+1000))
	ad = *I(p.Add(a, v(u(l0))+1004))
	q = ac - ad
	if u(b) <= u(q) {
		goto t
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 525115, 378, 297978)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = 0
	Fn654(m, l0, 80, 786691, E, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return -2
t:
	if u(b) < u(l2) {
		goto u
	}
	r = b
v:
	if u(r) < u(q) {
		goto w
	}
	F = q
x:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2464, 4)))
	if ah|A != 0 {
		goto y
	}
	G = b
z:
	H = m.G4
	d = b
	e = c
d:
	if u(d) <= u(e) {
		goto A
	}
	J = *I(p.Add(a, v(u(l0))+36))
	if J == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
	n = J
C:
	N = Fn1271(m, n, k+l+e, G-e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < N {
		goto D
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if aj&8 == 0 {
		goto E
	}
	O = *I(p.Add(a, v(u(l0))+36))
	if O != 0 {
		goto F
	}
	f = 0
e:
	*I(p.Add(a, v(u(l0))+1008)) = e
	ar = i(*B(p.Add(a, v(u(l0))+56)))
	if ar&16 == 0 {
		g = f
		goto b
	}
	as = *I(p.Add(a, v(u(l0))+8))
	if as != 0 {
		g = f
		goto b
	}
	if l != 0-e {
		g = f
		goto b
	}
	Fn661(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return f
u:
	r = l2
	goto v
w:
	F = r
	goto x
y:
	G = F
	goto z
A:
	*I(p.Add(a, v(u(l0))+1008)) = e - d
	av = *I(p.Add(a, v(u(l0))+1004))
	*I(p.Add(a, v(u(l0))+1004)) = av + d
	aw = *I(p.Add(a, v(u(l0))+2448))
	*I(p.Add(a, v(u(l0))+2448)) = aw + d
	U = d
	goto s
D:
	s = N + e
	if u(d) < u(s) {
		goto G
	}
	S = s
H:
	au = *I(p.Add(a, v(u(l0))+8))
	if au != 0 {
		goto I
	}
	T = d
J:
	d = T
	e = s
	goto d
K:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 525115, 427, 297978)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = 0
	Fn654(m, l0, 80, 211, R, R)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = -2
	goto e
E:
	P = 0
	am = Fn1277(m, n, 2, P, P)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto L
	}
	Q = -2
M:
	f = Q
	goto e
B:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	L = *I(p.Add(a, v(u(l0))+40))
	if L == K {
		goto K
	}
	n = L
	goto C
F:
	ak = Fn1260(m, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
	goto d
L:
	Q = -3
	goto M
G:
	S = d
	goto H
I:
	T = S
	goto J
}
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var g, aq, ar, U, as, z, at, au, V, av, A, W, X, aw, C, ax i
	var ay, Y, az, aA, Z, aB, aC, aD, aa, aE, e, D, E, b, aF, h i
	var aG, q, aH, t, c, aI, d, F, r, aJ, ab, ac, ad, w, j, G i
	var H, ae, aK, J, aL, aM, aN, af, ag, aO, aP, aQ, k, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, K, L, a3, f, a4, N, ah i
	var a5, O, a6, ai, aj, a7, P, Q, R, a8, S, a9, ak, ba, T, al i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, am, bk, bl, bm, bn, x, y i
	var l, n, o, bo, bp, an, bq, s, br, bs, ao, ap, bt, bu, bv i
	_, _, _ = aK, a7, ba
	if l0 == 0 {
		goto m
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 526117, 148, 239438)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 16, 786690, U, U)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 0
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if z != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 526117, 152, 239438)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 16, 125, V, V)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return 0
	}
a:
	return 0
o:
	A = 0
	W = *I(p.Add(a, v(u(l0))+12))
	if W == A {
		C = A
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if X == 0 {
		C = A
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	C = i(u(aw^-1)>>2) & 1
g:
	if C != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 526117, 157, 239438)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Y = 0
	Fn2574(m, 16, 159, Y, Y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return 0
p:
	if l1 != 0 {
		e = l1
		goto h
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Z = Fn1416(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if Z != 0 {
		e = Z
		goto h
	}
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 526117, 163, 239438)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 16, 524291, aa, aa)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return 0
h:
	D = 524291
	E = 172
	b = Fn1366(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = Fn1365(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = Fn1365(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if b == 0 {
		x = D
		y = E
		goto d
	}
	if h == 0 {
		x = D
		y = E
		goto d
	}
	if q == 0 {
		x = D
		y = E
		goto d
	}
	t = 524304
	c = Fn2036(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
	x = t
	y = 176
d:
	l = x
	n = y
	o = 0
b:
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 526117, n, 239438)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	an = 0
	Fn2574(m, 16, l, an, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	s = o
c:
	Fn1360(m, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn1360(m, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = 0
	ap = s
r:
	if e == l1 {
		goto s
	}
	Fn1420(m, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
s:
	Fn2033(m, ap)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn1360(m, q)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	return ao
q:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if d == 0 {
		l = t
		n = 181
		o = c
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = F + -1
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aJ&4 == 0 {
		goto t
	}
	ab = *I(p.Add(a, v(u(d))+8))
	ac = 0
	if ac < ab {
		goto u
	}
	ad = ac
v:
	w = 0
	j = w
	G = w
	H = w
	ae = w
w:
	if ad == j {
		goto x
	}
	aK = base.B2i32(r == j)
	if r == j {
		goto y
	}
	J = ae
z:
	aL = *I(p.Add(a, u(d)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+G)), 0, 4)))
	aN = Fn1357(m, aM)
	a = m.M
	if r == j {
		goto A
	}
	af = 0
B:
	j = j + 1
	G = G + 4
	H = (J^-1)&32 + H + af
	ae = J
	goto w
e:
	if k < 64 {
		s = c
		goto c
	}
	aR = Fn1391(m, b, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		s = c
		goto c
	}
	aT = Fn1391(m, h, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		s = c
		goto c
	}
	aV = Fn1391(m, q, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		s = c
		goto c
	}
i:
	if l4 == 0 {
		goto C
	}
	if l6 != 1 {
		goto D
	}
	aX = Fn3563(m, b, d, z, l4, l5, l7, l8, l9)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	K = aX
j:
	if K != 0 {
		goto E
	}
	l = 158
	n = 216
	o = c
	goto b
t:
	if F != 0 {
		goto F
	}
	k = 0
	goto e
u:
	ad = ab
	goto v
x:
	if F != 0 {
		goto G
	}
	ag = 0
H:
	k = ag
	goto e
y:
	J = -1
	goto z
A:
	af = aN
	goto B
G:
	ag = H
	goto H
F:
	aO = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+r<<2)), 0, 4)))
	aQ = Fn1357(m, aP)
	a = m.M
	k = aQ + r<<5
	goto e
I:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn1360(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn1360(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = h
	*I(p.Add(a, u(l2))) = b
	ao = 1
	ap = c
	goto r
k:
	l = 524291
	n = am
	o = c
	goto b
l:
	bi = Fn2075(m, g, b, b, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto I
	}
	am = 240
	goto k
C:
	a1 = Fn1680(m, b, d, 0, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	K = a1
	goto j
D:
	aZ = Fn1681(m, b, d, z, l4, l5, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	K = aZ
	goto j
E:
	L = 0
	a3 = m.G0
	f = a3 - 16
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if a4 != 0 {
		T = L
		goto f
	}
	N = *I(p.Add(a, v(u(b))+4))
	if N == 0 {
		T = L
		goto f
	}
	ah = *I(p.Add(a, u(b)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if a5 == L {
		goto J
	}
	O = 0
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = O
	a6 = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(f))+12)) = O ^ -1
	ai = 1
	if ai < N {
		goto L
	}
	aj = ai
M:
	a7 = *I(p.Add(a, v(u(f))+12))
	P = aj + -1
	Q = ah + 4
	R = a6 & 1
N:
	if P == 0 {
		T = R
		goto f
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if a8 != 0 {
		goto O
	}
	S = -1
P:
	*I(p.Add(a, v(u(f))+12)) = S
	a9 = *I(p.Add(a, v(u(f))+12))
	ak = -1
	*I(p.Add(a, v(u(f))+12)) = S ^ ak
	ba = *I(p.Add(a, v(u(f))+12))
	P = P + ak
	Q = Q + 4
	R = a9 & R
	goto N
Q:
	if T != 0 {
		goto i
	}
	al = 0
	bb = Fn2073(m, g, c, b, al, al, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto R
	}
	l = t
	n = 223
	o = c
	goto b
f:
	goto Q
J:
	O = -1
	goto K
L:
	aj = N
	goto M
O:
	S = 0
	goto P
R:
	bd = Fn2068(m, g, c, q, 0, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		l = t
		n = 228
		o = c
		goto b
	}
	bf = Fn1440(m, h, q, d, e)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		am = 233
		goto k
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bh == 0 {
		goto i
	}
	goto l
	goto l
}
func Fn2701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, P, Q, R, t, w, x, e, f, q, y, h, S, T, U i
	var z, V, W, X, Y, Z, A, B, C, k, g, j, r, D, aa, ab i
	var l, E, ac, ad, ae, af, ag, n, F, s, o, ah, G, H, ai, J i
	var aj, ak, al, am, an, K, L, ao, ap, aq, N, ar, as, at, au, c i
	var av, aw, O, ax i
	d = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4)))
	if P == 0 {
		c = d
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+496))
	if Q == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	e = b + 712
	f = b + 692
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 1 <= q {
		goto h
	}
	k = l1
	g = l2
	j = l3
	r = 0
i:
	if 16 <= u(j) {
		goto j
	}
	F = g
	s = r
k:
	o = j & 15
	if o == 0 {
		c = s
		goto a
	}
	if o == 0 {
		goto l
	}
	base.MemoryCopy(m, f, F, o)
l:
	*I(p.Add(a, u(e))) = o
	return s
m:
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Fn2573(m, 523884, 4026, 232667)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	O = 0
	Fn2574(m, 6, 162, O, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	return 0
a:
	return c
e:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 708, 4)))
	if 1 <= ah {
		goto n
	}
	K = 0
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 712, 4)))
	if L < 1 {
		goto p
	}
	ao = Fn4098(m, b+504, b+692, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+712)) = 0
p:
	aq = *I(p.Add(a, v(u(l0))+8))
	if aq != 0 {
		goto q
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4)))
	if N < 0 {
		c = d
		goto a
	}
	ar = Fn4103(m, b+504, b+660, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+500)) = 0
r:
	c = K
	goto a
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 708, 4)))
	t = l1 + R
	w = 0
	x = t - l2
	if base.B2i32(t != l2)&base.B2i32(w < l3)&(base.B2i32(u(x) < u(l3))|base.B2i32(u(w-l3) < u(x))) != 0 {
		goto m
	}
	e = b + 708
	f = b + 676
	goto g
h:
	y = f + q
	h = 16 - q
	if u(h) <= u(l3) {
		goto s
	}
	if l3 == 0 {
		goto t
	}
	base.MemoryCopy(m, y, l2, l3)
t:
	S = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = S + l3
	return 0
s:
	if h == 0 {
		goto u
	}
	base.MemoryCopy(m, y, l2, h)
u:
	if l1 != 0 {
		goto v
	}
	T = Fn4098(m, b+504, f, 16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = d
		goto a
	}
d:
	A = 0
	*I(p.Add(a, u(e))) = A
	B = 16
	if l1 != 0 {
		goto w
	}
	C = A
x:
	k = C
	g = l2 + h
	j = l3 - h
	r = B
	goto i
v:
	z = b + 504
	V = *I(p.Add(a, v(u(l0))+8))
	if V == 0 {
		goto y
	}
	W = Fn4101(m, z, f, l1, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto d
	}
	c = d
	goto a
b:
	return 0
y:
	Y = Fn4102(m, z, f, l1, 16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		c = d
		goto a
	}
	goto d
w:
	C = l1 + B
	goto x
j:
	if k != 0 {
		goto z
	}
	D = j & -16
	aa = Fn4098(m, b+504, g, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		n = D
		goto c
	}
	c = d
	goto a
c:
	F = g + n
	s = r + n
	goto k
z:
	l = j & -16
	E = b + 504
	ac = *I(p.Add(a, v(u(l0))+8))
	if ac == 0 {
		goto A
	}
	ad = Fn4101(m, E, g, k, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		n = l
		goto c
	}
	c = d
	goto a
A:
	af = Fn4102(m, E, g, k, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		c = d
		goto a
	}
	n = l
	goto c
n:
	G = b + 676
	H = b + 504
	ai = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(b))+708))
	if ai == 0 {
		goto B
	}
	aj = Fn4101(m, H, G, l1, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		c = d
		goto a
	}
C:
	an = *I(p.Add(a, v(u(b))+708))
	*I(p.Add(a, v(u(b))+708)) = 0
	K = an
	goto o
B:
	al = Fn4102(m, H, G, l1, J)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		c = d
		goto a
	}
	goto C
q:
	at = Fn4105(m, b+504, b+660, 16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 1 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+500)) = 0
	goto r
}
func Fn7745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, c, aq, ar, K, h, q, r, L, as, at, au, av, N, O, aw i
	var P, s, Q, R, j, t, w, T, ax, ay, az, aA, U, V, aB, W i
	var x, X, k, y, z, Y, aC, aD, aE, aF, Z, aa, aG, ab, A, l i
	var C, D, ac, aH, aI, aJ, aK, ad, ae, aL, af, E, ag, ah, ai, n i
	var aM, aN, aj, ak, F, o, e, g, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, al, a1, a2, a3, a4, a5, d, a6, a7, a8, G i
	var a9, am, ba, an, bb, bc, bd, be, bf, bg, H, bh, ao, bi, bj, bk i
	var bl, bm, bn, J, bo, f i
	_, _, _, _, _, _ = aq, aQ, a1, a3, bf, bk
	ap = m.G0
	c = ap - 208
	m.G0 = c
	aq = Fn2576(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l1
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(K)
	h = l1
	q = 1027874
	r = 5
m:
	L = 0
	if r == L {
		s = L
		goto c
	}
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	at = Fn3556(m, as)
	a = m.M
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	av = Fn3556(m, au)
	a = m.M
	N = at - av
	if N != 0 {
		s = N
		goto c
	}
	O = 0
	aw = i(*B(p.Add(a, u(h))))
	if aw == O {
		s = O
		goto c
	}
	P = 1
	h = h + P
	q = q + P
	r = r + -1
	goto m
a:
	return 0
b:
	m.G0 = c + 208
	return f
n:
	bk = Fn2580(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2573(m, 529383, 231, 293657)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 57, 223, J, J)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f = J
	goto b
h:
	ak = m.G4
	F = K
	o = c + 48
	e = 0
o:
	if e != 0 {
		goto i
	}
	if u(aj) <= u(F) {
		goto i
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 1))))
	if aO&1 == 0 {
		goto j
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aP == 47 {
		goto j
	}
	aQ = Fn2580(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 529383, 259, 293657)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = g
	Fn2574(m, 57, 219, 173282, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	f = 0
	goto b
p:
	if s != 0 {
		aj = 1
		goto h
	}
	Q = 2
	R = l1 + 5
	j = R
	t = 1089465
	w = Q
q:
	T = 0
	if w == T {
		x = T
		goto e
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	ay = Fn3556(m, ax)
	a = m.M
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aA = Fn3556(m, az)
	a = m.M
	U = ay - aA
	if U != 0 {
		x = U
		goto e
	}
	V = 0
	aB = i(*B(p.Add(a, u(j))))
	if aB == V {
		x = V
		goto e
	}
	W = 1
	j = j + W
	t = t + W
	w = w + -1
	goto q
c:
	goto p
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = ai
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	aN = aM | 1
	*B(p.Add(a, v(u(n))+4)) = b(aN)
	aj = ah
	goto h
r:
	X = l1 + 7
	k = X
	y = 1089346
	z = 10
s:
	Y = 0
	if z == Y {
		A = Y
		goto f
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aD = Fn3556(m, aC)
	a = m.M
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aF = Fn3556(m, aE)
	a = m.M
	Z = aD - aF
	if Z != 0 {
		A = Z
		goto f
	}
	aa = 0
	aG = i(*B(p.Add(a, u(k))))
	if aG == aa {
		A = aa
		goto f
	}
	ab = 1
	k = k + ab
	y = y + ab
	z = z + -1
	goto s
t:
	if x == 0 {
		goto r
	}
	ah = Q
	ai = R
	n = c + 48 | 8
	goto k
e:
	goto t
l:
	ah = 1
	ai = l1 + ag + -1
	n = c + 48
	goto k
u:
	l = X
	C = 1089853
	D = 1
v:
	ac = 0
	if D == ac {
		E = ac
		goto g
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aI = Fn3556(m, aH)
	a = m.M
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aK = Fn3556(m, aJ)
	a = m.M
	ad = aI - aK
	if ad != 0 {
		E = ad
		goto g
	}
	ae = 0
	aL = i(*B(p.Add(a, u(l))))
	if aL == ae {
		E = ae
		goto g
	}
	af = 1
	l = l + af
	C = C + af
	D = D + -1
	goto v
w:
	if A != 0 {
		goto u
	}
	ag = 17
	goto l
f:
	goto w
x:
	if E != 0 {
		goto n
	}
	ag = 8
	goto l
g:
	goto x
i:
	if e != 0 {
		goto y
	}
	a1 = Fn2580(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
j:
	aV = Fn9213(m, g, c+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if -1 < aV {
		al = g
		goto z
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 529383, 265, 293657)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(c))) = g
	Fn2574(m, 2, aZ, 1422028, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	al = 0
z:
	F = F + 1
	o = o + 8
	e = al
	goto o
y:
	a3 = Fn2578(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if a5&57344 != 16384 {
		goto A
	}
	d = Fn7746(m, 1, l1, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if d != 0 {
		goto B
	}
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 529383, 176, 215078)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 57, 524345, G, G)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = G
	goto b
A:
	H = Fn1313(m, e, 532646)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if H == 0 {
		goto C
	}
	ao = Fn7748(m, H, l1, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ao != 0 {
		f = ao
		goto b
	}
C:
	Fn1288(m, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
B:
	am = Fn3744(m, d+12, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = an
	if am != 0 {
		f = d
		goto b
	}
	if an == 0 {
		goto D
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 529383, 184, 215078)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, v(u(c))+32)) = e
	Fn2574(m, 2, bd, 1475513, c+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn7747(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
D:
	*I(p.Add(a, v(u(d))+16)) = 1
	f = d
	goto b
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, d, R, x, T, V, W, y, X, z, g, Y, Z, aa, ab, ac i
	var ad, c, f, ae, af, ag, ah, ai, h, A, k, aj, ak, al, am, an i
	var C, D, ao, ap, aq, l, ar, n, o, E, q, as, at, au, av, aw i
	var F, r, ax, ay, az, aA, aB, G, aC, aD, aE, aF, aG, H, J, K i
	var aH, aI, aJ, aK, L, s, aL, aM, aN, aO, aP, N, t, w, O, P i
	var e i
	var aQ j
	_, _, _ = R, aa, ac
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = Fn8422(m, d, l2+28)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 17640416
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if T == -1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = d + 4
	*I(p.Add(a, v(u(d))+8)) = d + 12
	Fn7918(m, 17640416, d+8, 3642)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
f:
	W = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	y = W + -1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = *I(p.Add(a, v(u(x))+8))
	if u((X-z)>>2) <= u(y) {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+y<<2)), 0, 4)))
	if g != 0 {
		goto h
	}
g:
	Fn8163(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ac = Fn8423(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l5 == l6 {
		e = l1
		goto b
	}
	c = l1
	f = l5
i:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 36, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, g, ae, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 37 {
		goto j
	}
	h = f + 1
	if h != l6 {
		goto k
	}
	if c != 0 {
		goto l
	}
	e = 0
b:
	m.G0 = d + 16
	return e
c:
	Z = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = Fn8423(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
a:
	return 0
m:
	e = w
	goto b
d:
	P = O + 1
	if P != l6 {
		c = w
		f = P
		goto i
	}
	goto m
j:
	if c != 0 {
		goto n
	}
	t = 0
e:
	w = t
	O = f
	goto d
k:
	D = 0
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	ap = *I(p.Add(a, u(g)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 36, 4)))
	l = m.T0[aq].(func(*base.Module, i, i, i) i)(m, g, ao, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	switch l&255 + -69 {
	case 0, 10:
		goto o
	default:
		H = h
		J = D
		K = l
	}
p:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, c, l2, l3, l4, K, J)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	w = aJ
	O = H
	goto d
l:
	A = i(*B(p.Add(a, u(f))))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if k != aj {
		*I(p.Add(a, v(u(c))+24)) = k + 1
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(A)
		e = c
		goto b
	}
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, c, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto q
	}
	C = c
r:
	e = C
	goto b
q:
	C = 0
	goto r
o:
	n = f + 2
	if n != l6 {
		goto s
	}
	o = 0
	if c == o {
		e = o
		goto b
	}
	E = i(*B(p.Add(a, u(f))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if q == as {
		goto t
	}
	*I(p.Add(a, v(u(c))+24)) = q + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(E)
u:
	F = i(*B(p.Add(a, u(h))))
	r = *I(p.Add(a, v(u(c))+24))
	ax = *I(p.Add(a, v(u(c))+28))
	if r == ax {
		goto v
	}
	*I(p.Add(a, v(u(c))+24)) = r + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(F)
	e = c
	goto b
s:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aD = *I(p.Add(a, u(g)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 36, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i) i)(m, g, aC, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = n
	J = l
	K = aF
	goto p
t:
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 52, 4)))
	av = m.T0[au].(func(*base.Module, i, i) i)(m, c, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		e = o
		goto b
	}
	goto u
v:
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, c, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == -1 {
		goto w
	}
	G = c
x:
	e = G
	goto b
w:
	G = 0
	goto x
n:
	L = i(*B(p.Add(a, u(f))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s != aL {
		*I(p.Add(a, v(u(c))+24)) = s + 1
		*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(L)
		t = c
		goto e
	}
	aM = *I(p.Add(a, u(c)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 52, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, c, L)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == -1 {
		goto y
	}
	N = c
z:
	t = N
	goto e
y:
	N = 0
	goto z
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, Y, y, Z, z, aa, ab, j, d, c, A, k, l, C, ac, D i
	var ad, n, o, ae, E, F, G, af, J, ag, K, f, q, L, N, r i
	var e, O, P, ah, Q, R, S, T, s, ai, U, aj, V, ak, t, w i
	var al, W, am, X, an, ao, x, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	if l7&2 == 0 {
		j = l0
		goto c
	}
	if 3 <= l4-l3 {
		goto e
	}
	return 1
c:
	if u(l1) <= u(j) {
		goto d
	}
	d = j
f:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if u(c) <= u(l6) {
		goto g
	}
	return 2
e:
	h = 1
	*I(p.Add(a, u(l5))) = l3 + h
	Y = 239
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Y)
	y = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = y + h
	Z = 187
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(Z)
	z = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = z + h
	aa = 191
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aa)
	ab = *I(p.Add(a, u(l2)))
	j = ab
	goto c
a:
	return g
d:
	g = 0
	goto a
g:
	if 127 < u(c) {
		goto h
	}
	A = 1
	k = *I(p.Add(a, u(l5)))
	if l4-k < A {
		g = A
		goto a
	}
	*I(p.Add(a, u(l5))) = k + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(c)
b:
	ao = *I(p.Add(a, u(l2)))
	x = ao + 2
	*I(p.Add(a, u(l2))) = x
	if u(x) < u(l1) {
		d = x
		goto f
	}
	goto d
h:
	if 2047 < u(c) {
		goto i
	}
	l = *I(p.Add(a, u(l5)))
	if 2 <= l4-l {
		goto j
	}
	return 1
i:
	if 55295 < u(c) {
		goto k
	}
	n = *I(p.Add(a, u(l5)))
	if 3 <= l4-n {
		goto l
	}
	return 1
j:
	C = 1
	*I(p.Add(a, u(l5))) = l + C
	ac = i(u(c)>>6) | 192
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ac)
	D = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = D + C
	ad = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ad)
	goto b
k:
	if 56319 < u(c) {
		goto m
	}
	K = 1
	if l1-d < 3 {
		g = K
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if f&64512 == 56320 {
		goto n
	}
	return 2
l:
	o = 1
	*I(p.Add(a, u(l5))) = n + o
	ae = i(u(c)>>12) | 224
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ae)
	E = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = E + o
	F = 63
	G = 128
	af = i(u(c)>>6)&F | G
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(af)
	J = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = J + o
	ag = c&F | G
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(ag)
	goto b
m:
	if 57344 <= u(c) {
		goto o
	}
	return 2
n:
	q = *I(p.Add(a, u(l5)))
	if l4-q < 4 {
		g = K
		goto a
	}
	L = c & 960
	N = 10
	if !(u(L<<(uint(N)%32)|c<<(uint(N)%32)&64512|f&1023+65536) <= u(l6)) {
		return 2
	}
	r = 2
	*I(p.Add(a, u(l2))) = d + r
	e = 1
	*I(p.Add(a, u(l5))) = q + e
	O = 6
	P = i(u(L)>>(uint(O)%32)) + e
	ah = i(u(P)>>(uint(r)%32)) | 240
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ah)
	Q = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = Q + e
	R = 4
	S = 48
	T = 15
	s = 128
	ai = P<<(uint(R)%32)&S | i(u(c)>>(uint(r)%32))&T | s
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ai)
	U = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = U + e
	aj = i(u(f)>>(uint(O)%32))&T | c<<(uint(R)%32)&S | s
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(aj)
	V = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = V + e
	ak = f&63 | s
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(ak)
	goto b
o:
	t = *I(p.Add(a, u(l5)))
	if !(3 <= l4-t) {
		return 1
	}
	w = 1
	*I(p.Add(a, u(l5))) = t + w
	al = i(u(c)>>12) | 224
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(al)
	W = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = W + w
	am = i(u(c)>>6) & 191
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(am)
	X = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = X + w
	an = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(an)
	goto b
}
func Fn8844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, c, E, g, F, G, H, h, l, aq, ar, K, L, N, as, at i
	var au, av, aw, ax, ay, O, P, d, Q, R, S, T, n, o, az, aA i
	var U, V, aB, aC, W, q, X, Y, Z, r, s, aD, aE, aa, ab, e i
	var aF, t, w, aG, ac, ad, ae, af, x, y, aH, aI, ag, ah, z, aJ i
	var aK, ai, f, aj, ak, al, am, A, C, aL, aM, an, ao, aN, aO, aP i
	var D, aQ, aR, aS, aT, aU, aV, aW j
	_, _, _ = as, aF, aJ
	ap = m.G0
	c = ap - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(g+5) <= u(F) {
		K = E
		L = g
		goto c
	}
	G = F << 1
	H = g + 997
	if u(H) < u(G) {
		goto d
	}
	h = H
e:
	*I(p.Add(a, v(u(l1))+8)) = h
	l = Fn9061(m, E, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(l1))+4))
	K = l
	L = ar
c:
	N = K + L
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 1028519, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = at
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 1028523, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N+4)), 0, 1))) = b(au)
	av = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = av + 5
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 28, 4)))
	m.T0[ax].(func(*base.Module, i, i))(m, c+8, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if v(D) < 4294967296 {
		goto f
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+4))
	d = base.I32_wrap_i64(j(v(D) >> 32))
	Q = P + d
	R = *I(p.Add(a, v(u(l1))+8))
	if u(Q) <= u(R) {
		U = O
		V = P
		goto g
	}
	S = R << 1
	T = Q + 992
	if u(T) < u(S) {
		goto h
	}
	n = T
i:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, O, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l1))+4))
	U = o
	V = aA
g:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, U+V, base.I32_wrap_i64(D), d)
j:
	aB = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aB + d
f:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(aC) < 2 {
		goto k
	}
	W = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	X = *I(p.Add(a, v(u(l1))+8))
	if u(q+29) <= u(X) {
		aa = W
		ab = q
		goto l
	}
	Y = X << 1
	Z = q + 1021
	if u(Z) < u(Y) {
		goto m
	}
	r = Z
n:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, W, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	aE = *I(p.Add(a, v(u(l1))+4))
	aa = s
	ab = aE
l:
	e = aa + ab
	aF = 0
	aQ = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aQ
	aR = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+21)), 0, 8))) = aR
	aS = *J(p.Add(a, k[2]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = aS
	aT = *J(p.Add(a, k[3]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = aT
	t = *I(p.Add(a, v(u(l1))+4))
	w = t + 29
	*I(p.Add(a, v(u(l1))+4)) = w
	aG = *I(p.Add(a, v(u(l0))+8))
	if aG != 2 {
		f = w
		goto o
	}
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, v(u(l1))+8))
	if u(t+51) <= u(ad) {
		ag = ac
		ah = w
		goto p
	}
	ae = ad << 1
	af = t + 1043
	if u(af) < u(ae) {
		goto q
	}
	x = af
r:
	*I(p.Add(a, v(u(l1))+8)) = x
	y = Fn9061(m, ac, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = y
	if y == 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(l1))+4))
	ag = y
	ah = aI
p:
	z = ag + ah
	aJ = 0
	aU = *J(p.Add(a, k[4]))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = aU
	aV = *J(p.Add(a, k[5]))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+14)), 0, 8))) = aV
	aW = *J(p.Add(a, k[6]))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8))) = aW
	aK = *I(p.Add(a, v(u(l1))+4))
	ai = aK + 22
	*I(p.Add(a, v(u(l1))+4)) = ai
	f = ai
o:
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, v(u(l1))+8))
	if u(f+1) <= u(ak) {
		an = aj
		ao = f
		goto s
	}
	al = ak << 1
	am = f + 993
	if u(am) < u(al) {
		goto t
	}
	A = am
u:
	*I(p.Add(a, v(u(l1))+8)) = A
	C = Fn9061(m, aj, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = C
	if C == 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(l1))+4))
	an = C
	ao = aM
s:
	aN = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(aN)
	aO = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aO + 1
k:
	m.G0 = c + 16
	return
b:
	Fn9185(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = G
	goto e
a:
	return
h:
	n = S
	goto i
m:
	r = Y
	goto n
q:
	x = ae
	goto r
t:
	A = al
	goto u
}
func Fn9636(m *base.Module) {
	a := m.M
	var F, b, w, c, G, H, e, x, K, f, y, L, g, h, N, l i
	var z, d, A, n, C, o, O, q, r, P, s, t, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, D, ah, ai i
	var aj, ak, E, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, T, V, X, Z, ab, ad, af, ah, aj, al, an, ap, ar, at, av
	_, _, _, _, _ = ax, az, aB, aE, aG
	F = m.G0
	b = F - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17708376, 4)))
	if w&768 == 512 {
		goto c
	}
	if w&256 == 0 {
		goto d
	}
	c = Fn9626(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	x = Fn64572(m, H, 65536, e, e)
	a = m.M
	if x == e {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 2
e:
	K = *I(p.Add(a, u(c)))
	f = 0
	y = Fn64572(m, K, 2, f, f)
	a = m.M
	if y == f {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 10108
f:
	L = *I(p.Add(a, u(c)))
	g = 0
	h = Fn64572(m, L, 512, g, g)
	a = m.M
	if h == g {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 6
	*I(p.Add(a, u(h))) = 224781
g:
	N = *I(p.Add(a, u(c)))
	l = 0
	z = Fn64572(m, N, 128, l, l)
	a = m.M
	if z == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 3683
h:
	d = 26
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 1))))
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
		goto i
	}
	o = n
j:
	O = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, O, 64, q, q)
	a = m.M
	if r == q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 25 - o
	*I(p.Add(a, u(r))) = o + 517038
k:
	P = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, P, 256, s, s)
	a = m.M
	if t == s {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 15
	*I(p.Add(a, u(t))) = 136078
l:
	Q = Fn9627(m, c, 10108, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	V = Fn9629(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 4193
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = -1073741820
	X = Fn9343(m, 6, b+28, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9343(m, 8, b+28, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9343(m, 7, b+28, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9343(m, 4, b+28, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9343(m, 11, b+28, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 4181
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = D
	ah = Fn9343(m, 13, b+28, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 4194
	aj = Fn9343(m, 14, b+28, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(b))+28)) = E
	al = Fn9343(m, 15, b+28, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9343(m, 1, b+28, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9343(m, 10, b+28, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 17696876, 0, 8))) = 0
	ar = 17696876
	as = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = as | 4
	at = 17696876
	au = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = au | 1
	av = 17696876
	aw = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = aw | 16384
	ax = 17696876
	ay = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = ay | 524288
	az = 17696876
	aA = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = aA | 512
	aB = 17696876
	aC = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = aC | 2048
	aD = i(*B(p.Add(a, k[9])))
	if aD&4 != 0 {
		goto n
	}
	aE = 17696876
	aF = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = aF | 2
n:
	aG = Fn9569(m, 2, 17696876, 0)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	o = d
	goto j
m:
	S = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn9629(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
}
func Fn12138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ac, c, ad, y, ae, af, g, ag, ah, z, ai, aj, ak, A, C i
	var al, am, D, an, ao, E, ap, h, d, F, aq, ar, as, at, au, av i
	var G, aw, ax, H, ay, k, az, aA, aB, K, aC, aD, L, aE, l, n i
	var N, aF, aG, aH, O, aI, aJ, P, aK, o, aL, q, aM, aN, aO, r i
	var Q, R, s, S, e, T, aP, U, aQ, aR, t, V, aS, aT, aU, W i
	var aV, w, aW, aX, X, aY, f, aZ, Y, a0 i
	var Z, aa, ab, a1 j
	x = 0
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(x)
	*I(p.Add(a, v(u(c))+24)) = x
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 144, 4)))
	g = m.T0[af].(func(*base.Module, i, i) i)(m, y, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = m.G1
	z = ah + 384
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8964, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 72, 4)))
	if ak != 3 {
		goto g
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A == 0 {
		goto h
	}
b:
	f = 0
a:
	aZ = i(*B(p.Add(a, v(u(c))+28)))
	if aZ != 1 {
		goto i
	}
	Y = 0
	*I(p.Add(a, v(u(c))+24)) = Y
	*B(p.Add(a, v(u(c))+28)) = b(Y)
	a0 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, a0)
	a = m.M
i:
	m.G0 = c + 32
	return f
c:
	aW = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aX != 1 {
		goto j
	}
	X = 0
	*I(p.Add(a, v(u(c))+24)) = X
	*B(p.Add(a, v(u(c))+28)) = b(X)
	aY = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aY)
	a = m.M
j:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	return 0
h:
	aT = *I(p.Add(a, v(u(l0))+44))
	aU = i(*B(p.Add(a, v(u(l0))+40)))
	if aU != 1 {
		goto k
	}
	W = 0
	*I(p.Add(a, v(u(l0))+36)) = W
	*B(p.Add(a, v(u(l0))+40)) = b(W)
	aV = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aV)
	a = m.M
k:
	w = 0
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+28)) = w
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aT
	f = l0 + 24
	goto a
g:
	C = *I(p.Add(a, v(u(l0))+116))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 106, 1))))
	if am != 1 {
		goto l
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D != 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(l0))+44))
	ao = i(*B(p.Add(a, v(u(l0))+40)))
	if ao != 1 {
		goto m
	}
	E = 0
	*I(p.Add(a, v(u(l0))+36)) = E
	*B(p.Add(a, v(u(l0))+40)) = b(E)
	ap = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ap)
	a = m.M
m:
	h = 0
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = an
	f = l0 + 24
	goto a
l:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 132, 4)))
	Z = m.T0[ar].(func(*base.Module, i) j)(m, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = *I(p.Add(a, u(z)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8964, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 72, 4)))
	if av != 3 {
		goto n
	}
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(l0))+44))
	ax = i(*B(p.Add(a, v(u(l0))+40)))
	if ax != 1 {
		goto o
	}
	H = 0
	*I(p.Add(a, v(u(l0))+36)) = H
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	ay = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ay)
	a = m.M
o:
	k = 0
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	*I(p.Add(a, v(u(l0))+36)) = k
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aw
	f = l0 + 24
	goto a
n:
	az = *I(p.Add(a, v(u(l0))+116))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 106, 1))))
	if aB != 1 {
		goto p
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+44))
	aD = i(*B(p.Add(a, v(u(l0))+40)))
	if aD != 1 {
		goto q
	}
	L = 0
	*I(p.Add(a, v(u(l0))+36)) = L
	*B(p.Add(a, v(u(l0))+40)) = b(L)
	aE = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aE)
	a = m.M
q:
	l = 0
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aC
	f = l0 + 24
	goto a
p:
	n = l0 + 164
	N = *I(p.Add(a, v(u(g))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(N) < u(aF) {
		goto d
	}
	aG = Fn28750(m, n, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG == 0 {
		goto d
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(l0))+44))
	aJ = i(*B(p.Add(a, v(u(l0))+40)))
	if aJ != 1 {
		goto r
	}
	P = 0
	*I(p.Add(a, v(u(l0))+36)) = P
	*B(p.Add(a, v(u(l0))+40)) = b(P)
	aK = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aK)
	a = m.M
r:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aI
	f = l0 + 24
	goto a
d:
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*I(p.Add(a, v(u(l0))+168)) = d
	aL = *I(p.Add(a, u(g)))
	q = *I(p.Add(a, v(u(l0))+164))
	if q != 0 {
		goto s
	}
	r = 0
e:
	if d < 1 {
		goto t
	}
	aa = base.I64_extend_i32_s(d) << 3
	if v(aa) < v(Z) {
		goto u
	}
	ab = Z
v:
	Q = base.I32_wrap_i64(ab)
	R = Q & 7
	s = i(u(Q) >> 3)
	S = aL + s
	e = 0
w:
	if d <= s+e+1 {
		goto x
	}
	T = S + e
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	U = 8
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+1)), 0, 1))))
	t = i(u((aP<<(uint(U)%32)|aQ)<<(uint(R)%32)) >> (uint(U) % 32))
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 1))) = b(t)
	V = e + 1
	if d != V {
		e = V
		goto w
	}
t:
	aS = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aS)
	f = n
	goto a
s:
	aM = *I(p.Add(a, v(u(l0))+176))
	if u(aM) <= u(d) {
		r = q
		goto e
	}
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 1))) = b(aN)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	r = aO
	goto e
u:
	ab = aa
	goto v
x:
	if s^-1+d != e {
		t = 0
		goto f
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+e)), 0, 1))))
	t = aR << (uint(R) % 32)
	goto f
}
func Fn12252(m *base.Module, l0 int32) int64 {
	a := m.M
	var ab, c, ac, L, ad, ae, af, ag, ah, ai, f, aj, ak, g, al, l i
	var N, O, am, t, q, P, Q, R, an, ao, ap, aq, ar, w, as, e i
	var at, au, av, aw, ax, ay, az, aA, x, aB, T, y, z, d, A, aC i
	var n, U, V, aD, o, W, C, aE, G, r, aF, J, aG, D, aH, s i
	var X, aI, E, aJ, K, Y, aK, Z, aL, aM, aN, aO, aP, aQ i
	var aa, F j
	ab = m.G0
	c = ab - 608
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, L, l0+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	ai = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	aj = Fn12244(m, c+400, af)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		F = 0
		goto b
	}
	base.MemoryFill(m, c+6, i(0), i(393))
	g = c + 6
	al = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(al)
	l = 0
j:
	N = g + l
	if l == 192 {
		goto k
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[10]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N+7)), 0, 1))) = b(O)
	if O != 0 {
		l = l + 1
		goto j
	}
l:
	*H(p.Add(a, v(u(g))+2)) = h(l)
	t = 0
	q = l + 8
m:
	P = g + q
	if t == 192 {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+400+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(Q)
	R = 1
	if Q != 0 {
		t = t + R
		q = q + R
		goto m
	}
o:
	ao = q + -5
	*H(p.Add(a, u(g))) = h(ao)
	ap = i(*H(p.Add(a, v(u(g))+2)))
	aq = q - ap + -8
	*H(p.Add(a, v(u(g))+4)) = h(aq)
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))))
	w = Fn9782(m, c+596, c+12, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = Fn12246(m, f+4376, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < au {
		goto p
	}
	av = *I(p.Add(a, u(w)))
	aw = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
p:
	if e != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = 0
	*I(p.Add(a, v(u(c))+596)) = 9912568
	ax = Fn15038(m, f+776, c+6, c+596)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto r
	}
	az = *I(p.Add(a, v(u(c))+600))
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(az == 0))
r:
	F = 0
b:
	m.G0 = c + 608
	return F
a:
	return 0
k:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N+7)), 0, 1))) = b(am)
	goto l
n:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(an)
	goto o
q:
	aA = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aA)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	T = aB + -1
	*I(p.Add(a, v(u(x))+4)) = T
	aa = 1
	if T != 0 {
		F = aa
		goto b
	}
	y = *I(p.Add(a, v(u(e))+4))
	z = *I(p.Add(a, u(e)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4380, 4)))
	A = base.I32_popcnt(d)
	if 1 < u(A) {
		goto s
	}
	n = (d + -1) & y
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 4)))
	V = U + n<<2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	o = aD
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W != e {
		o = W
		goto t
	}
	if o == f+4388 {
		goto u
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(A) {
		goto v
	}
	G = C & (d + -1)
d:
	if G == n {
		D = z
		goto w
	}
u:
	if z == 0 {
		goto x
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(A) {
		goto y
	}
	J = r & (d + -1)
e:
	if J == n {
		s = r
		X = z
		goto f
	}
x:
	*I(p.Add(a, u(V))) = 0
	aG = *I(p.Add(a, u(e)))
	D = aG
w:
	if D != 0 {
		goto z
	}
	K = 0
g:
	*I(p.Add(a, u(o))) = K
	Y = 0
	*I(p.Add(a, u(e))) = Y
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4396, 4)))
	*I(p.Add(a, v(u(f))+v(k[12]))) = aK + -1
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))) = b(Z)
	*I(p.Add(a, v(u(c))+596)) = Y
	*I(p.Add(a, v(u(c))+600)) = f + 4392
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+600)), 4, 1))))
	if aL != Z {
		goto h
	}
	aM = i(*S(p.Add(a, v(u(e))+19)))
	if -1 < aM {
		goto h
	}
	aN = *I(p.Add(a, v(u(e))+8))
	aO = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
h:
	Fn9058(m, e)
	a = m.M
	aP = *I(p.Add(a, u(x)))
	Fn15025(m, f+776, 2, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn9058(m, x)
	a = m.M
	F = aa
	goto b
s:
	if u(y) < u(d) {
		n = y
		goto c
	}
	aC = base.I32_rem_u_s(y, d)
	n = aC
	goto c
f:
	if 1 < u(A) {
		goto A
	}
	E = s & (d + -1)
i:
	if E == n {
		K = X
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U+E<<2)), 0, 4))) = o
	aJ = *I(p.Add(a, u(e)))
	K = aJ
	goto g
v:
	if u(C) < u(d) {
		G = C
		goto d
	}
	aE = base.I32_rem_u_s(C, d)
	G = aE
	goto d
y:
	if u(r) < u(d) {
		J = r
		goto e
	}
	aF = base.I32_rem_u_s(r, d)
	J = aF
	goto e
z:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	s = aH
	X = D
	goto f
A:
	if u(s) < u(d) {
		E = s
		goto i
	}
	aI = base.I32_rem_u_s(s, d)
	E = aI
	goto i
}
func Fn12350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, V, d, r, W, g, X, n, Y, Z, aa, y, ab, ac, ad, ae i
	var af, ag, z, ah, ai, aj, A, k, ak, al, s, am, C, D, E, o i
	var t, an, F, ao, ap, aq, G, K, c, ar, as, q, at, L, au, w i
	var av, N, aw, O, ax, P, l, Q, ay, az, e i
	var R, S, aA, f, T, x, aB j
	U = 0
	V = m.G0
	d = V - 480
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 475, 1))) = b(U)
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(d))+56)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(d))+8)) = S
	*J(p.Add(a, v(u(d))+16)) = R
	*J(p.Add(a, v(u(d))+48)) = S
	Fn22975(m, d+64, d+16, d+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+40)) = 9913400
	*I(p.Add(a, v(u(d))+36)) = 6325
	g = Fn9012(m, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l1
	*I(p.Add(a, u(g))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d + 475
	*I(p.Add(a, v(u(g))+8)) = d + 476
	*I(p.Add(a, v(u(d))+28)) = g
	n = 0
	Fn12352(m, d+46, d+64, r, d+28, n, n, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	ae = i(*B(p.Add(a, v(u(d))+47)))
	af = i(*B(p.Add(a, v(u(d))+46)))
	ag = *I(p.Add(a, v(u(d))+40))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if z == 0 {
		goto f
	}
	ah = *I(p.Add(a, v(u(d))+28))
	m.T0[z].(func(*base.Module, i))(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
f:
	A = 1
	if (ae^A|af)&A != 0 {
		e = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	if l4 == 0 {
		goto c
	}
	ak = i(*B(p.Add(a, v(u(d))+475)))
	if ak&1 != 0 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	*I(p.Add(a, v(u(k))+52)) = al | 16
c:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1040, 1))) = b(s)
	am = *I(p.Add(a, v(u(k))+76))
	if am == s {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 524, 4)))
	E = *I(p.Add(a, v(u(k))+64))
	if D == E {
		goto d
	}
	o = D
	t = C
h:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 488, 1))))
	F = 4
	ao = an | F
	*B(p.Add(a, v(u(t))+488)) = b(ao)
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 1))))
	aq = ap | F
	*B(p.Add(a, v(u(o))+56)) = b(aq)
	G = *I(p.Add(a, v(u(o))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 524, 4)))
	if K != E {
		o = K
		t = G
		goto h
	}
d:
	c = Fn9798(m, 632)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		e = s
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 476, 4)))
	q = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	at = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	L = 15060140
	*I(p.Add(a, v(u(c))+44)) = L
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = L
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	au = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(au)
	*H(p.Add(a, v(u(c))+96)) = h(q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	w = 1
	*B(p.Add(a, v(u(c))+76)) = b(w)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(w)
	*J(p.Add(a, v(u(c))+56)) = f
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto i
	}
	N = 3
j:
	*I(p.Add(a, v(u(c))+52)) = N
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = T
	aw = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = ax
	*I(p.Add(a, v(u(O))+8)) = c
	*I(p.Add(a, u(c))) = 9829064
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	P = 1
	*I(p.Add(a, v(u(c))+136)) = P
	*B(p.Add(a, v(u(c))+132)) = b(P)
	l = 0
	*I(p.Add(a, v(u(c))+128)) = l
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(l)
	*B(p.Add(a, v(u(c))+200)) = b(l)
	*I(p.Add(a, v(u(c))+196)) = l
	*I(p.Add(a, v(u(c))+192)) = 15060140
	*J(p.Add(a, v(u(c))+184)) = x
	*I(p.Add(a, v(u(c))+160)) = as
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	Q = *I(p.Add(a, v(u(d))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = Q
	aB = *J(p.Add(a, v(u(d))+68))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = aB
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = ay
	switch Q {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		e = c
	}
b:
	m.G0 = d + 480
	return e
a:
	return 0
e:
	Z = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if y == 0 {
		goto o
	}
	ab = *I(p.Add(a, v(u(d))+28))
	m.T0[y].(func(*base.Module, i))(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
p:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = w
	goto j
n:
	base.MemoryCopy(m, c+236, d+80, i(392))
	e = c
	goto b
m:
	base.MemoryCopy(m, c+236, d+80, i(200))
	e = c
	goto b
l:
	base.MemoryCopy(m, c+236, d+80, i(228))
	e = c
	goto b
k:
	az = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = az
	e = c
	goto b
}
func Fn15027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var au, c, k, U, av, W, aw, ax, X, Y, Z, ay, aa, ab, ac, ad i
	var az, aA, ae, af, aB, aC, aD, aE, ag, q, ah, s, r, aF, l, e i
	var aG, aH, aI, aJ, aK, aL, aM, y, z, A, C, ai, aj, D, aN, aO i
	var aP, aQ, E, f, aR, aS, aT, aU, aV, aW, aX, g, d, ak, aY, aZ i
	var a0, a1, F, G, K, al, am, L, a2, a3, a4, a5, a6, a7, N, a8 i
	var a9, O, ba, bb, bc, bd, be, bf, bg, an, bh, bi, bj, n, bk, bl i
	var o, ao, ap, aq, P, bm, bn, ar, as, bo, Q, R, t, bp, S, w i
	var bq, br, at, T, bs, bt, bu, x i
	var bv, bw, bx j
	_, _, _, _, _, _, _, _, _ = aG, aJ, aR, aU, bf, bi, bj, br, bw
	au = m.G0
	c = au - 432
	m.G0 = c
	base.MemoryFill(m, c+16, i(0), i(405))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 536, 4)))
	av = *I(p.Add(a, v(u(l1))+20))
	W = 1
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+av<<(uint(W)%32))), 0, 2))))
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+l2<<(uint(W)%32))), 0, 2))))
	if (aw^-1)&ax == 0 {
		x = 0
		goto a
	}
	X = i(*B(p.Add(a, v(u(k))+6)))
	if u(X+-5) < 4 {
		goto j
	}
	if X != 15 {
		goto k
	}
j:
	Y = i(*H(p.Add(a, u(k))))
	Z = i(*H(p.Add(a, v(u(k))+4)))
	ab = Y
	ac = Z
	ad = Y + Z + 1
l:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	aA = *I(p.Add(a, v(u(l0))+84))
	ae = ad & 65535
	if ae == 0 {
		goto m
	}
	base.MemoryCopy(m, c+34, k+6, ae)
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(ab)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 2))) = h(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = 3765
	*I(p.Add(a, v(u(c))+424)) = 512374
	*I(p.Add(a, v(u(c))+24)) = 0
	af = 1
	*I(p.Add(a, v(u(c))+12)) = af
	*I(p.Add(a, v(u(c))+8)) = l2
	aB = i(*H(p.Add(a, v(u(k))+2)))
	*H(p.Add(a, v(u(c))+30)) = h(aB)
	aC = Fn15017(m, l0, c+8, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	if aC != 0 {
		x = af
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+92))
	ag = *I(p.Add(a, v(u(c))+24))
	q = l0 + 84
	ah = q
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if s == 0 {
		goto e
	}
	if s == aA {
		goto e
	}
	if s != ag {
		ah = s + 4
		goto n
	}
o:
	l = *I(p.Add(a, v(u(l1))+28))
	e = l + 396
	aG = Fn9546(m, e)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if aH == 0 {
		goto p
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	*I(p.Add(a, v(u(e))+76)) = aI + 1
q:
	aJ = Fn9522(m, l+420, e)
	a = m.M
	aK = *I(p.Add(a, v(u(e))+72))
	if aK != 0 {
		goto q
	}
	aL = *I(p.Add(a, v(u(e))+76))
	*I(p.Add(a, v(u(e))+76)) = aL + -1
p:
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(aM)
	y = l + 488
	z = *I(p.Add(a, v(u(c))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	C = *I(p.Add(a, v(u(z))+12))
	if C == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4))) = A
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	aj = l + 492
t:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if D == 0 {
		goto u
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if aN != ai {
		aj = D + 12
		goto t
	}
v:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 524, 4)))
	*I(p.Add(a, v(u(l))+524)) = aQ + -1
	g = e
	d = l
	ak = 0
w:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aY != 1 {
		goto x
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	a0 = *I(p.Add(a, v(u(l1))+20))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(aZ+a0<<3)), 112, 8)))
	bw = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(528), 8))), base.Ui64(0-bv)))
	a1 = 0
	*B(p.Add(a, v(u(l1))+32)) = b(a1)
f:
	N = *I(p.Add(a, v(u(d))+488))
	*I(p.Add(a, v(u(l1))+16)) = N
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, v(u(l1))+12)) = a8
	*I(p.Add(a, v(u(l1))+20)) = l2
	*I(p.Add(a, v(u(d))+488)) = l1 + 12
	a9 = i(*H(p.Add(a, v(u(d))+496)))
	O = 1
	ba = i(j(a9) | j(O<<(uint(l2)%32)))
	*H(p.Add(a, v(u(d))+496)) = h(ba)
	bb = *I(p.Add(a, v(u(d))+524))
	*I(p.Add(a, v(u(d))+524)) = bb + O
	*I(p.Add(a, u(N))) = l1
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	if bc != O {
		goto y
	}
	bd = 0
	*B(p.Add(a, v(u(g))+80)) = b(bd)
	be = *I(p.Add(a, v(u(g))+76))
	if be != 0 {
		goto g
	}
b:
	bj = Fn9550(m, g)
	a = m.M
	n = *I(p.Add(a, v(u(c))+24))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 33, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))) = b(bk)
	if ak != 0 {
		x = 0
		goto a
	}
	bl = m.G0
	o = bl - 16
	m.G0 = o
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	ap = ao + -1
	*I(p.Add(a, v(u(q))+32)) = ap
	aq = *I(p.Add(a, v(u(n))+8))
	P = *I(p.Add(a, v(u(n))+4))
	if P == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = aq
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = P
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 4, 4)))
	if bm != n {
		goto A
	}
	bn = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 4))) = bn
A:
	ar = *I(p.Add(a, v(u(q))+24))
	if u(ap) < u(ar+-1) {
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	if ao != ar {
		goto B
	}
	Fn15029(m, as)
	a = m.M
c:
	m.G0 = o + 16
	at = 0
	T = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 4))) = at
	bs = *I(p.Add(a, u(T)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	m.T0[bt].(func(*base.Module, i))(m, T)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	x = at
a:
	m.G0 = c + 432
	return x
k:
	ay = i(*H(p.Add(a, v(u(k))+4)))
	aa = i(*H(p.Add(a, u(k))))
	ab = aa
	ac = ay
	ad = aa
	goto l
d:
	return 0
h:
	E = *I(p.Add(a, v(u(l1))+28))
	f = E + 396
	aR = Fn9546(m, f)
	a = m.M
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if aS == 0 {
		goto C
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	*I(p.Add(a, v(u(f))+76)) = aT + 1
D:
	aU = Fn9522(m, E+420, f)
	a = m.M
	aV = *I(p.Add(a, v(u(f))+72))
	if aV != 0 {
		goto D
	}
	aW = *I(p.Add(a, v(u(f))+76))
	*I(p.Add(a, v(u(f))+76)) = aW + -1
C:
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(aX)
	g = f
	d = E
	ak = 1
	goto w
e:
	r = aE
E:
	if r == 0 {
		goto h
	}
	if r == az {
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if base.B2i32(r == ag) == 0 {
		r = aF
		goto E
	}
	goto o
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = A
	goto s
u:
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 2))))
	aP = aO & base.I32_rotl(i(-2), ai)
	*H(p.Add(a, v(u(y))+8)) = h(aP)
	goto v
x:
	F = d + 488
	G = *I(p.Add(a, v(u(l1))+16))
	K = *I(p.Add(a, v(u(l1))+12))
	if K == 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4))) = G
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = K
	al = *I(p.Add(a, v(u(l1))+20))
	am = d + 492
H:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if L == 0 {
		goto I
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	if a2 != al {
		am = L + 12
		goto H
	}
J:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	a6 = *I(p.Add(a, v(u(l1))+20))
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(a5+a6<<3)), 112, 8)))
	if bx != 0 {
		goto f
	}
	a7 = *I(p.Add(a, v(u(d))+524))
	*I(p.Add(a, v(u(d))+524)) = a7 + -1
	goto f
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	goto G
I:
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 2))))
	a4 = a3 & base.I32_rotl(i(-2), al)
	*H(p.Add(a, v(u(F))+8)) = h(a4)
	goto J
g:
	bi = Fn9517(m, g+24)
	a = m.M
	goto b
y:
	bf = Fn9546(m, g)
	a = m.M
	bg = *I(p.Add(a, v(u(g))+72))
	an = bg + -1
	*I(p.Add(a, v(u(g))+72)) = an
	if an != 0 {
		goto b
	}
	bh = *I(p.Add(a, v(u(g))+76))
	if bh == 0 {
		goto b
	}
	goto g
B:
	bo = *I(p.Add(a, v(u(n))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = bo
	Fn15030(m, o+8, as, o+4)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if Q == R {
		w = Q
		goto i
	}
	t = Q
K:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if bp == n {
		w = t
		goto i
	}
	S = *I(p.Add(a, u(t)))
	if S != R {
		t = S
		goto K
	}
	w = S
i:
	if w == R {
		goto c
	}
	bq = *I(p.Add(a, v(u(q))+36))
	br = Fn15031(m, bq, w)
	a = m.M
	goto c
}
func Fn15237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, d, g, e, x, y, z, h, l, n, A, o, C, D i
	var E, F, G, H, K, L, N, O, P, Q, R, T, U, q, V, W i
	var X, r, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, f, ak i
	var al, am, an, ao, ap, aq, s, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD i
	var aE, aF, aG, aH j
	_ = aq
	t = m.G0
	c = t - 64
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if w != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 2147483647
c:
	m.G0 = c + 64
	return
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l2 != 0 {
		goto h
	}
	g = 9359917
i:
	e = Fn9646(m, c+48, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	h = d + 100
	l = Fn9478(m, l2)
	a = m.M
	n = Fn15651(m, l0, d, y, z, h, l2, l, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 824, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 840, 4)))
	D = *I(p.Add(a, v(u(d))+836))
	if C == D {
		goto j
	}
	E = Fn15645(m, d, o, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = E | n
	G = Fn9478(m, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l
	*I(p.Add(a, v(u(c))+40)) = l2
	*I(p.Add(a, v(u(c))+36)) = G
	*I(p.Add(a, v(u(c))+32)) = l3
	aE = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = aE
	aF = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = aF
	H = Fn15655(m, d, c+8, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
	L = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = L | H
e:
	aq = 0
	s = *I(p.Add(a, k[13]))
	ar = *I(p.Add(a, k[14]))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, s, ar, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = aA | 1
b:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aB {
		goto c
	}
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
	goto c
h:
	g = l2
	goto i
d:
	return
a:
	aw = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ax {
		goto k
	}
	ay = *I(p.Add(a, u(e)))
	az = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto d
j:
	N = Fn15645(m, d, o, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = N | n
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(P)
	*I(p.Add(a, v(u(c))+24)) = 1
	*I(p.Add(a, v(u(c))+20)) = l0
	Q = Fn15792(m, c+20, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	if Q == 0 {
		goto l
	}
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, k[15]))
	if T == U {
		goto m
	}
	q = 0
	V = *I(p.Add(a, k[16]))
	W = *I(p.Add(a, v(u(d))+20))
	X = *I(p.Add(a, v(u(d))+40))
	r = Fn15137(m, V, W, X, l2, h, l3, q, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = r
	aj = *I(p.Add(a, k[15]))
	*I(p.Add(a, v(u(l1))+4)) = aj
	f = r
n:
	if f == 0 {
		goto o
	}
	ak = *I(p.Add(a, v(u(l1))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ak | al
o:
	am = i(*B(p.Add(a, v(u(c))+28)))
	if am != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 9969724
	an = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, an+776, c+60)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto p
	}
	goto e
m:
	ai = *I(p.Add(a, u(l1)))
	f = ai
	goto n
l:
	ae = i(*B(p.Add(a, v(u(c))+28)))
	if ae != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 9969724
	af = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, af+776, c+60)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto q
	}
	goto b
f:
	Z = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aa != 1 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 9969724
	ab = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, ab+776, c+60)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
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
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, ah, c, J, t, ai, aj, ak, K, al, am, an, ao, L, N, g i
	var O, P, Q, w, f, R, d, ap, T, aq, U, V, x, W, y, ar i
	var as, X, at, au, av, aw, z, Y, ax, A, ay, h, l, C, Z, aa i
	var ab, ac, az, D, ad, n, E, aA, e, aB, o, aC, q, aD, ae, aE i
	var af, aF, aG, ag, aH, F, aI, aJ, G, aK, aL, aM, aN, aO, aP, aQ i
	var r, aR, aS, aT, aU, H i
	var aV j
	_, _ = ap, aD
	s = 0
	ah = m.G0
	c = ah - 400
	m.G0 = c
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	t = 1
	ai = Fn15060(m, l0, t, 9968156, s, s, t, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if ak != 1 {
		H = s
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 564, 1))))
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(am)
	*I(p.Add(a, v(u(c))+24)) = 1
	*I(p.Add(a, v(u(c))+20)) = l0
	an = Fn15792(m, c+20, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an == 0 {
		r = 1
		goto e
	}
	if al != 0 {
		goto h
	}
	L = 1499037
i:
	N = 0
	g = *I(p.Add(a, k[17]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	P = *I(p.Add(a, v(u(g))+4))
	if P < N {
		goto j
	}
	Q = g + 8
k:
	w = g
	f = P
	R = O
	d = Q
l:
	ap = base.B2i32(f < 0)
	if f < 0 {
		goto m
	}
	T = w + 8
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if f < 0 {
		goto o
	}
	U = f
p:
	if d == T+U*36 {
		r = N
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if V != 0 {
		goto q
	}
	x = 9359917
r:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if W != 0 {
		goto s
	}
	y = 9359917
t:
	if ai == 0 {
		goto u
	}
	ar = *I(p.Add(a, v(u(l0))+v(k[18])))
	as = Fn9471(m, ar+100, y)
	a = m.M
	if as != 0 {
		goto a
	}
	X = *I(p.Add(a, k[13]))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 112, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i) i)(m, X, L, x)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av != 0 {
		goto a
	}
u:
	z = *I(p.Add(a, v(u(d))+24))
	if z == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	Y = 1498852
	*I(p.Add(a, v(u(c))+12)) = Y
	*I(p.Add(a, v(u(c))+8)) = x
	*I(p.Add(a, v(u(c))+4)) = 1493821
	*I(p.Add(a, u(c))) = y
	ax = m.G0
	A = ax - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = c
	ay = *I(p.Add(a, v(u(A))+12))
	h = c + 32
	l = Y
	C = ay
f:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Z)
	if Z == 0 {
		goto v
	}
	aa = 1
	h = h + aa
	l = l + aa
	goto f
b:
	return 0
d:
	m.G0 = c + 400
	return H
e:
	aR = i(*B(p.Add(a, v(u(c))+28)))
	if aR != 1 {
		H = r
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 9969724
	aS = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, aS+776, c+396)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto w
	}
	H = r
	goto d
c:
	aM = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aN != 1 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 9969724
	aO = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, aO+776, c+396)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto y
	}
x:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto b
h:
	L = K + 564
	goto i
j:
	Q = O
	goto k
m:
	T = R
	goto n
o:
	U = aq
	goto p
q:
	x = V
	goto r
s:
	y = W
	goto t
a:
	G = *I(p.Add(a, k[17]))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aL = *I(p.Add(a, v(u(G))+4))
	w = G
	f = aL
	R = aK
	d = d + 36
	goto l
z:
	if z&1024 != 0 {
		goto A
	}
	D = 838778
B:
	ad = z & -1025
	if ad == 0 {
		goto C
	}
	n = 1
	E = 0
D:
	if 233258047 < u(n) {
		goto a
	}
	if n&ad == 0 {
		goto E
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	e = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	o = aB + E*12
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	aD = base.B2i32(q < e)
	if q < e {
		goto F
	}
	ae = o
G:
	aE = *I(p.Add(a, v(u(o))+4))
	if q < e {
		goto H
	}
	af = q
I:
	aF = Fn15240(m, l0, J, c+32, aA, e, e, e, ae, af, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF != 0 {
		goto g
	}
E:
	ag = 1
	n = n << (uint(ag) % 32)
	E = E + ag
	goto D
J:
	az = 0
	*B(p.Add(a, u(h))) = b(az)
	goto z
v:
	ab = C + 4
	*I(p.Add(a, v(u(A))+12)) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ac != 0 {
		l = ac
		C = ab
		goto f
	}
	goto J
A:
	D = 801962
	goto B
g:
	r = 1
	goto e
C:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	F = 0
	aI = Fn15240(m, l0, J, c+32, aH, F, F, F, 945989, 5, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	if aI == 0 {
		goto a
	}
	goto g
F:
	ae = aC
	goto G
H:
	af = aE
	goto I
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, q, r, f, g, s, t, w, x, h, k, y, c, z, A i
	var B, C, D, E, F, G, H, K, L, N, O, P, d, Q, R, T i
	var U, V, W, l, e, X, n, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN j
	_, _, _, _ = H, X, aa, al
	o = m.G0
	b = o - 32
	m.G0 = b
	q = Fn15418(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g != 0 {
		goto e
	}
	h = 9707648
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 9963204 {
		goto g
	}
	y = Fn9471(m, k, 9963204)
	a = m.M
	if y != 0 {
		goto h
	}
g:
	c = Fn15423(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if A < 0 {
		goto i
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = B
	aH = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aH
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	H = Fn9696(m, G+f*272+256, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aE {
		goto b
	}
	aF = *I(p.Add(a, v(u(b))+16))
	aG = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
b:
	m.G0 = b + 32
	return
a:
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto f
h:
	d = Fn15423(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if R < 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = T
	aJ = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aJ
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	X = base.B2i32(e < 0)
	if e < 0 {
		goto n
	}
	n = e
o:
	if n != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn9696(m, Z+f*272+256, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	ay = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ay {
		goto c
	}
	az = *I(p.Add(a, u(b)))
	aA = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
c:
	aB = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aB {
		goto b
	}
	aC = *I(p.Add(a, v(u(b))+16))
	aD = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
	goto b
i:
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, b+16, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	L = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, v(u(b))+16))
	P = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
l:
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, b+16, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
s:
	av = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < av {
		goto c
	}
	aw = *I(p.Add(a, u(b)))
	ax = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
	goto c
d:
	ar = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < as {
		goto t
	}
	at = *I(p.Add(a, v(u(b))+16))
	au = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, at, au&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
p:
	if e < 0 {
		goto u
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = ag
	aL = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = aL
v:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = Fn9696(m, ak+f*272+256, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	goto s
n:
	n = l
	goto o
q:
	ac = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ad {
		goto x
	}
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto d
u:
	ah = *I(p.Add(a, v(u(b))+16))
	Fn7948(m, b, ah, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto v
w:
	an = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ao {
		goto y
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto d
}
func Fn16695(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, k, O, s, P, Q, R, S, t, T, U, V, W, X, Y i
	var w, Z, aa, ab, j, x, y, g, l, z, ac, ad, ae, af, A, e i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, n, aq, ar, C, as, at i
	var o, au, av, D, aw, ax, ay, az, q, aA, aB, aC, aD, aE, d, E i
	var aF, aG, aH, aI, r, F, G, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var H, aS, aT, aU, aV, aW, f, K, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, h, a6, a7, a8, a9, ba, bb, bc, c i
	_ = aQ
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	N = m.G1
	if L == 1 {
		c = 0
		goto b
	}
	k = N + 384
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 732, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 732, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 1 {
		goto h
	}
g:
	X = *I(p.Add(a, v(u(l0))+32))
	if X != 2 {
		goto i
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 216, 8))) = 1
	return 0
c:
	return 0
b:
	return c
h:
	G = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 676, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i) i)(m, G, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l0))+12))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = Fn13080(m, aL, aP, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	H = 1
	aS = *I(p.Add(a, u(k)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8964, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 72, 4)))
	if aU == 3 {
		c = H
		goto b
	}
	aV = *I(p.Add(a, v(u(l0))+12))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if K == 0 {
		goto j
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aX&aY != 0 {
		goto c
	}
d:
	a3 = *I(p.Add(a, v(u(l0))+4))
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 106, 1))) = b(a4)
	a5 = *I(p.Add(a, v(u(f))+4))
	h = *I(p.Add(a, v(u(l0))+24))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1380, 4)))
	a7 = *I(p.Add(a, v(u(h))+904))
	if u(a6) <= u(a7) {
		goto k
	}
	a8 = Fn28405(m, h)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		c = H
		goto b
	}
k:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1400, 4)))
	bb = Fn52312(m, h+1104, a5, 0, ba)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		c = base.B2i32(bb == 0)
		goto b
	}
a:
	return 0
i:
	w = 1
	Z = *I(p.Add(a, v(u(l0))+20))
	aa = Fn25240(m, Z, O, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = w
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		goto f
	}
	g = y
	l = x + 4
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if z == 0 {
		goto m
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ac&ad == 0 {
		goto e
	}
	goto c
f:
	e = *I(p.Add(a, v(u(l0))+24))
	if e == 0 {
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	ah = *I(p.Add(a, u(j)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 356, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1380, 4)))
	ak = *I(p.Add(a, v(u(e))+904))
	if u(aj) <= u(ak) {
		goto o
	}
	al = Fn28405(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = w
		goto b
	}
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1400, 4)))
	ao = Fn52312(m, e+1104, ag+ai, 0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return base.B2i32(ao == 0)
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if A != 0 {
		g = A
		l = l + 4
		goto l
	}
	goto f
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ae != 1 {
		goto e
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))))
	if af != 0 {
		goto c
	}
	goto e
n:
	n = 0
	aq = Fn25290(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		c = n
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+12))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	o = Fn14820(m, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if o == 0 {
		c = n
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 116, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, D, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		c = n
		goto b
	}
	q = 1
	aA = *I(p.Add(a, u(k)))
	aB = *I(p.Add(a, v(u(l0))+12))
	aC = Fn27328(m, aA, aB, o, q, q, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		c = q
		goto b
	}
	aE = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	E = 0
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 468, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i) i)(m, d, E, E)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		r = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = r
		*B(p.Add(a, v(u(d))+177)) = b(r)
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = 1
		return r
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = F
	*B(p.Add(a, v(u(d))+177)) = b(F)
	return 1
j:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aZ != 1 {
		goto p
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	if a0 != 0 {
		goto c
	}
	goto d
p:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 1690, 1))))
	if a2 != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn17660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, f, V, q, W, X, k, Y, r, Z, aa, l, ab, s, ac i
	var ad, n, ae, e, af, ag, t, w, ah, ai, aj, ak, x, y, al, am i
	var an, ao, o, ap, aq, z, A, ar, as, at, au, B, C, av, aw, ax i
	var ay, E, az, aA, F, aB, aC, aD, aE, aF, aG, c i
	var G, aH, aI, K, L, N, O, P, Q, aJ, aK, R, T, g j
	var h d
	_, _ = ah, av
	U = m.G0
	b = U - 16
	m.G0 = b
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	switch f & 7 {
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
	case 5:
		goto i
	default:
	}
	if f&512 == 0 {
		goto j
	}
	h = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	if base.F64_lt(h, d(0)) != 0 {
		goto k
	}
	T = base.I64_trunc_sat_f64_u(h)
l:
	*J(p.Add(a, u(b))) = T
	ax = Fn17722(m, l1, 6, b, 16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
b:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto b
i:
	au = *I(p.Add(a, v(u(l0))+16))
	B = f & 4096
	if B != 0 {
		goto m
	}
	C = au
n:
	aJ = j(*S(p.Add(a, v(u(l0))+21)))
	aK = *J(p.Add(a, u(l0)))
	if B != 0 {
		goto o
	}
	R = aK
p:
	av = Fn17722(m, l1, 5, C, base.I32_wrap_i64(R))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = 1
	goto b
h:
	O = *J(p.Add(a, u(l0)))
	if base.I32_wrap_i64(O) == 0 {
		Q = O
		goto q
	}
	ao = *I(p.Add(a, v(u(l0))+16))
	o = ao
r:
	ap = Fn17660(m, o, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	z = 24
	A = o + z
	ar = *I(p.Add(a, v(u(l0))+16))
	P = *J(p.Add(a, u(l0)))
	if A != ar+base.I32_wrap_i64(P)*z {
		o = A
		goto r
	}
	Q = P
q:
	as = Fn17724(m, l1, Q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto b
g:
	G = *J(p.Add(a, u(l0)))
	if base.I32_wrap_i64(G) == 0 {
		N = G
		goto s
	}
	ae = *I(p.Add(a, v(u(l0))+16))
	e = ae
t:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+22)), 0, 2))))
	t = ag & 4096
	if t != 0 {
		goto u
	}
	w = af
v:
	aH = j(*S(p.Add(a, base.MemoryEA(m, v(u(e+21)), 0, 1))))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if t != 0 {
		goto w
	}
	K = aI
x:
	ah = Fn17722(m, l1, 5, w, base.I32_wrap_i64(K))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn17660(m, e+24, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	x = 48
	y = e + x
	al = *I(p.Add(a, v(u(l0))+16))
	L = *J(p.Add(a, u(l0)))
	if y != al+base.I32_wrap_i64(L)*x {
		e = y
		goto t
	}
	N = L
s:
	am = Fn17723(m, l1, N)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = am
	goto b
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, v(u(l1))+12))
	if 7 < ab-s {
		n = s
		goto y
	}
	Fn17721(m, l1, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l1))+12))
	n = ad
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = -5808588758991127739
	*I(p.Add(a, v(u(l1))+12)) = n + 8
	c = 1
	goto b
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, v(u(l1))+12))
	if 7 < Y-r {
		l = r
		goto z
	}
	Fn17721(m, l1, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+12))
	l = aa
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = -5808592057526012372
	*I(p.Add(a, v(u(l1))+12)) = l + 8
	c = 1
	goto b
d:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = *I(p.Add(a, v(u(l1))+12))
	if 7 < V-q {
		k = q
		goto A
	}
	Fn17721(m, l1, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l1))+12))
	k = X
A:
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = -5808590958014384161
	*I(p.Add(a, v(u(l1))+12)) = k + 8
	c = 1
	goto b
a:
	return 0
u:
	w = e
	goto v
w:
	K = 21 - aH
	goto x
m:
	C = l0
	goto n
o:
	R = 21 - aJ
	goto p
j:
	if f&32 == 0 {
		goto B
	}
	E = *I(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_convert_i32_s(E)
	*J(p.Add(a, u(b))) = base.I64_extend_i32_s(E)
	az = Fn17722(m, l1, 6, b, 16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto b
k:
	T = base.I64_trunc_sat_f64_s(h)
	goto l
B:
	if f&64 == 0 {
		goto C
	}
	F = *I(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_convert_i32_u(F)
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(F)
	aB = Fn17722(m, l1, 6, b, 16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto b
C:
	g = *J(p.Add(a, u(l0)))
	if f&128 == 0 {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_convert_i64_s(g)
	aD = Fn17722(m, l1, 6, b, 16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto b
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_convert_i64_u(g)
	aF = Fn17722(m, l1, 6, b, 16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = aF
	goto b
}
func Fn18918(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var W, d, X, h, f, x, D, k, E, F, Y, Z, aa, ab, G, ac i
	var g, H, K, ad, ae, af, ag, ah, ai, o, aj, y, L, q, l, c i
	var n, ak, al, am, an, ao, ap, N, O, aq, ar, as, at, au, av, P i
	var Q, aw, r, s, t, ax, z, ay, az, e, R, aA, aB, S, T, A i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, C, aL, U, aM, aN, w, aO i
	var aP i
	var V, aQ, aR j
	_, _ = aC, aF
	W = m.G0
	d = W - 32
	m.G0 = d
	Fn28772(m, d+12, l1, 0, 42)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	h = l0 + 80
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	x = *I(p.Add(a, v(u(d))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if D == 0 {
		goto f
	}
	k = D
	E = h
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	Y = *I(p.Add(a, v(u(k))+16))
	Z = *I(p.Add(a, v(u(k))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	G = m.T0[ab].(func(*base.Module, i, i, i, i, i) i)(m, F, Y, Z, x, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G < 0 {
		goto j
	}
	g = k
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		k = H
		E = g
		goto i
	}
	if g == h {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i, i) i)(m, K, x, f, ad, ae)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if -1 < ah {
		goto l
	}
f:
	o = Fn52155(m, l0+36, x, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if o != 0 {
		goto m
	}
	w = 1
d:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if aO != 1 {
		goto n
	}
	aP = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, aP)
	a = m.M
n:
	m.G0 = d + 32
	return w
c:
	return 0
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = l2
	C = 0
	*B(p.Add(a, v(u(e))+32)) = b(C)
	*I(p.Add(a, v(u(e))+28)) = f
	*I(p.Add(a, v(u(e))+24)) = y
	*I(p.Add(a, v(u(e))+20)) = f
	*I(p.Add(a, v(u(e))+16)) = o
	aL = *I(p.Add(a, v(u(l0))+76))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if U == C {
		goto q
	}
	*I(p.Add(a, v(u(l0))+76)) = U
q:
	aM = *I(p.Add(a, v(u(l0))+80))
	Fn13373(m, aM, e)
	a = m.M
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = aN + 1
	w = C
	goto d
g:
	w = 0
	goto d
l:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	*J(p.Add(a, v(u(g))+40)) = aR + l2
	goto g
a:
	aI = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if aJ != 1 {
		goto r
	}
	aK = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, aK)
	a = m.M
r:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto c
j:
	g = E
	goto k
b:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto s
	}
	m.ExcPending = 1
	goto a
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if L != 0 {
		goto t
	}
	r = h
	s = h
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	z = *I(p.Add(a, v(u(t))+4))
	if u(ax-z) < 48 {
		goto u
	}
	*I(p.Add(a, v(u(t))+4)) = z + 48
	e = z
v:
	if e != 0 {
		goto p
	}
	R = Fn9036(m, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 9706628
	Fn9040(m, R, 9706744, 3542)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto o
t:
	l = h
	n = L
	q = l
	c = n
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i, i, i) i)(m, y, o, f, ak, al)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if -1 < ao {
		goto w
	}
	N = *I(p.Add(a, u(c)))
	if N != 0 {
		l = c
		n = N
		q = l
		c = n
		goto h
	}
	r = c
	s = c
	goto e
x:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aw != 0 {
		goto g
	}
	r = c
	s = q
	goto e
w:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aq = *I(p.Add(a, v(u(c))+16))
	ar = *I(p.Add(a, v(u(c))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i, i, i) i)(m, O, aq, ar, o, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if -1 < au {
		goto x
	}
	P = c + 4
	Q = *I(p.Add(a, v(u(c))+4))
	if Q != 0 {
		l = P
		n = Q
		q = l
		c = n
		goto h
	}
	r = c
	s = P
	goto e
u:
	ay = Fn52150(m, t, 48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	e = ay
	goto v
s:
	T = i(V)
	m.G0 = d
	A = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 10110576
	*I(p.Add(a, u(A))) = 0
	aC = Fn9026(m, T)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if aE != 1 {
		goto y
	}
	aF = Fn9042(m, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = 1
	goto d
y:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn19187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, Q, R, S, k, l, T, U, V, W, X, Y, Z, n i
	var aa, ab, ac, ad, o, g, ae, af, ag, ah, ai, f, aj, ak, q, al i
	var am, an, ao, r, ap, aq, ar, as, at, au, s, av, t, w, x, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, y, z, aI, A, h i
	var aJ, C, e, aK, aL, aM, aN, aO, aP, D, E, aQ, F, aR, aS, aT i
	var aU, aV, aW, G, H, K, aX, L, d i
	var aY, aZ, N, a0 j
	_, _, _, _, _ = ac, ag, an, ar, at
	O = m.G0
	c = O - 64
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 76, 4))) = S
	k = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		d = k
		goto b
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6323, 1))))
	if X != 0 {
		d = k
		goto b
	}
	Y = 1
	*B(p.Add(a, v(u(l0))+112)) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 252, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, n, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))))
	if ae&32 == 0 {
		goto f
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 8)))
	*B(p.Add(a, v(u(l0))+113)) = b(base.B2i32(aY == 0))
c:
	s = *I(p.Add(a, v(u(l0))+108))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 113, 1))))
	if av != 1 {
		goto g
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 190, 1))) = b(t)
	d = t
b:
	m.G0 = c + 64
	return d
a:
	return 0
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4)))
	if af == 0 {
		f = o
		goto h
	}
	ag = Fn13846(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	f = ai
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	*I(p.Add(a, v(u(c))+8)) = 10108604
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = 0
	*J(p.Add(a, v(u(c))+24)) = -4616189618054758400
	*I(p.Add(a, v(u(c))+16)) = f
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	*I(p.Add(a, v(u(c))+20)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 200, 4)))
	if ak != 0 {
		goto i
	}
	N = -1
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+48)) = N
	q = Fn18629(m, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto k
	}
	r = 1
	if q == r {
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 72, 4)))
	if aq == 3 {
		goto d
	}
	*B(p.Add(a, v(u(l0))+113)) = b(base.B2i32(q == -1))
	ar = Fn18626(m, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
i:
	aZ = *J(p.Add(a, v(u(f))+192))
	N = aZ
	goto j
k:
	am = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = Fn18626(m, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
d:
	at = Fn18626(m, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = r
	goto b
g:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 164, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 536, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, x, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 106, 1))))
	if aA == 1 {
		aB = *I(p.Add(a, v(u(l0))+108))
		aC = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 190, 1))) = b(aC)
		d = w
		goto b
	}
	*J(p.Add(a, v(u(l0))+96)) = 0
	aD = *I(p.Add(a, v(u(l0))+108))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 120, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	aG = Fn19180(m, l1, aE, aF, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		d = 1
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+108))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 190, 1))) = b(z)
	aI = 1
	*B(p.Add(a, v(u(y))+160)) = b(aI)
	if z != 0 {
		d = 0
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+116))
	switch A {
	case 0:
		d = 0
		goto b
	case 1:
		goto l
	default:
		H = A
	}
m:
	if H != 2 {
		d = 0
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+108))
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 212, 1))) = b(aX)
	L = 0
	*B(p.Add(a, v(u(K))+190)) = b(L)
	d = L
	goto b
l:
	h = 1
	aJ = *I(p.Add(a, v(u(l0))+64))
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(h)
	C = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4)))
	if aK != 0 {
		F = C
		goto e
	}
	aL = *I(p.Add(a, v(u(l0))+28))
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 468, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i, i) i)(m, e, aL, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto n
	}
	D = 0
	*I(p.Add(a, v(u(e))+260)) = D
	*B(p.Add(a, v(u(e))+177)) = b(D)
	d = h
	goto b
e:
	aR = Fn19188(m, F, l0+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 1 {
		d = h
		goto b
	}
	aT = *I(p.Add(a, v(u(l0))+64))
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))) = b(aU)
	aV = *I(p.Add(a, v(u(l0))+8))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 1689, 1))))
	G = (aW ^ -1) & 2
	*I(p.Add(a, v(u(l0))+116)) = G
	H = G
	goto m
n:
	E = 0
	*I(p.Add(a, v(u(e))+260)) = E
	*B(p.Add(a, v(u(e))+177)) = b(E)
	*I(p.Add(a, v(u(e))+288)) = 1
	aQ = *I(p.Add(a, v(u(l0))+8))
	F = aQ
	goto e
}
func Fn19892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 6
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 6
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 6
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 7
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 7
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 7
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 9
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 9
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 9
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 10
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 10
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 10
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 11
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 11
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 11
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 12
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 12
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 12
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 13
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 13
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 13
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn19942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, K, L, N, O, al, am, c, an, P, ao, ap, Q, R i
	var aq, ar, as, S, q, at, au, r, av, T, s, t, U, aw, ax, w i
	var V, x, W, X, ay, Y, az, n, Z, aA, aB, aC, aa, y, aD, aE i
	var aF, ab, ac, z, aG, aH, l, A, o, C, D, aI, E, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, F, k, aR, aS, ah, G, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K == L {
		goto c
	}
	N = K - L
	if u(N) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	switch N + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		e = c
		goto a
	}
	P = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	S = 15060140
	*I(p.Add(a, v(u(c))+44)) = S
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+32)) = S
	*I(p.Add(a, v(u(c))+28)) = q
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 14
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = F
	e = c
	goto a
b:
	return 0
f:
	if c == 0 {
		e = c
		goto a
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ai
	aG = *I(p.Add(a, v(u(l3))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aG + aH<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+o&E<<(uint(l)%32))), 0, 4)))
	ad = o + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ad)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&E<<(uint(l)%32))), 0, 4)))
	ae = o + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 14
	af = 0
	*B(p.Add(a, v(u(f))+176)) = b(af)
	*I(p.Add(a, v(u(f))+172)) = af
	*I(p.Add(a, v(u(f))+168)) = 15060140
	*J(p.Add(a, v(u(f))+160)) = 0
	*I(p.Add(a, u(f))) = 10847004
	e = c
	goto a
e:
	if c == 0 {
		e = c
		goto a
	}
	U = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aa = 15060140
	*I(p.Add(a, v(u(c))+44)) = aa
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	*I(p.Add(a, v(u(c))+128)) = 2
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 14
	*B(p.Add(a, v(u(c))+176)) = b(z)
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
	e = c
	goto a
g:
	T = r
	goto h
i:
	ab = n
	goto j
}
func Fn23920(m *base.Module, l0 int32) {
	a := m.M
	var D, g, az, aA, E, aB, aC, aD, aE, aF, F, aG, aH, G, H, e i
	var aI, aJ, aK, aL, K, aM, aN, aO, aP, aQ, L, aR, aS, N, r, O i
	var P, d, s, aT, aU, f, aV, k, aW, aX, aY, aZ, a0, Q, a1, l i
	var a2, a3, t, a4, R, T, w, n, c, x, y, U, a5, V, W, X i
	var z, Y, Z, aa, ab, ac, ad, ae, a6, af, ag, a7, ah, ai, aj, A i
	var ak, al, am, an, ao, ap, a8, a9, ba, bb, o, h, bc, bd, be, bf i
	var bg, bh, bi, bj, aq, bk, bl, bm, bn, bo, ar, bp, bq, br, bs, C i
	var as, at, q, bt, bu, bv, au, av, aw, bw, bx, by, bz, bA, bB, ax i
	var bC, bD, bE, bF, bG, ay, bH, bI, bJ i
	var bK, bL, bM, bN, bO, bP j
	_, _, _, _, _, _, _, _, _, _ = aD, aG, aK, aO, aR, bf, bm, bq, bu, bC
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if D == 0 {
		goto j
	}
	g = D
k:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if az < 2 {
		goto l
	}
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 368, 8)))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	if bK != bL {
		goto m
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1676, 4)))
	if aA == 0 {
		goto n
	}
	E = *I(p.Add(a, v(u(g))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 260, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, E, 45)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	Fn28124(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1828, 4)))
	if F == 0 {
		goto o
	}
	aG = Fn28199(m, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
o:
	*I(p.Add(a, v(u(g))+1828)) = 0
m:
	G = *I(p.Add(a, v(u(g))+8))
	if G != 0 {
		g = G
		goto k
	}
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if H == 0 {
		goto p
	}
	e = H
q:
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 368, 8)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	if bM != bN {
		goto g
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1700, 1))))
	if aI != 0 {
		goto g
	}
	*J(p.Add(a, v(u(e))+368)) = 0
	aJ = *I(p.Add(a, v(u(e))+4))
	aK = Fn14819(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(e))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 260, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, K, 45)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1716, 4))) = 11
	Fn28124(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1828, 4)))
	if L == 0 {
		goto r
	}
	aR = Fn28199(m, L)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
r:
	*I(p.Add(a, v(u(e))+1828)) = 0
g:
	N = *I(p.Add(a, v(u(e))+8))
	if N != 0 {
		e = N
		goto q
	}
p:
	r = l0 + 48
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if O == 0 {
		goto s
	}
	if O&-3 != 1 {
		goto t
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if P == 0 {
		goto h
	}
	d = P
	s = r
u:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4)))
	if aT != 0 {
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if aU != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(d))+220))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 609, 1))))
	if aV != 0 {
		l = 1
		goto d
	}
	k = 0
	aW = *I(p.Add(a, v(u(f))+144))
	aX = *I(p.Add(a, v(u(f))+172))
	if base.B2i32(aW != k)&base.B2i32(aX == k) != 0 {
		l = k
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1070, 1))))
	if aY&1 != 0 {
		l = k
		goto d
	}
	aZ = *I(p.Add(a, v(u(f))+120))
	if aZ != 0 {
		l = k
		goto d
	}
	a0 = *I(p.Add(a, v(u(f))+432))
	if a0 == 1 {
		l = k
		goto d
	}
	Q = *I(p.Add(a, v(u(f))+196))
	if Q == 0 {
		l = k
		goto d
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 608, 1))))
	l = a1
d:
	if l&1 != 0 {
		goto v
	}
	a2 = *I(p.Add(a, v(u(f))+12))
	a3 = Fn9471(m, 542566, a2)
	a = m.M
	if a3 != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(f))+16))
	a4 = Fn9471(m, t, 166097)
	a = m.M
	if a4 == 0 {
		goto c
	}
	R = 545126
	T = i(*S(p.Add(a, base.MemoryEA(m, 545126, 0, 1))))
	w = T & 255
	if w != 0 {
		goto w
	}
	h = t
b:
	if h != 0 {
		goto c
	}
v:
	bc = *I(p.Add(a, u(d)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 332, 4)))
	if bd != 0 {
		goto c
	}
	be = *I(p.Add(a, v(u(d))+4))
	bf = Fn13846(m, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if bh != 1 {
		goto i
	}
	bi = 0
	*B(p.Add(a, v(u(d))+1697)) = b(bi)
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if bj != 1 {
		goto i
	}
	aq = *I(p.Add(a, v(u(d))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 260, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i) i)(m, aq, 8)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
i:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1700, 1))) = b(bo)
	ar = *I(p.Add(a, v(u(d))+4))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 456, 4)))
	if bp == 2 {
		goto x
	}
	bq = Fn14789(m, ar, l0, 2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
x:
	Fn23918(m, l0, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = s
y:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if as != 0 {
		d = as
		s = C
		goto u
	}
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if at == 0 {
		goto h
	}
	q = at
z:
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 368, 8)))
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	if bO != bP {
		goto A
	}
	*J(p.Add(a, v(u(q))+368)) = 0
	bt = *I(p.Add(a, v(u(q))+4))
	bu = Fn14819(m, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
A:
	au = *I(p.Add(a, v(u(q))+8))
	if au != 0 {
		q = au
		goto z
	}
h:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 44, 4))) = aw
	bw = *I(p.Add(a, v(u(av))+16))
	if bw == aw {
		goto f
	}
	bx = *I(p.Add(a, v(u(l0))+64))
	switch bx + -1 {
	case 0:
		goto f
	default:
	case 2:
		goto B
	}
	Fn24156(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
s:
	bz = *I(p.Add(a, v(u(l0))+56))
	if bz == 0 {
		goto C
	}
	bA = Fn43649(m, l0, 1, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto D
	}
	ax = 1
	bC = Fn43649(m, l0, ax, ax)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
D:
	bE = *I(p.Add(a, v(u(l0))+56))
	Fn23139(m, l0, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
C:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bG)), 44, 4))) = ay
	bH = *I(p.Add(a, v(u(l0))+48))
	if bH == ay {
		goto f
	}
E:
	Fn23918(m, l0, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(l0))+48))
	if bJ != 0 {
		goto E
	}
f:
	return
a:
	return
c:
	C = d + 8
	goto y
w:
	n = 0
	c = Fn9469(m, t, T)
	a = m.M
	if c == n {
		o = n
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, 545126, 1, 1))))
	if x != 0 {
		goto F
	}
	h = c
	goto b
e:
	h = o
	goto b
F:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if y == 0 {
		o = n
		goto e
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, 545126, 2, 1))))
	if U != 0 {
		goto G
	}
	a5 = i(*B(p.Add(a, u(c))))
	V = 8
	W = a5<<(uint(V)%32) | y
	X = w<<(uint(V)%32) | x
	if W != X {
		goto H
	}
	h = c
	goto b
G:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if ae == 0 {
		o = n
		goto e
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, 545126, 3, 1))))
	if a6 != 0 {
		goto I
	}
	af = 8
	ag = 16
	a7 = i(*B(p.Add(a, u(c))))
	ah = 24
	ai = ae<<(uint(af)%32) | y<<(uint(ag)%32) | a7<<(uint(ah)%32)
	aj = x<<(uint(ag)%32) | w<<(uint(ah)%32) | U<<(uint(af)%32)
	if ai != aj {
		goto J
	}
	h = c
	goto b
H:
	z = c
	Y = W
K:
	Z = z + 1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+2)), 0, 1))))
	ab = aa & 255
	if ab == 0 {
		goto L
	}
	ac = Y<<8&65280 | ab
	if ac != X {
		z = Z
		Y = ac
		goto K
	}
L:
	if aa&255 != 0 {
		goto M
	}
	ad = 0
N:
	h = ad
	goto b
M:
	ad = Z
	goto N
I:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if a8 == 0 {
		o = n
		goto e
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 545126, 4, 1))))
	if a9 != 0 {
		goto O
	}
	ba = Fn9490(m, c, R)
	a = m.M
	h = ba
	goto b
J:
	A = c
	ak = ai
P:
	al = A + 1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+3)), 0, 1))))
	an = am & 255
	if an == 0 {
		goto Q
	}
	ao = (ak | an) << 8
	if ao != aj {
		A = al
		ak = ao
		goto P
	}
Q:
	if am&255 != 0 {
		goto R
	}
	ap = 0
S:
	h = ap
	goto b
R:
	ap = al
	goto S
O:
	bb = Fn9491(m, c, R)
	a = m.M
	o = bb
	goto e
B:
	*I(p.Add(a, v(u(l0))+64)) = 1
	return
}
func Fn25011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, n, N, O, P, Q, R, T, U, V, W, x, X, Y i
	var Z, g, aa, y, ab, ac, ad, o, ae, af, ag, ah, q, r, h, z i
	var s, ai, A, aj, C, D, ak, al, d, am, E, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, F, aB, aC, aD, aE, aF, aG i
	var aH, e, aI, t, aJ, f, aK, aL, aM, aN, l i
	var w, G, aO, H j
	_, _, _, _ = aE, aG, aK, aM
	K = m.G0
	c = K - 128
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	n = Fn9646(m, c+80, 9359917)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 824, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(n)))
	R = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	if O&32768 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 865613
	Fn52178(m, 3631, 0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 1
d:
	m.G0 = c + 128
	return l & 1
a:
	return 0
i:
	U = *I(p.Add(a, v(u(l1))+1500))
	V = Fn23148(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		l = 1
		goto d
	}
	x = 1
	X = *I(p.Add(a, v(u(l1))+1500))
	Y = Fn23878(m, l1, 0, x, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		l = x
		goto d
	}
	w = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = w&-524545 | 524288
	g = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = g
	base.MemoryFill(m, c+84, i(0), i(40))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = aa
	*I(p.Add(a, v(u(g))+184)) = c + 80
	*I(p.Add(a, v(u(c))+76)) = l1
	y = 0
	*B(p.Add(a, v(u(c))+72)) = b(y)
	*I(p.Add(a, v(u(c))+68)) = l1
	*I(p.Add(a, v(u(c))+64)) = y
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = Fn43027(m, c+68, ab, c+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	o = 1
	if ac != 0 {
		f = o
		goto c
	}
	ae = *I(p.Add(a, v(u(c))+64))
	if ae != 0 {
		goto j
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if af != 1 {
		goto k
	}
	ag = *I(p.Add(a, v(u(l1))+1756))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	q = 3548
	r = 0
	h = -40
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[19]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[20]))), 0, 4)))
	if q < s {
		goto e
	}
	if z+s <= q {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	A = 2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+(q-s)<<(uint(A)%32)+r<<(uint(A)%32))), 0, 4)))
	D = aj
m:
	ak = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+16)) = ak
	Fn25222(m, l1, 1, 3519, D, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(am+-3) < 2 {
		goto f
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = G
	E = 0
	*I(p.Add(a, v(u(d))+588)) = E
	*B(p.Add(a, v(u(d))+76)) = b(E)
	*I(p.Add(a, v(u(d))+72)) = 1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = G
f:
	aq = i(*B(p.Add(a, v(u(l0))+20)))
	f = aq ^ 1
c:
	aK = Fn25012(m, c+72)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn46843(m, c+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+1440)) = w
	l = f
	goto d
g:
	if aB != 0 {
		f = F
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(aI+-3) < 2 {
		f = 0
		goto c
	}
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = H
	t = 0
	*I(p.Add(a, v(u(e))+588)) = t
	*B(p.Add(a, v(u(e))+76)) = b(t)
	*I(p.Add(a, v(u(e))+72)) = 1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = H
	f = t
	goto c
b:
	aD = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn25012(m, c+72)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn46843(m, c+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8))) = w
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
j:
	ar = *I(p.Add(a, v(u(l0))+16))
	Fn25007(m, ar, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+16))
	au = Fn25006(m, at, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		goto n
	}
	aw = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+48)) = aw
	Fn52178(m, 3716, 0, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	f = o
	goto c
k:
	ao = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+32)) = ao
	Fn52178(m, 3548, 0, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto f
o:
	D = 433701
	goto m
e:
	C = h + 4
	if C != 0 {
		r = z + r
		h = C
		goto l
	}
	goto o
n:
	ay = *I(p.Add(a, v(u(c))+64))
	az = Fn46923(m, g, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		f = o
		goto c
	}
	F = 1
	*B(p.Add(a, v(u(c))+72)) = b(F)
	aB = Fn25008(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn25755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, R, S, T, U, V, r, j, W, k, X, Y, Z, l, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, s, t, w, g, aj, ak, x, y i
	var z, A, h, al, am, C, D, E, an, n, F, ao, G, H, J, ap i
	var o, K, aq, L, N, O, ar, q, P, as, Q, e, f, at i
	c = l0
	d = l1
d:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch R {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18:
		goto e
	case 12:
		goto f
	default:
		r = 0
	}
g:
	j = r
h:
	if j != 0 {
		goto i
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = W
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aa != 0 {
		goto b
	}
	ab = i(*B(p.Add(a, u(c))))
	switch ab + -13 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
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
	case 30:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	}
b:
	return
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 584, 1))))
	if Y != 1 {
		l = k
		goto c
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(Z)
	l = k
	goto c
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	r = V
	goto g
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	j = U
	goto h
a:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = at
	d = e
	goto d
G:
	e = d
	f = c + 96
	goto a
F:
	e = d
	f = c + 96
	goto a
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if O == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(N))+4))
	q = ar
	P = O << 2
H:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn25755(m, as, d, l2)
	a = m.M
	Q = P + -4
	if Q != 0 {
		q = q + 4
		P = Q
		goto H
	}
	goto b
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if J == 0 {
		goto b
	}
	ap = *I(p.Add(a, v(u(H))+4))
	o = ap
	K = J << 2
I:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn25755(m, aq, d, l2)
	a = m.M
	L = K + -4
	if L != 0 {
		o = o + 4
		K = L
		goto I
	}
	goto b
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E == 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(D))+4))
	n = an
	F = E << 2
J:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn25755(m, ao, d, l2)
	a = m.M
	G = F + -4
	if G != 0 {
		n = n + 4
		F = G
		goto J
	}
	goto b
E:
	e = d
	f = c + 96
	goto a
D:
	e = d
	f = c + 100
	goto a
C:
	e = d
	f = c + 96
	goto a
B:
	e = d
	f = c + 96
	goto a
A:
	e = d
	f = c + 96
	goto a
z:
	e = d
	f = c + 96
	goto a
y:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(y))+4))
	h = A
K:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	Fn25755(m, al, am, l2)
	a = m.M
	C = h + 8
	if C != A+z<<3 {
		h = C
		goto K
	}
	goto b
x:
	e = d
	f = c + 96
	goto a
w:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25755(m, ai, d, l2)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(s))+4))
	g = w
L:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn25755(m, aj, ak, l2)
	a = m.M
	x = g + 36
	if x != w+t*36 {
		g = x
		goto L
	}
	goto b
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	e = ah
	f = c + 96
	goto a
u:
	e = d
	f = c + 96
	goto a
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25755(m, ag, d, l2)
	a = m.M
	e = d
	f = c + 108
	goto a
s:
	e = d
	f = c + 96
	goto a
r:
	e = d
	f = c + 96
	goto a
q:
	e = d
	f = c + 96
	goto a
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25755(m, af, d, l2)
	a = m.M
	e = d
	f = c + 100
	goto a
o:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25755(m, ae, d, l2)
	a = m.M
	e = d
	f = c + 100
	goto a
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25755(m, ad, d, l2)
	a = m.M
	e = d
	f = c + 100
	goto a
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25755(m, ac, d, l2)
	a = m.M
	e = d
	f = c + 100
	goto a
}
func Fn25812(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32 {
	a := m.M
	var Z, b, aa, ab, w, h, e, c, k, ac, ad, ae, af, ag, ah, ai j
	var x, E, aW, aj, f, y, ak, l, al, n, o, F, G, am, an, ao j
	var ap, H, aq, ar, as, at, K, L, N, au, av, aw, O, z, q, d j
	var P, ax, ay, az, aA, aB, Q, aC, A, aX, aD, B, g, aE, r, aF j
	var s, t, R, S, aG, aH, aI, T, aJ, aK, aL, aM, aN j
	var aY, C, aZ, a0, a1, a2, U, aO, aP, V, a3, aQ, aR, a4, a5, a6 i
	var a7, a8, W, aS, aT, X, a9, aU, aV, Y, ba, bb, D i
	_, _ = a6, bb
	Z = 0
	aY = m.G0
	C = aY - 16
	m.G0 = C
	b = l4 & (Z - l4)
	if base.B2i32(b == Z) == 0 {
		goto e
	}
	D = 0
a:
	m.G0 = C + 16
	return D
e:
	if l1 == 64 {
		goto f
	}
	aa = j(-1) << (uint(base.I64_extend_i32_u(l1)) % 64)
g:
	ab = 0
	w = ab
	h = ab
	e = -1
	c = b
h:
	k = c | l2
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = k
	aZ = Fn25816(m, l6+8, C+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		K = w
		L = h
		N = e
		goto i
	}
	if c&e != e {
		ae = 0
		af = c
		ag = l3
		goto j
	}
	ac = w | l3
	ad = c & (e ^ -1)
	if ad == 0 {
		goto k
	}
	ae = h
	af = ad
	ag = ac
j:
	ah = k | l5
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a2 = *I(p.Add(a, v(u(l0))+4))
	ai = ae
	x = af
	E = ag
l:
	U = a2 + base.I32_wrap_i64(base.I64_ctz(x))<<6
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 8)))
	aj = aW | ai
	aO = *I(p.Add(a, u(U)))
	aP = *I(p.Add(a, v(u(U))+4))
	if aO == aP {
		F = aj
		G = E
		goto m
	}
	f = aj
	y = E
	V = aO
n:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aQ = a1 + a3<<4
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	if ak&k != ak {
		n = f
		o = y
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8)))
	if l&ah != 0 {
		n = f
		o = y
		goto c
	}
	al = l | y
	if l&f != 0 {
		n = f
		o = al
		goto c
	}
	n = l&(0-l) | f
	o = al
c:
	aR = V + 4
	if aR != aP {
		f = n
		y = o
		V = aR
		goto n
	}
	F = n
	G = o
m:
	am = (x + -1) & x
	if base.B2i32(am == 0) == 0 {
		ai = F
		x = am
		E = G
		goto l
	}
	an = F
	ao = G
	ap = ah
o:
	H = an & (ap ^ -1)
	aq = ao | H
	a4 = Fn25811(m, l0, l1, k, aq, l5&aa|l4|H, l6)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto p
	}
	a6 = base.B2i32(c&b == 0)
	if c&b == 0 {
		goto q
	}
	ar = h
r:
	if c&b == 0 {
		goto s
	}
	as = w
t:
	if c&b == 0 {
		goto u
	}
	at = e
v:
	K = as
	L = ar
	N = at
i:
	au = (c - l4) & l4
	if base.B2i32(au == 0) == 0 {
		w = K
		h = L
		e = N
		c = au
		goto h
	}
	av = l5 | l4
	aw = av | l2
	O = K
	z = L
	q = N
	d = b
w:
	P = d | l2
	if q&d != q {
		az = l3
		aA = 0
		aB = d
		goto x
	}
	ax = O | l3
	ay = d & (q ^ -1)
	if ay == 0 {
		aH = ax
		aI = z
		goto y
	}
	az = ax
	aA = z
	aB = ay
x:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a8 = *I(p.Add(a, v(u(l0))+4))
	Q = az
	aC = aA
	A = aB
z:
	W = a8 + base.I32_wrap_i64(base.I64_ctz(A))<<6
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8)))
	aD = aX | aC
	aS = *I(p.Add(a, u(W)))
	aT = *I(p.Add(a, v(u(W))+4))
	if aS == aT {
		R = Q
		S = aD
		goto A
	}
	B = Q
	g = aD
	X = aS
B:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aU = a7 + a9<<4
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	if aE&P != aE {
		s = B
		t = g
		goto d
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
	if r&aw != 0 {
		s = B
		t = g
		goto d
	}
	aF = r | B
	if r&g != 0 {
		s = aF
		t = g
		goto d
	}
	s = aF
	t = r&(0-r) | g
d:
	aV = X + 4
	if aV != aT {
		B = s
		g = t
		X = aV
		goto B
	}
	R = s
	S = t
A:
	aG = (A + -1) & A
	if base.B2i32(aG == 0) == 0 {
		Q = R
		aC = S
		A = aG
		goto z
	}
	aH = R
	aI = S
y:
	T = aI & (aw ^ -1)
	aJ = aH | T
	Y = Fn25812(m, l0, l1, P, aJ, T, av&(P^-1), l6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if Y != 0 {
		D = Y
		goto a
	}
	bb = base.B2i32(d&b == 0)
	if d&b == 0 {
		goto C
	}
	aK = q
D:
	if d&b == 0 {
		goto E
	}
	aL = z
F:
	if d&b == 0 {
		goto G
	}
	aM = O
H:
	aN = (d - l4) & l4
	if aN != 0 {
		O = aM
		z = aL
		q = aK
		d = aN
		goto w
	}
	D = Y
	goto a
f:
	aa = 0
	goto g
p:
	D = 1
	goto a
b:
	return 0
k:
	an = h
	ao = ac
	ap = k | l5
	goto o
q:
	ar = H
	goto r
s:
	as = aq
	goto t
u:
	at = c
	goto v
C:
	aK = d
	goto D
E:
	aL = T
	goto F
G:
	aM = aJ
	goto H
}
func Fn26059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, c, l, W, x, X, Y, f, y, z, n, e, o, Z, aa, ab i
	var ac, ad, q, ae, A, af, ag, ah, ai, aj, C, d, g, r, ak, D i
	var al, E, F, am, s, an, G, ao, ap, aq, h, ar, H, as, K, at i
	var au, av, aw, ax, ay, az, L, N, aA, O, t, P, aB, aC, aD, Q i
	var R, aE, T, w, U i
	var aF, aG j
	_, _, _, _ = X, af, ar, at
	V = m.G0
	c = V - 64
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if l == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if W == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 244, 4)))
	if x == 0 {
		goto c
	}
	X = Fn9639(m, x+56, 9328478, 69)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
c:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = 0
	*J(p.Add(a, v(u(c))+36)) = 2199023256064
	y = 18399584
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = y
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = f
	*I(p.Add(a, v(u(c))+56)) = 4192
	*I(p.Add(a, v(u(c))+20)) = -1
	n = f
	o = 1
	z = n
	e = o
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if e <= Z {
		goto g
	}
	aa = Fn26054(m, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	ac = Fn26060(m, l2, l1, c+24, c+20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	q = *I(p.Add(a, v(u(l0))+v(k[21])))
	if q == 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ae == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 244, 4)))
	if A == 0 {
		goto b
	}
	af = Fn9639(m, A+56, 9328261, 71)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	Q = *I(p.Add(a, v(u(c))+24))
	if Q == 0 {
		goto i
	}
	R = 0
	*I(p.Add(a, v(u(c))+24)) = R
	aE = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+48)) = R
	T = 18399584
	*I(p.Add(a, v(u(c))+32)) = T
	*I(p.Add(a, v(u(c))+28)) = T
	w = Q
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, w)
	a = m.M
	if U != 0 {
		w = U
		goto j
	}
i:
	m.G0 = c + 64
	return
d:
	return
k:
	aB = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aB {
		goto b
	}
	aC = *I(p.Add(a, v(u(c))+8))
	aD = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
	goto b
a:
	az = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if L == 0 {
		goto l
	}
	N = 0
	*I(p.Add(a, v(u(c))+24)) = N
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+36)) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = N
	O = 18399584
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, v(u(c))+28)) = O
	t = L
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if P != 0 {
		t = P
		goto m
	}
l:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto d
n:
	d = C
	g = z
o:
	if d-g < 2 {
		goto p
	}
	r = base.I32_div_s(g+d, i(2))
	Fn26058(m, r, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = Fn26060(m, l2, l1, c+24, c+20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D != 0 {
		goto q
	}
	E = r
r:
	if D != 0 {
		goto s
	}
	F = d
t:
	d = F
	g = E
	goto o
f:
	goto n
g:
	ai = Fn26060(m, l2, l1, c+24, c+20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		C = e
		goto f
	}
	n = e
	o = e << 1
	z = n
	e = o
	goto e
h:
	ah = *I(p.Add(a, v(u(l3))+12))
	C = ah
	goto f
p:
	Fn26058(m, d, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+v(k[21])))
	if s == 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if an == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 244, 4)))
	if G == 0 {
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+4)) = ao
	*I(p.Add(a, u(c))) = d
	Fn18676(m, c+8, 9327556, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(c))+8))
	h = i(*S(p.Add(a, v(u(c))+19)))
	ar = base.B2i32(h < 0)
	if h < 0 {
		goto u
	}
	H = c + 8
v:
	as = *I(p.Add(a, v(u(c))+12))
	if h < 0 {
		goto w
	}
	K = h
x:
	at = Fn9639(m, G+56, H, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto y
	}
	goto k
q:
	E = g
	goto r
s:
	F = r
	goto t
y:
	av = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aw {
		goto z
	}
	ax = *I(p.Add(a, v(u(c))+8))
	ay = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
u:
	H = aq
	goto v
w:
	K = as
	goto x
}
func Fn26064(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32 {
	a := m.M
	var Z, b, aa, ab, w, h, e, c, k, ac, ad, ae, af, ag, ah, ai j
	var x, E, aW, aj, f, y, ak, l, al, n, o, F, G, am, an, ao j
	var ap, H, aq, ar, as, at, K, L, N, au, av, aw, O, z, q, d j
	var P, ax, ay, az, aA, aB, Q, aC, A, aX, aD, B, g, aE, r, aF j
	var s, t, R, S, aG, aH, aI, T, aJ, aK, aL, aM, aN j
	var aY, C, aZ, a0, a1, a2, U, aO, aP, V, a3, aQ, aR, a4, a5, a6 i
	var a7, a8, W, aS, aT, X, a9, aU, aV, Y, ba, bb, D i
	_, _ = a6, bb
	Z = 0
	aY = m.G0
	C = aY - 16
	m.G0 = C
	b = l4 & (Z - l4)
	if base.B2i32(b == Z) == 0 {
		goto e
	}
	D = 0
a:
	m.G0 = C + 16
	return D
e:
	if l1 == 64 {
		goto f
	}
	aa = j(-1) << (uint(base.I64_extend_i32_u(l1)) % 64)
g:
	ab = 0
	w = ab
	h = ab
	e = -1
	c = b
h:
	k = c | l2
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = k
	aZ = Fn26070(m, l6+8, C+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		K = w
		L = h
		N = e
		goto i
	}
	if c&e != e {
		ae = 0
		af = c
		ag = l3
		goto j
	}
	ac = w | l3
	ad = c & (e ^ -1)
	if ad == 0 {
		goto k
	}
	ae = h
	af = ad
	ag = ac
j:
	ah = k | l5
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a2 = *I(p.Add(a, v(u(l0))+4))
	ai = ae
	x = af
	E = ag
l:
	U = a2 + base.I32_wrap_i64(base.I64_ctz(x))<<6
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 8)))
	aj = aW | ai
	aO = *I(p.Add(a, u(U)))
	aP = *I(p.Add(a, v(u(U))+4))
	if aO == aP {
		F = aj
		G = E
		goto m
	}
	f = aj
	y = E
	V = aO
n:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aQ = a1 + a3<<4
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	if ak&k != ak {
		n = f
		o = y
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8)))
	if l&ah != 0 {
		n = f
		o = y
		goto c
	}
	al = l | y
	if l&f != 0 {
		n = f
		o = al
		goto c
	}
	n = l&(0-l) | f
	o = al
c:
	aR = V + 4
	if aR != aP {
		f = n
		y = o
		V = aR
		goto n
	}
	F = n
	G = o
m:
	am = (x + -1) & x
	if base.B2i32(am == 0) == 0 {
		ai = F
		x = am
		E = G
		goto l
	}
	an = F
	ao = G
	ap = ah
o:
	H = an & (ap ^ -1)
	aq = ao | H
	a4 = Fn26063(m, l0, l1, k, aq, l5&aa|l4|H, l6)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto p
	}
	a6 = base.B2i32(c&b == 0)
	if c&b == 0 {
		goto q
	}
	ar = h
r:
	if c&b == 0 {
		goto s
	}
	as = w
t:
	if c&b == 0 {
		goto u
	}
	at = e
v:
	K = as
	L = ar
	N = at
i:
	au = (c - l4) & l4
	if base.B2i32(au == 0) == 0 {
		w = K
		h = L
		e = N
		c = au
		goto h
	}
	av = l5 | l4
	aw = av | l2
	O = K
	z = L
	q = N
	d = b
w:
	P = d | l2
	if q&d != q {
		az = l3
		aA = 0
		aB = d
		goto x
	}
	ax = O | l3
	ay = d & (q ^ -1)
	if ay == 0 {
		aH = ax
		aI = z
		goto y
	}
	az = ax
	aA = z
	aB = ay
x:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a8 = *I(p.Add(a, v(u(l0))+4))
	Q = az
	aC = aA
	A = aB
z:
	W = a8 + base.I32_wrap_i64(base.I64_ctz(A))<<6
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8)))
	aD = aX | aC
	aS = *I(p.Add(a, u(W)))
	aT = *I(p.Add(a, v(u(W))+4))
	if aS == aT {
		R = Q
		S = aD
		goto A
	}
	B = Q
	g = aD
	X = aS
B:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aU = a7 + a9<<4
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	if aE&P != aE {
		s = B
		t = g
		goto d
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
	if r&aw != 0 {
		s = B
		t = g
		goto d
	}
	aF = r | B
	if r&g != 0 {
		s = aF
		t = g
		goto d
	}
	s = aF
	t = r&(0-r) | g
d:
	aV = X + 4
	if aV != aT {
		B = s
		g = t
		X = aV
		goto B
	}
	R = s
	S = t
A:
	aG = (A + -1) & A
	if base.B2i32(aG == 0) == 0 {
		Q = R
		aC = S
		A = aG
		goto z
	}
	aH = R
	aI = S
y:
	T = aI & (aw ^ -1)
	aJ = aH | T
	Y = Fn26064(m, l0, l1, P, aJ, T, av&(P^-1), l6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if Y != 0 {
		D = Y
		goto a
	}
	bb = base.B2i32(d&b == 0)
	if d&b == 0 {
		goto C
	}
	aK = q
D:
	if d&b == 0 {
		goto E
	}
	aL = z
F:
	if d&b == 0 {
		goto G
	}
	aM = O
H:
	aN = (d - l4) & l4
	if aN != 0 {
		O = aM
		z = aL
		q = aK
		d = aN
		goto w
	}
	D = Y
	goto a
f:
	aa = 0
	goto g
p:
	D = 1
	goto a
b:
	return 0
k:
	an = h
	ao = ac
	ap = k | l5
	goto o
q:
	ar = H
	goto r
s:
	as = aq
	goto t
u:
	at = c
	goto v
C:
	aK = d
	goto D
E:
	aL = T
	goto F
G:
	aM = aJ
	goto H
}
func Fn26676(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, c, o, bc, bd, q, y, f, be, bf, bg, bh, am, z, an, bi i
	var r, ao, A, ap, C, D, aq, E, F, ar, G, as, H, at, au, av i
	var aw, ax, bj, bk, ay, K, L, az, N, aA, O, aB, aC, s, t, aD i
	var bl, bm, bn, aE, P, aF, bo, d, bp, bq, br, bs, bt, bu, aG, bv i
	var bw, bx, by, bz, aH, aI, bA, bB, aJ, aK, bC, bD, bE, bF, aL, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, h, bS, e, l, bT i
	var Q, bU, R, T, bV, aM, w, aN, bW, bX, U, bY, aO, V, W, aP i
	var X, aQ, Y, aR, aS, aT, x, Z, aU, aa, ab, aV, ac, aW, ad, aX i
	var aY, bZ, b0, ae, af, aZ, ag, a0, ah, a1, a2, ai, aj, a3, ak, a4 i
	var al, a5, a6, g, a7, b1, b2, b3, b4, b5, a8, b6, b7, b8, b9, ca i
	var cb, cc, cd, a9, ce, cf, cg, ch, ci, cj, n, ba i
	var ck, cl, cm j
	_, _, _, _, _, _ = bq, bw, by, bG, bJ, bM
	bb = m.G0
	c = bb - 48
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bc = *I(p.Add(a, v(u(l0))+4))
	if bc != 6 {
		q = o
		goto i
	}
	if o == 0 {
		q = o
		goto i
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = bd
i:
	y = 0
	if q == y {
		n = y
		goto d
	}
	f = q
o:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	if be != 0 {
		goto a
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1070, 1))))
	if bf&1 != 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(f))+120))
	bh = *I(p.Add(a, v(u(f))+156))
	if bg|bh != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(f))+100))
	if am == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 340, 4)))
	an = 0
	bi = m.G0
	r = bi - 16
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if u(A) <= u(ao) {
		ax = an
		goto j
	}
	ap = 0
	C = ao
	D = -1
p:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aq == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = aq
	E = 0
	F = r + 8
r:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ar == 0 {
		goto s
	}
	G = 0
	as = D - E
t:
	H = 1
	at = as + H
	if i(u(ar)>>(uint(G)%32))&H == 0 {
		G = G + H
		as = at
		goto t
	}
	s = at
k:
	if s == -1 {
		goto a
	}
	t = s
u:
	aD = *I(p.Add(a, v(u(f))+100))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+t<<2)), 0, 4)))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 103, 1))))
	if bn&32 == 0 {
		goto v
	}
	aE = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 6936, 4)))
	if aF == 0 {
		n = aE
		goto d
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bo == 0 {
		n = aE
		goto d
	}
	d = Fn9646(m, c+36, 9359917)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	bq = Fn7953(m, d, 1517412, 7)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bs = *I(p.Add(a, v(u(f))+100))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+t<<2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 40, 4)))
	bv = Fn9478(m, aG)
	a = m.M
	bw = Fn7953(m, d, aG, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = Fn7953(m, d, 1352960, 28)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	ba = P + i(k[21])
	aH = P + 6936
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if aI == 0 {
		goto l
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if bA == 0 {
		goto l
	}
	Fn20658(m, c+24, aH, 1, 0, 128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	aJ = *I(p.Add(a, u(ba)))
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aK
	*J(p.Add(a, v(u(c))+8)) = 0
	if aJ == aK {
		goto g
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if bC == 0 {
		goto g
	}
	Fn20658(m, c+8, aH, 1, 469878, 128)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto h
	}
g:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bF < 0 {
		goto w
	}
	aL = d
x:
	bG = Fn14572(m, c+8, 262110, aL)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto y
	}
	b1 = i(*B(p.Add(a, v(u(c))+8)))
	if b1&1 == 0 {
		goto z
	}
	b2 = *I(p.Add(a, v(u(c))+12))
	b3 = *I(p.Add(a, v(u(c))+16))
	b4 = i(*B(p.Add(a, v(u(c))+10)))
	b5 = i(*B(p.Add(a, v(u(c))+9)))
	if b5 != 0 {
		goto A
	}
	a8 = 2
B:
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a8)), 10214465, 1))))
	Fn20663(m, b2, b3, b4, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto C
	}
z:
	b9 = i(*B(p.Add(a, v(u(c))+24)))
	if b9&1 == 0 {
		goto D
	}
	ca = *I(p.Add(a, v(u(c))+28))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	cc = i(*B(p.Add(a, v(u(c))+26)))
	cd = i(*B(p.Add(a, v(u(c))+25)))
	if cd != 0 {
		goto E
	}
	a9 = 2
F:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(a9)), 10214465, 1))))
	Fn20663(m, ca, cb, cc, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto G
	}
D:
	ch = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ch {
		goto H
	}
	ci = *I(p.Add(a, u(d)))
	cj = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
H:
	n = 1
d:
	m.G0 = c + 48
	return n
a:
	a7 = *I(p.Add(a, v(u(f))+4))
	if a7 != 0 {
		f = a7
		goto o
	}
	n = y
	goto d
m:
	s = -1
	goto k
j:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bk = *I(p.Add(a, v(u(z))+8))
	ay = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = bj & (bk ^ ay)
	K = an
	L = ax + ay
I:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+12+K)), 0, 1))))
	if az == 0 {
		goto J
	}
	N = 0
	aA = L
K:
	O = 1
	aB = aA + O
	if i(u(az)>>(uint(N)%32))&O == 0 {
		N = N + O
		aA = aB
		goto K
	}
	s = aB
	goto k
L:
	ax = av << 5
	goto j
q:
	av = ap + 1
	aw = C + 4
	if u(aw) < u(A) {
		ap = av
		C = aw
		D = D + 32
		goto p
	}
	goto L
s:
	au = E + -8
	if au != -32 {
		E = au
		F = F + 1
		goto r
	}
	goto m
J:
	aC = K + 1
	if aC != 4 {
		K = aC
		L = L + 8
		goto I
	}
	goto m
v:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 340, 4)))
	bS = m.G0
	e = bS - 16
	l = t + 1
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if u(bT) <= u(l) {
		g = -1
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	bU = *I(p.Add(a, u(h)))
	R = i(u(l) >> 5)
	T = bU + R<<2
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = bV
	aM = 3
	w = i(u(l)>>(uint(aM)%32)) & aM
	if w == 0 {
		goto n
	}
	if w == 0 {
		goto n
	}
	base.MemoryFill(m, e+8, i(0), w)
n:
	aN = e + 8 | w
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	bX = bW & (i(255) << (uint(l&7) % 32))
	*B(p.Add(a, u(aN))) = b(bX)
	U = *I(p.Add(a, v(u(e))+8))
	if T != Q {
		goto M
	}
	bY = *I(p.Add(a, v(u(h))+8))
	aO = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = U & (bY ^ aO)
	V = 0
	W = l&-32 + aO
N:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+V)), 0, 1))))
	if aP == 0 {
		goto O
	}
	X = 0
	aQ = W
P:
	Y = 1
	aR = aQ + Y
	if i(u(aP)>>(uint(X)%32))&Y == 0 {
		X = X + Y
		aQ = aR
		goto P
	}
	g = aR
c:
	if g != -1 {
		t = g
		goto u
	}
	goto a
b:
	bO = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bP {
		goto Q
	}
	bQ = *I(p.Add(a, u(d)))
	bR = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
f:
	return 0
h:
	bL = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = Fn10058(m, c+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	goto g
y:
	bI = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn10058(m, c+8)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto h
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto h
w:
	aL = bE
	goto x
e:
	g = -1
	goto c
M:
	if U != 0 {
		goto R
	}
	aT = T
	x = R<<5 | 31
S:
	Z = aT + 4
	if u(Q) <= u(Z) {
		goto T
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aU == 0 {
		aT = Z
		x = x + 32
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aU
	aa = 0
	ab = x
U:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+aa)), 0, 1))))
	if aV == 0 {
		goto V
	}
	ac = 0
	aW = ab
W:
	ad = 1
	aX = aW + ad
	if i(u(aV)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		aW = aX
		goto W
	}
	g = aX
	goto c
O:
	aS = V + 1
	if aS != 4 {
		V = aS
		W = W + 8
		goto N
	}
	goto e
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = U
	ai = 0
	aj = R<<5 + -1
X:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+ai)), 0, 1))))
	if a3 == 0 {
		goto Y
	}
	ak = 0
	a4 = aj
Z:
	al = 1
	a5 = a4 + al
	if i(u(a3)>>(uint(ak)%32))&al == 0 {
		ak = ak + al
		a4 = a5
		goto Z
	}
	g = a5
	goto c
T:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	b0 = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bZ & (b0 ^ -1)
	ae = 0
	af = e + 12
aa:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aZ == 0 {
		goto ab
	}
	ag = 0
	a0 = x - ae
ac:
	ah = 1
	a1 = a0 + ah
	if i(u(aZ)>>(uint(ag)%32))&ah == 0 {
		ag = ag + ah
		a0 = a1
		goto ac
	}
	g = a1
	goto c
V:
	aY = aa + 1
	if aY != 4 {
		aa = aY
		ab = ab + 8
		goto U
	}
	goto e
ab:
	a2 = ae + -8
	if a2 != -32 {
		ae = a2
		af = af + 1
		goto aa
	}
	goto e
Y:
	a6 = ai + 1
	if a6 != 4 {
		ai = a6
		aj = aj + 8
		goto X
	}
	goto e
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a8 = 3
	goto B
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = 3
	goto F
}
func Fn26761(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, c, k, S, T, l, U, V, W, X, Y, Z, n, aa, ab, ac i
	var ad, o, f, ae, q, af, ag, r, ah, ai, aj, ak, al, s, t, w i
	var g, am, x, an, ao, y, ap, aq, ar, as, at, z, au, av, aw, ax i
	var A, ay, az, C, D, aA, aB, E, aC, F, aD, aE, aF, aG, G, aH i
	var aI, aJ, aK, K, aL, L, N, O, aM, aN, aO, aP, aQ, aR, P, aS i
	var h, aT, aU, Q, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, d i
	var a5, a6 j
	R = m.G0
	c = R - 16
	m.G0 = c
	if l3 == 0 {
		goto n
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if k != 12 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if S != 1 {
		goto c
	}
	T = *I(p.Add(a, v(u(l3))+100))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 2))))
	if U&96 != 32 {
		goto c
	}
	V = *I(p.Add(a, v(u(l3))+96))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 160, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	n = Y + Z*112
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if aa&1 == 0 {
		goto c
	}
	ab = *I(p.Add(a, u(n)))
	ac = i(*H(p.Add(a, v(u(l))+8)))
	if ab != ac {
		goto c
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ad)
d:
	d = 64
a:
	m.G0 = c + 16
	return d
e:
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(a4)
	goto d
o:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1656, 8))) = a5
	e = 0
	a6 = *J(p.Add(a, v(u(l1))+152))
	aY = Fn26760(m, e, l0, l1, a6, -1, l2, c+4, c, c+8, e, e, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		goto e
	}
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(a0)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a2 = i(u(a1) >> 31)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(a2)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = a3
	goto a
p:
	switch t + -12 {
	case 0:
		E = 116
		goto f
	default:
		F = D
	case 4, 5:
		goto q
	}
r:
	aD = Fn25688(m, l0, l1, F, c+4, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	switch aD + 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		goto e
	}
g:
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aB)
	goto d
h:
	D = 64
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3+C)), 0, 4)))
	if aA != D {
		goto p
	}
	goto g
v:
	C = 100
	goto h
i:
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(az)
	goto d
w:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ax)
	switch k + -12 {
	case 0:
		A = 116
		goto j
	default:
		d = 64
		goto a
	case 4, 5:
		goto x
	}
n:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w == 0 {
		goto y
	}
	g = w
z:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 280, 4)))
	y = m.T0[ao].(func(*base.Module, i) i)(m, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 116, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 1 {
		goto i
	}
	z = *I(p.Add(a, u(g)))
	if z != 0 {
		g = z
		goto z
	}
	if l2 != -1 {
		goto o
	}
	goto e
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto w
	}
	f = o
A:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 280, 4)))
	r = m.T0[ag].(func(*base.Module, i) i)(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 116, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 1 {
		goto i
	}
	s = *I(p.Add(a, u(f)))
	if s != 0 {
		f = s
		goto A
	}
	t = i(*B(p.Add(a, u(l3))))
	switch t + -12 {
	case 0:
		C = 116
		goto h
	default:
		goto g
	case 4, 5:
		goto v
	}
b:
	return 0
y:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(au)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 272, 4)))
	d = aw
	goto a
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3+A)), 0, 4)))
	d = ay
	goto a
x:
	A = 100
	goto j
f:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 4)))
	F = aC
	goto r
q:
	E = 100
	goto f
s:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aJ != 0 {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = 1
	aL = i(*B(p.Add(a, u(l3))))
	if aL != 12 {
		h = K
		goto l
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 124, 1))))
	if L&16 != 0 {
		h = K
		goto l
	}
	N = L | 32
	*B(p.Add(a, v(u(l3))+124)) = b(N)
	O = 0
	aM = *I(p.Add(a, v(u(l3))+96))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 160, 4)))
	aQ = *I(p.Add(a, v(u(l3))+116))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aP+aQ*112)), 12, 4)))
	if u(aR) < u(aK) {
		goto B
	}
	P = O
C:
	aS = P | N&175
	*B(p.Add(a, v(u(l3))+124)) = b(aS)
	h = O
l:
	if h != 0 {
		goto k
	}
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aT)
	aU = i(*B(p.Add(a, u(l3))))
	switch aU + -12 {
	case 0:
		Q = 116
		goto m
	default:
		d = 64
		goto a
	case 4, 5:
		goto D
	}
t:
	aI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aI)
	goto d
u:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aF)
	aG = i(*B(p.Add(a, u(l3))))
	switch aG + -12 {
	case 0:
		G = 116
	default:
		d = 64
		goto a
	case 4, 5:
		goto E
	}
F:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3+G)), 0, 4)))
	d = aH
	goto a
E:
	G = 100
	goto F
k:
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aW)
	goto d
B:
	P = 64
	goto C
m:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l3+Q)), 0, 4)))
	d = aV
	goto a
D:
	Q = 100
	goto m
}
func Fn27078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var af, c, N, ag, ah, ai, O, aj, ak, al, P, am, an, x, ao, s i
	var f, ap, aq, ar, as, at, au, d, av, A, n, aw, Q, o, R, T i
	var ax, y, t, U, V, W, ay, az, aA, aB, C, D, aC, aD, e, aE i
	var q, aF, r, X, Y, aG, z, w, Z, aa, ab, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, ac, E, aU, aV, aW, aX, aY, ad i
	var F, ae, G, K, aZ, a0, g, a1, a2, a3, a4, a5, a6, L, l, a7 i
	var a8, a9, ba, bb, bc i
	var bd, be j
	af = m.G0
	c = af - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	N = c + 40
	*I(p.Add(a, v(u(c))+36)) = N
	if l3 != 0 {
		goto e
	}
	P = 842672
f:
	am = Fn27079(m, l0, l1, l2, P, c+36)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		L = 1
		goto b
	}
	x = l5 + 4
	ao = *I(p.Add(a, v(u(c))+36))
	s = ao
c:
	if s == N {
		L = 0
		goto b
	}
	f = Fn27002(m, c+12, s+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = i(*S(p.Add(a, v(u(c))+23)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	as = *I(p.Add(a, v(u(c))+24))
	at = i(*S(p.Add(a, v(u(c))+35)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn16235(m, 424, au, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if aq < 0 {
		goto g
	}
	A = f
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	n = d + 20
	aw = 4
	if at < 0 {
		goto i
	}
	Q = c + 24
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))) = b(aw)
	o = 0
k:
	R = n + o
	if o == 192 {
		goto l
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(T)
	if T != 0 {
		o = o + 1
		goto k
	}
m:
	*H(p.Add(a, v(u(n))+2)) = h(o)
	y = 0
	t = o + 8
n:
	U = n + t
	if y == 192 {
		goto o
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(V)
	W = 1
	if V != 0 {
		y = y + W
		t = t + W
		goto n
	}
p:
	az = t + -5
	*H(p.Add(a, u(n))) = h(az)
	aA = i(*H(p.Add(a, v(u(n))+2)))
	aB = t - aA + -8
	*H(p.Add(a, v(u(n))+4)) = h(aB)
	*I(p.Add(a, v(u(d))+420)) = 9532
	*I(p.Add(a, v(u(d))+416)) = 515174
	C = 0
	*I(p.Add(a, v(u(d))+16)) = C
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(d))) = l4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = D
	if D == C {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = d + 8
q:
	*I(p.Add(a, v(u(d))+12)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = d
	aC = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = aC + 1
	aD = *I(p.Add(a, v(u(l0))+12))
	e = Fn16235(m, 424, aD, 9685386)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto r
	}
	if e == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 8))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	q = e + 20
	aF = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))) = b(aF)
	r = 0
s:
	X = q + r
	if r == 192 {
		goto t
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X+7)), 0, 1))) = b(Y)
	if Y != 0 {
		r = r + 1
		goto s
	}
u:
	*H(p.Add(a, v(u(q))+2)) = h(r)
	z = 0
	w = r + 8
v:
	Z = q + w
	if z == 192 {
		goto w
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[10]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aa)
	ab = 1
	if aa != 0 {
		z = z + ab
		w = w + ab
		goto v
	}
x:
	aI = w + -5
	*H(p.Add(a, u(q))) = h(aI)
	aJ = i(*H(p.Add(a, v(u(q))+2)))
	aK = w - aJ + -8
	*H(p.Add(a, v(u(q))+4)) = h(aK)
	*I(p.Add(a, v(u(e))+420)) = 9539
	*I(p.Add(a, v(u(e))+416)) = 515174
	ac = 0
	*I(p.Add(a, v(u(e))+16)) = ac
	*J(p.Add(a, u(e))) = 0
	E = *I(p.Add(a, u(x)))
	*I(p.Add(a, v(u(e))+8)) = E
	if E == ac {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = e + 8
y:
	*I(p.Add(a, v(u(e))+12)) = x
	*I(p.Add(a, v(u(l5))+4)) = e
	aU = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = aU + 1
	aV = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aV {
		goto z
	}
	aW = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aW)
	a = m.M
z:
	aX = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aX {
		goto A
	}
	aY = *I(p.Add(a, u(f)))
	Fn9058(m, aY)
	a = m.M
A:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if ad == 0 {
		goto B
	}
	F = ad
C:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ae != 0 {
		F = ae
		goto C
	}
	s = F
	goto c
e:
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	ai = *I(p.Add(a, k[22]))
	if ai < ag {
		goto D
	}
	O = 17821000
E:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O+aj<<2)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	P = al
	goto f
D:
	O = ah
	goto E
b:
	l = *I(p.Add(a, v(u(c))+40))
	if l == 0 {
		goto F
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn27080(m, a7)
	a = m.M
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn27080(m, a8)
	a = m.M
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 39, 1))))
	if -1 < a9 {
		goto G
	}
	ba = *I(p.Add(a, v(u(l))+28))
	Fn9058(m, ba)
	a = m.M
G:
	bb = i(*S(p.Add(a, v(u(l))+27)))
	if -1 < bb {
		goto H
	}
	bc = *I(p.Add(a, v(u(l))+16))
	Fn9058(m, bc)
	a = m.M
H:
	Fn9018(m, l, 40)
	a = m.M
F:
	m.G0 = c + 48
	return L
a:
	a0 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if g == 0 {
		goto I
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn27080(m, a1)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn27080(m, a2)
	a = m.M
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 39, 1))))
	if -1 < a3 {
		goto J
	}
	a4 = *I(p.Add(a, v(u(g))+28))
	Fn9058(m, a4)
	a = m.M
J:
	a5 = i(*S(p.Add(a, v(u(g))+27)))
	if -1 < a5 {
		goto K
	}
	a6 = *I(p.Add(a, v(u(g))+16))
	Fn9058(m, a6)
	a = m.M
K:
	Fn9018(m, g, 40)
	a = m.M
I:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	return 0
d:
	aQ = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aQ {
		goto L
	}
	aR = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aR)
	a = m.M
L:
	aS = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aS {
		goto M
	}
	aT = *I(p.Add(a, u(f)))
	Fn9058(m, aT)
	a = m.M
M:
	L = 1
	goto b
g:
	A = ar
	goto h
r:
	aL = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < aM {
		goto N
	}
	aN = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, aN)
	a = m.M
N:
	aO = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < aO {
		goto O
	}
	aP = *I(p.Add(a, u(f)))
	Fn9058(m, aP)
	a = m.M
O:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
i:
	Q = as
	goto j
l:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(ax)
	goto m
o:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(ay)
	goto p
t:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X+7)), 0, 1))) = b(aG)
	goto u
w:
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aH)
	goto x
B:
	G = s
P:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if base.B2i32(G == aZ) == 0 {
		G = K
		goto P
	}
	s = K
	goto c
}
func Fn27142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aa, c, ab, ac, k, ad, w, x, d, y, e, ae, af, ag, ah, ai i
	var aj, z, ak, al, A, am, an, l, ao, ap, aq, ar, C, D, E, as i
	var n, F, at, f, g, o, G, H, J, K, q, au, r, L, N, O i
	var av, aw, ax, ay, az, aA, aB, s, aC, aD, aE, aF, P, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, Q, aR, aS, R, aT, aU, aV, aW i
	var aX, aY, aZ, T, a0, a1, a2, a3, a4, a5, a6, a7, U, a8, a9, t i
	var ba, bb, bc, V, bd, be, bf, bg, bh, W, h, bi, X, Y, Z i
	var bj, bk, bl j
	_ = bi
	aa = m.G0
	c = aa - 480
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 316, 4)))
	k = m.T0[ac].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if w == x {
		goto d
	}
	d = w
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = y + 32
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4)))
	af = *I(p.Add(a, v(u(l5))+16))
	if ae == af {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 484, 4)))
	ai = Fn46362(m, ag, ah, l3, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(l5))+28))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+-48)), 0, 4)))
	A = e + al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	l = m.T0[an].(func(*base.Module, i) i)(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	ar = *I(p.Add(a, v(u(l1))+484))
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = C
	if aq < C {
		goto i
	}
	D = l
j:
	*I(p.Add(a, v(u(c))+48)) = ar + D
	E = c + 80
	as = m.G0
	n = as - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 48
	if z == 0 {
		q = E
		goto f
	}
	F = c + 464
	at = *I(p.Add(a, v(u(n))+12))
	f = E
	g = z
	o = at
g:
	if f != F {
		goto k
	}
	q = F
f:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(au)
	r = c + 80
	L = Fn9478(m, r)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	O = 64
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 108, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i, i, i) i)(m, N, r, L+r, O, c+O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if L != ax {
		goto l
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if az == 0 {
		goto m
	}
l:
	*I(p.Add(a, v(u(c))+16)) = c + 80
	Fn52178(m, 1059, 0, c+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	Z = 1
n:
	m.G0 = c + 480
	return Z
d:
	Z = 0
	goto n
a:
	return 0
c:
	W = d + 4
	h = *I(p.Add(a, v(u(k))+4))
	bi = base.B2i32(d == h)
	if d == h {
		goto o
	}
	X = W
p:
	if d == h {
		goto q
	}
	Y = W
r:
	if Y == x {
		goto d
	}
	d = X
	goto h
s:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < be {
		goto t
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bf)
	a = m.M
t:
	if aJ != 0 {
		goto b
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))))
	if bg != 1 {
		goto c
	}
	*I(p.Add(a, v(u(c))+32)) = c + 80
	Fn52178(m, 1826, 0, c+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
e:
	aO = *I(p.Add(a, v(u(l5))+24))
	aP = *I(p.Add(a, v(u(l5))+12))
	if aO == aP {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	if y != 0 {
		goto u
	}
	Q = 0
v:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+-48)), 0, 4)))
	R = Q + aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 132, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	T = l4 + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	bl = m.T0[a1].(func(*base.Module, i) j)(m, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn48439(m, aX, bl, aV, c+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto b
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if a5 != 1 {
		goto c
	}
	a6 = *I(p.Add(a, u(e)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+-48)), 0, 4)))
	U = e + a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 4)))
	t = m.T0[a9].(func(*base.Module, i) i)(m, U)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if bc < 0 {
		goto w
	}
	V = t
x:
	*I(p.Add(a, u(c))) = V
	Fn52178(m, 1826, 0, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
i:
	D = ap
	goto j
y:
	q = f
	goto f
k:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
	if G != 0 {
		H = 1
		f = f + H
		g = g + H
		goto g
	}
	J = o + 4
	*I(p.Add(a, v(u(n))+12)) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K != 0 {
		g = K
		o = J
		goto g
	}
	goto y
m:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	s = Fn11138(m, c+64, c+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 132, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+-48)), 0, 4)))
	P = l4 + aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	bj = m.T0[aH].(func(*base.Module, i) j)(m, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto z
	}
	aJ = Fn48439(m, aD, bj, s, c+79)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		goto s
	}
z:
	aL = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aM {
		goto A
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
A:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
u:
	Q = e
	goto v
w:
	V = bb
	goto x
o:
	X = d
	goto p
q:
	Y = h
	goto r
}
func Fn27699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var al u
	a := m.M
	var am, an, d, P, ao, ap, Q, s, e, aq, R, ar, as, at, au, av i
	var aw, S, T, ax, l, V, ay, az, t, n, W, w, aA, X, aB, Y i
	var Z, aC, aD, aE, c, aF, aG, x, aa, aH, y, ab, f, ac, z, aI i
	var aJ, aK, ad, g, aL, A, C, aM, aN, D, ae, o, af, E, ag, F i
	var aO, G, H, aP, K, L, ah, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var q, aZ, ai, r, h, a0, aj, N, ak, O, a1, a2 i
	var a3 j
	_, _, _, _, _, _ = ao, aC, aS, aV, aX, a2
	am = 0
	an = m.G0
	d = an - 32
	m.G0 = d
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	ao = Fn9563(m, P+4, am)
	a = m.M
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(ap)
	Q = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18380628, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18380632), 4)))))
	if s == e {
		q = Q
		goto c
	}
	if e == 1 {
		goto e
	}
	if aq != 3 {
		goto e
	}
	R = 0
	Fn52178(m, 1779, R, R)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 1
c:
	aZ = 0
	ai = *I(p.Add(a, k[23]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aZ)
	r = ai + 4
k:
	al++
	if al&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aj = 0
	N = h & 2147483647
	if N == 1 {
		goto l
	}
	ak = h + -1
m:
	if N == 2147483647 {
		goto n
	}
	O = ak
o:
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(h), base.Ui32(O)))
	if h != a1 {
		goto k
	}
	if O != 0 {
		goto f
	}
	if a0 != 0 {
		goto p
	}
	if -1 < h {
		goto f
	}
p:
	a2 = Fn9368(m, r, N)
	a = m.M
f:
	m.G0 = d + 32
	return q
e:
	if e == 1 {
		goto q
	}
	if s != 0 {
		goto b
	}
	if e != 2 {
		goto b
	}
q:
	as = 0
	at = *I(p.Add(a, k[24]))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, at, i(508), 4)))))
	if as < au {
		goto r
	}
	av = *I(p.Add(a, k[24]))
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, av, i(512), 4)))))
	if aw < 1 {
		goto b
	}
r:
	S = 1
	if e != S {
		goto s
	}
	T = 0
	Fn52178(m, 3116, T, T)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		q = S
		goto c
	}
a:
	return 0
b:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+i(k[25]))), 0, 4))) = e
	c = Fn9626(m, d+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = 0
	aa = Fn64572(m, aG, 65536, x, x)
	a = m.M
	if aa == x {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 3
t:
	aH = *I(p.Add(a, u(c)))
	y = 0
	ab = Fn64572(m, aH, 2, y, y)
	a = m.M
	if ab == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 10034
u:
	f = 0
v:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[26]))), 0, 1))))
	if ac == 47 {
		goto g
	}
	if ac == 92 {
		goto g
	}
	f = f + -1
	goto v
s:
	l = 3117
	V = 0
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	t = V
	n = -40
w:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[19]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[20]))), 0, 4)))
	if l < w {
		goto h
	}
	if W+w <= l {
		goto h
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	X = 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+(l-w)<<(uint(X)%32)+t<<(uint(X)%32))), 0, 4)))
	Z = aB
x:
	aC = Fn24115(m, l1, l, V, 1, Z, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
y:
	Z = 433701
	goto x
h:
	Y = n + 4
	if Y != 0 {
		t = W + t
		n = Y
		goto w
	}
	goto y
g:
	z = 0
	if f != -6 {
		g = z
		goto d
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[27]))), 0, 1))))
	if aI != 112 {
		g = z
		goto d
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[28]))), 0, 1))))
	if aJ != 108 {
		g = z
		goto d
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[29]))), 0, 1))))
	if aK == 95 {
		goto z
	}
	ad = 0
A:
	g = ad
d:
	if g == 0 {
		goto i
	}
	aL = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aL, 512, A, A)
	a = m.M
	if C == A {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = g
	aM = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aM
i:
	aN = *I(p.Add(a, u(c)))
	D = 0
	ae = Fn64572(m, aN, 128, D, D)
	a = m.M
	if ae == D {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 4600
B:
	o = 28
C:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[30]))), 0, 1))))
	if af == 47 {
		goto j
	}
	if af == 92 {
		goto j
	}
	E = -1
	ag = o + E
	if ag != E {
		o = ag
		goto C
	}
	F = E
D:
	aO = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aO, 64, G, G)
	a = m.M
	if H == G {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 27 - F
	*I(p.Add(a, u(H))) = F + 506343
E:
	aP = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, aP, 256, K, K)
	a = m.M
	if L == K {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 13
	*I(p.Add(a, u(L))) = 377081
F:
	ah = 2
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s<<(uint(ah)%32)+i(k[31]))), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e<<(uint(ah)%32)+i(k[31]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = aR
	*I(p.Add(a, u(d))) = aQ
	aS = Fn9627(m, c, 10034, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto G
	}
	aX = Fn9629(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = 0
	goto c
z:
	ad = 305676
	goto A
G:
	aU = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aV = Fn9629(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
j:
	F = o
	goto D
l:
	ak = aj
	goto m
n:
	O = aj
	goto o
}
func Fn28616(m *base.Module, l0 int32) {
	a := m.M
	var O, P, Q, R, S, T, U, V, W, X, c, Y, e, Z, l, aa i
	var n, o, ab, t, w, ac, q, x, ad, ae, y, af, ag, ah, ai, aj i
	var z, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, d, r, A i
	var B, s, C, D, b, E, f, aw, ax, ay, az, aA, F, g, G, k i
	var H, K, L, aB, N, aC, aD, aE, aF i
	var h j
	_ = Z
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 748, 4)))
	Fn9058(m, O)
	a = m.M
	P = *I(p.Add(a, v(u(l0))+744))
	Fn9058(m, P)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 752, 4)))
	Fn9058(m, Q)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 756, 4)))
	Fn9058(m, R)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 760, 4)))
	Fn9058(m, S)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 768, 4)))
	Fn9058(m, T)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 772, 4)))
	Fn9058(m, U)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 4)))
	Fn9058(m, V)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	Fn9058(m, W)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 4)))
	Fn9058(m, X)
	a = m.M
	c = *I(p.Add(a, v(u(l0))+764))
	if c == 0 {
	} else {
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		e = *I(p.Add(a, v(u(c))+4))
		Z = base.B2i32(e < 0)
		if e < 0 {
			l = Y
		} else {
			l = e
		}
		if l == 0 {
			q = c
			x = e
		} else {
			aa = *I(p.Add(a, v(u(c))+8))
			if e < 0 {
				n = aa
			} else {
				n = c + 8
			}
			o = n
			for {
				ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				Fn9058(m, ab)
				a = m.M
				t = o + 4
				if u(t) < u(n+l<<2) {
					o = t
					continue
				}
				break
				break
			}
			w = *I(p.Add(a, v(u(l0))+764))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
			q = w
			x = ac
		}
		if -1 < x {
			y = q
		} else {
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
			Fn9058(m, ad)
			a = m.M
			ae = *I(p.Add(a, v(u(l0))+764))
			y = ae
		}
		Fn9058(m, y)
		a = m.M
	}
	af = *I(p.Add(a, v(u(l0))+784))
	Fn9058(m, af)
	a = m.M
	ag = *I(p.Add(a, v(u(l0))+788))
	Fn9058(m, ag)
	a = m.M
	ah = *I(p.Add(a, v(u(l0))+792))
	Fn9058(m, ah)
	a = m.M
	ai = *I(p.Add(a, v(u(l0))+796))
	Fn9058(m, ai)
	a = m.M
	aj = *I(p.Add(a, v(u(l0))+800))
	Fn9058(m, aj)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if z != 0 {
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
		Fn9058(m, ak)
		a = m.M
		al = *I(p.Add(a, v(u(l0))+844))
		am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
		Fn9058(m, am)
		a = m.M
		an = *I(p.Add(a, v(u(l0))+844))
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
		Fn9058(m, ao)
		a = m.M
		ap = *I(p.Add(a, v(u(l0))+844))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
		Fn9058(m, aq)
		a = m.M
		ar = *I(p.Add(a, v(u(l0))+844))
		as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 72, 4)))
		Fn9058(m, as)
		a = m.M
		at = *I(p.Add(a, v(u(l0))+844))
		au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 104, 4)))
		Fn9058(m, au)
		a = m.M
		av = *I(p.Add(a, v(u(l0))+844))
		d = 76
		r = av
		for {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4)))
			if A == 0 {
				s = r
			} else {
				Fn9058(m, A)
				a = m.M
				B = *I(p.Add(a, v(u(l0))+844))
				*I(p.Add(a, base.MemoryEA(m, v(u(B+d)), 0, 4))) = 0
				s = B
			}
			C = *I(p.Add(a, base.MemoryEA(m, v(u(s+d+4)), 0, 4)))
			if C == 0 {
				b = s
			} else {
				Fn9058(m, C)
				a = m.M
				D = *I(p.Add(a, v(u(l0))+844))
				*I(p.Add(a, base.MemoryEA(m, v(u(D+d+4)), 0, 4))) = 0
				b = D
			}
			E = d + 8
			if E != 100 {
				d = E
				r = b
				continue
			}
			break
			break
		}
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+784)), 0, 8))) = h
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+800)), 0, 4))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+792)), 0, 8))) = h
		*I(p.Add(a, v(u(l0))+608)) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = f
		*I(p.Add(a, v(u(b))+72)) = f
		*J(p.Add(a, v(u(b))+48)) = h
		*I(p.Add(a, v(u(b))+40)) = 1
		*J(p.Add(a, v(u(b))+32)) = h
		aw = *I(p.Add(a, u(b)))
		Fn9058(m, aw)
		a = m.M
		ax = *I(p.Add(a, v(u(l0))+844))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
		Fn9058(m, ay)
		a = m.M
		az = *I(p.Add(a, v(u(l0))+844))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
		Fn9058(m, aA)
		a = m.M
		F = *I(p.Add(a, v(u(l0))+844))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
		if g == f {
			N = F
		} else {
			G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
			if G == 0 {
			} else {
				k = G
				for {
					H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					Fn15483(m, k+8)
					a = m.M
					Fn9058(m, k)
					a = m.M
					if H != 0 {
						k = H
						continue
					}
					break
					break
				}
			}
			K = *I(p.Add(a, u(g)))
			L = 0
			*I(p.Add(a, u(g))) = L
			if K == L {
			} else {
				Fn9058(m, K)
				a = m.M
			}
			Fn9018(m, g, 28)
			a = m.M
			aB = *I(p.Add(a, v(u(l0))+844))
			N = aB
		}
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 4)))
		Fn9058(m, aC)
		a = m.M
		aD = *I(p.Add(a, v(u(l0))+844))
		aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 100, 4)))
		Fn9058(m, aE)
		a = m.M
		aF = *I(p.Add(a, v(u(l0))+844))
		Fn9058(m, aF)
		a = m.M
	} else {
		*I(p.Add(a, v(u(l0))+608)) = 0
	}
	base.MemoryFill(m, l0+720, i(0), i(128))
	return
}
func Fn35225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var S, b, T, U, V, W, E, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var e, f, g, h, k, l, n, o, q, G, H, K, L, aH, t, w d
	var x, y, z, A, B, C, aI, aJ, r, N, O, P, Q, aK, c, R d
	var s, aL j
	_ = aE
	S = m.G0
	b = S - 80
	m.G0 = b
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	f = *D(p.Add(a, v(u(l2))+16))
	g = *D(p.Add(a, v(u(l2))+8))
	h = *D(p.Add(a, u(l2)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	l = *D(p.Add(a, v(u(l1))+16))
	n = *D(p.Add(a, v(u(l1))+8))
	o = *D(p.Add(a, u(l1)))
	if l0 == 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 104, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
d:
	E = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = E
	*I(p.Add(a, v(u(b))+32)) = E
	*I(p.Add(a, v(u(b))+24)) = 10841228
	q = d(0)
	if base.F64_lt(n, h) != 0 {
		c = q
		goto b
	}
	if base.F64_lt(g, o) != 0 {
		c = q
		goto b
	}
	if base.F64_gt(n, g) != 0 {
		goto f
	}
	G = n
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = G
	if base.F64_lt(o, h) != 0 {
		goto h
	}
	H = o
i:
	*D(p.Add(a, v(u(b))+40)) = H
	if base.F64_lt(k, f) != 0 {
		c = q
		goto b
	}
	if base.F64_lt(e, l) != 0 {
		c = q
		goto b
	}
	if base.F64_gt(k, e) != 0 {
		goto j
	}
	K = k
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = K
	if base.F64_lt(l, f) != 0 {
		goto l
	}
	L = l
m:
	*D(p.Add(a, v(u(b))+48)) = L
	aH = Fn35219(m, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = aH
b:
	m.G0 = b + 80
	if base.F64_eq(c, c) != 0 {
		goto n
	}
	R = d(0)
o:
	return R
a:
	aD = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto p
	}
	m.ExcPending = 1
c:
	return d(0)
e:
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 148, 4)))
	t = m.T0[Z].(func(*base.Module, i, d) d)(m, l0, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 148, 4)))
	w = m.T0[ac].(func(*base.Module, i, d) d)(m, l0, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 148, 4)))
	x = m.T0[af].(func(*base.Module, i, d) d)(m, l0, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 148, 4)))
	y = m.T0[ai].(func(*base.Module, i, d) d)(m, l0, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 148, 4)))
	z = m.T0[al].(func(*base.Module, i, d) d)(m, l0, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 148, 4)))
	A = m.T0[ao].(func(*base.Module, i, d) d)(m, l0, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 148, 4)))
	B = m.T0[ar].(func(*base.Module, i, d) d)(m, l0, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 148, 4)))
	C = m.T0[au].(func(*base.Module, i, d) d)(m, l0, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = s
	*J(p.Add(a, v(u(b))+40)) = s
	*I(p.Add(a, v(u(b))+24)) = 10841468
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = s
	*J(p.Add(a, v(u(b))+64)) = s
	F = 10841392
	*I(p.Add(a, v(u(b))+32)) = F
	*I(p.Add(a, v(u(b))+56)) = F
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 116, 4)))
	aI = m.T0[ax].(func(*base.Module, i) d)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 120, 4)))
	aJ = m.T0[aA].(func(*base.Module, i) d)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+16)) = aJ
	*D(p.Add(a, v(u(b))+8)) = aI
	r = d(0)
	if base.F64_lt(x, z) != 0 {
		c = r
		goto b
	}
	if base.F64_lt(B, t) != 0 {
		c = r
		goto b
	}
	if base.F64_gt(x, B) != 0 {
		goto q
	}
	N = x
r:
	*D(p.Add(a, v(u(b))+64)) = N
	if base.F64_lt(t, z) != 0 {
		goto s
	}
	O = t
t:
	*D(p.Add(a, v(u(b))+40)) = O
	if base.F64_lt(y, A) != 0 {
		c = r
		goto b
	}
	if base.F64_lt(C, w) != 0 {
		c = r
		goto b
	}
	if base.F64_gt(y, C) != 0 {
		goto u
	}
	P = y
v:
	*D(p.Add(a, v(u(b))+72)) = P
	if base.F64_lt(w, A) != 0 {
		goto w
	}
	Q = w
x:
	*D(p.Add(a, v(u(b))+48)) = Q
	aK = Fn35220(m, b+24, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aK
	goto b
f:
	G = g
	goto g
h:
	H = h
	goto i
j:
	K = e
	goto k
l:
	L = f
	goto m
q:
	N = B
	goto r
s:
	O = z
	goto t
u:
	P = C
	goto v
w:
	Q = A
	goto x
p:
	m.G0 = b
	aE = Fn9042(m, i(aL))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	c = d(0)
	goto b
n:
	R = c
	goto o
}
func Fn36107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, c, y, L, N, f, ai, aj, z, e, o, q, r, ak, al, am i
	var O, g, an, A, ao, P, ap, Q, aq, ar, as, l, at, R, au, S i
	var k, T, U, V, av, C, E, aw, W, X, Y, ax, Z, ay, az, aA i
	var aB, n, F, aC, aa, aD, aE, aF, aG, aH, aI, aJ, aK, aL, ab, s i
	var aM, ac, t, aN, ad, w, aO, h, aP, aQ, aR, aS, aT, ae, aU, G i
	var H, aV, af i
	var K, ag, aW d
	var aX, x, aY, aZ, a0 j
	_, _, _ = aF, aI, aS
	ah = m.G0
	c = ah - 48
	m.G0 = c
	y = 4
	L = l3 + y
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	f = Fn33125(m, c+36, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = *I(p.Add(a, u(l3)))
	z = 0
	e = aj
	o = z
	q = z
	r = z
f:
	if e == L {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))))
	K = *D(p.Add(a, v(u(e))+64))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = r * 80
	g = am + O
	aX = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aX
	x = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8))) = x
	*J(p.Add(a, v(u(g))+64)) = x
	*J(p.Add(a, v(u(g))+48)) = x
	*J(p.Add(a, v(u(g))+40)) = x
	*D(p.Add(a, v(u(g))+24)) = base.F64_abs(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = ak
	if al != 0 {
		goto h
	}
	ag = K
i:
	*D(p.Add(a, v(u(g))+16)) = ag
	an = *I(p.Add(a, u(f)))
	A = an + O
	ao = *I(p.Add(a, v(u(e))+16))
	switch ao {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
m:
	R = A + 32
	au = m.G0
	S = 16
	k = au - S
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = R
	Fn33815(m, k+12)
	a = m.M
	*I(p.Add(a, v(u(k))+8)) = R
	Fn33816(m, k+8)
	a = m.M
	m.G0 = k + S
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	T = base.F64_gt(aW, d(0))
	if T != 0 {
		goto n
	}
	U = o
o:
	V = *I(p.Add(a, v(u(e))+4))
	if V == 0 {
		goto p
	}
	av = Fn31424(m, V)
	a = m.M
	W = av
q:
	e = W
	o = U
	q = q + T
	r = r + 1
	goto f
c:
	return
d:
	m.G0 = c + 48
	return
r:
	aN = m.G0
	ad = 16
	w = aN - ad
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = f
	Fn33790(m, w+12)
	a = m.M
	m.G0 = w + ad
	aO = *I(p.Add(a, u(l3)))
	h = aO
s:
	if h == L {
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	if aP < 0 {
		goto t
	}
	aQ = Fn30573(m, l3, h+76)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = Fn31097(m, aQ+64, h+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
t:
	ae = *I(p.Add(a, v(u(h))+4))
	if ae == 0 {
		goto u
	}
	aU = Fn31424(m, ae)
	a = m.M
	af = aU
v:
	h = af
	goto s
e:
	aM = m.G0
	ac = 16
	t = aM - ac
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = f
	Fn33790(m, t+12)
	a = m.M
	m.G0 = t + ac
	goto d
a:
	aK = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = m.G0
	ab = 16
	s = aL - ab
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = f
	Fn33790(m, s+12)
	a = m.M
	m.G0 = s + ab
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto c
g:
	if q == N {
		goto e
	}
	if q != 1 {
		goto w
	}
	X = 8
	Y = c + 16
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = ax + o*80
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Z+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = ay
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aY
	az = Fn30573(m, l3, c+X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, u(f)))
	n = aB
	F = 0
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if n == aC {
		goto e
	}
	if F == o {
		goto y
	}
	aa = Fn30573(m, l3, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 8))) = aZ
	aE = *I(p.Add(a, u(Y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+52)), 0, 4))) = aE
	aF = Fn31097(m, az+64, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
y:
	n = n + 80
	F = F + 1
	goto x
h:
	ag = base.F64_neg(K)
	goto i
b:
	Fn33795(m, l, A+32, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto m
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 4, 4)))
	as = Fn33797(m, l2, ar)
	a = m.M
	l = as
	goto b
k:
	Q = *I(p.Add(a, v(u(e))+24))
	if Q < 0 {
		l = l1 + y
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	l = aq + Q*24
	goto b
j:
	P = *I(p.Add(a, v(u(e))+24))
	if P < 0 {
		l = l0 + y
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = ap + P*24
	goto b
n:
	U = r
	goto o
p:
	C = e
z:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if C != aw {
		C = E
		goto z
	}
	W = E
	goto q
w:
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aH)
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+4)) = l4
	*I(p.Add(a, u(c))) = l4
	aI = Fn33127(m, f, c+8, c+4, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
u:
	G = h
A:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aV {
		G = H
		goto A
	}
	af = H
	goto v
}
func Fn36155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, c, C, P, Q, f, aq, ar, E, e, q, r, s, as, at, au i
	var R, h, av, F, aw, S, ax, T, ay, az, aA, l, g, t, U, w i
	var V, aB, W, n, X, Y, Z, aC, G, H, aD, aa, ab, ac, aE, ad i
	var aF, aG, aH, aI, o, K, aJ, ae, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, af, x, aT, ag, y, aU, ah, z, aV, k, aW, aX, aY, aZ, a0 i
	var ai, a1, L, N, a2, aj i
	var O, ak, al, am, a3 d
	var a4, A, an, ao, a5, a6, a7 j
	_, _, _ = aM, aP, aZ
	ap = m.G0
	c = ap - 48
	m.G0 = c
	C = 4
	P = l3 + C
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	f = Fn31093(m, c+36, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *I(p.Add(a, u(l3)))
	E = 0
	e = ar
	q = E
	r = E
	s = E
f:
	if e == P {
		goto g
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))))
	O = *D(p.Add(a, v(u(e))+64))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = s * 80
	h = au + R
	a4 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a4
	A = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8))) = A
	*J(p.Add(a, v(u(h))+64)) = A
	*J(p.Add(a, v(u(h))+48)) = A
	*J(p.Add(a, v(u(h))+40)) = A
	*D(p.Add(a, v(u(h))+24)) = base.F64_abs(O)
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = as
	if at != 0 {
		goto h
	}
	ak = O
i:
	*D(p.Add(a, v(u(h))+16)) = ak
	av = *I(p.Add(a, u(f)))
	F = av + R
	aw = *I(p.Add(a, v(u(e))+16))
	switch aw {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
m:
	V = F + 32
	aB = m.G0
	W = 16
	n = aB - W
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = V
	Fn31844(m, n+12)
	a = m.M
	*I(p.Add(a, v(u(n))+8)) = V
	Fn31845(m, n+8)
	a = m.M
	m.G0 = n + W
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	X = base.F64_gt(a3, d(0))
	if X != 0 {
		goto n
	}
	Y = q
o:
	Z = *I(p.Add(a, v(u(e))+4))
	if Z == 0 {
		goto p
	}
	aC = Fn31424(m, Z)
	a = m.M
	aa = aC
q:
	e = aa
	q = Y
	r = r + X
	s = s + 1
	goto f
b:
	return
d:
	m.G0 = c + 48
	return
r:
	aU = m.G0
	ah = 16
	z = aU - ah
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = f
	Fn31833(m, z+12)
	a = m.M
	m.G0 = z + ah
	aV = *I(p.Add(a, u(l3)))
	k = aV
s:
	if k == P {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	if aW < 0 {
		goto t
	}
	aX = Fn30633(m, l3, k+76)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = Fn31097(m, aX+64, k+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
t:
	ai = *I(p.Add(a, v(u(k))+4))
	if ai == 0 {
		goto u
	}
	a1 = Fn31424(m, ai)
	a = m.M
	aj = a1
v:
	k = aj
	goto s
e:
	aT = m.G0
	ag = 16
	y = aT - ag
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = f
	Fn31833(m, y+12)
	a = m.M
	m.G0 = y + ag
	goto d
c:
	aR = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = m.G0
	af = 16
	x = aS - af
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = f
	Fn31833(m, x+12)
	a = m.M
	m.G0 = x + af
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto b
g:
	if r == Q {
		goto e
	}
	if r != 1 {
		goto w
	}
	ab = 8
	ac = c + 16
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ad = aE + q*80
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = aF
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = a5
	aG = Fn30633(m, l3, c+ab)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	aI = *I(p.Add(a, u(f)))
	o = aI
	K = 0
x:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if o == aJ {
		goto e
	}
	if K == q {
		goto y
	}
	ae = Fn30633(m, l3, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 8))) = a6
	aL = *I(p.Add(a, u(ac)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+52)), 0, 4))) = aL
	aM = Fn31097(m, aG+64, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
y:
	o = o + 80
	K = K + 1
	goto x
h:
	ak = base.F64_neg(O)
	goto i
a:
	g = F + 32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if t != U {
		goto z
	}
	an = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = an
	ao = 9218868437227405311
	*J(p.Add(a, v(u(g))+8)) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = an
	*J(p.Add(a, v(u(g))+16)) = ao
A:
	goto m
l:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 4, 4)))
	aA = Fn31840(m, l2, az)
	a = m.M
	l = aA
	goto a
k:
	T = *I(p.Add(a, v(u(e))+24))
	if T < 0 {
		l = l1 + C
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	l = ay + T*24
	goto a
j:
	S = *I(p.Add(a, v(u(e))+24))
	if S < 0 {
		l = l0 + C
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = ax + S*24
	goto a
z:
	al = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = am
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = am
	*D(p.Add(a, v(u(g))+32)) = al
	w = t + 24
B:
	if w == U {
		goto A
	}
	Fn30812(m, g, w)
	a = m.M
	w = w + 24
	goto B
n:
	Y = s
	goto o
p:
	G = e
C:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aD {
		G = H
		goto C
	}
	aa = H
	goto q
w:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aO)
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+4)) = l4
	*I(p.Add(a, u(c))) = l4
	aP = Fn31095(m, f, c+8, c+4, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	goto r
u:
	L = k
D:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != a2 {
		L = N
		goto D
	}
	aj = N
	goto v
}
func Fn42821(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var bB, x, bC, bD, bE, bF, bG, bH, ay, aW, aX, af, O, ag, bI, P i
	var az, bJ, bK, Q, aA, bL, R, bM, S, aB, bN, bO, bP, T, aC, bQ i
	var bR, E, U, aY, aZ, a0, bS, V, aD, bT, F, W, a1, bU, aE, a2 i
	var a3, ah, X, ai, aj, bV, bW, bX, bY, bZ i
	var ak, Y, a4, k, Z, b0, b1, b2, aa, b3, aF, b, aG, f, b4, al d
	var am, b5, b6, b7, b8, s, b9, an, ao, ca, cb, cc, cd, t, g, ce d
	var a5, l, a6, c, a7, K, a8, a9, ab, ba, aH, bb, bc, ac, L, cf d
	var cg, ch, ci, ap, aI, N, cj, aq, ar, ck, cl, cm, cn, G, co, bd d
	var be, bf, bg, cp, cq, cr, bh, cs, bi, bj, ct, cu, w, y, n, aJ d
	var o, bk, bl, cv, cw, bm, bn, aK, as, bo, e, at, aL, aM, aN, aO d
	var aP, z, cx, cy, au, av, cz, cA, cB, cC, H, bp, bq, cD, A, C d
	var q, aQ, r, br, bs, cE, cF, bt, bu, aR, aw, ax, bv, ad, cG, cH d
	var cI, ae, cJ, aS, h, bw d
	var bx, aT, aU, by, bz, bA, aV, cK j
	_, _ = bY, bZ
	bB = m.G0
	x = bB - 32
	m.G0 = x
	bC = base.AtomicLoad32_8u(m, i(0), i(18375984))
	if bC&1 != 0 {
		goto n
	}
	bD = Fn8947(m, 18375984)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	if bD == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375976, 8))) = 4609753056924675352
	Fn8949(m, 18375984)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
n:
	ak = Fn33775(m, l2, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	Y = d(0)
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch bH {
	case 0:
		aI = l3
		goto o
	case 1:
		goto v
	case 2, 3:
		goto w
	default:
		e = l2
		at = l3
		aL = Y
		aM = Y
		aN = Y
		aO = Y
		aP = Y
	}
p:
	z = aN
	aZ = -9
x:
	a0 = aZ + 1
	if a0 == 0 {
		goto y
	}
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bS = m.G0
	V = bS - 16
	m.G0 = V
	aD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(aD) {
		goto z
	}
	if u(aD) < 1045430272 {
		H = z
		goto d
	}
	cy = Fn11985(m, z, d(0), 0)
	a = m.M
	H = cy
d:
	m.G0 = V + 16
	bp = base.F64_mul(cx, H)
	bq = d(1)
	cD = Fn9793(m, base.F64_div(base.F64_add(bp, bq), base.F64_sub(bq, bp)), aL)
	a = m.M
	A = base.F64_mul(aM, cD)
	bz = base.I64_reinterpret_f64(A)
	F = base.I32_wrap_i64(j(v(bz)>>32)) & 2147483647
	if u(F) < 1141899264 {
		goto A
	}
	if base.F64_ne(A, A) != 0 {
		aR = A
		goto j
	}
	aw = base.F64_copysign(d(1.5707963267948966), A)
q:
	ax = base.F64_add(base.F64_add(aw, aw), base.F64_neg(aO))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ax
	if base.F64_lt(base.F64_abs(base.F64_sub(z, ax)), d(1e-10)) == 0 {
		z = ax
		aZ = a0
		goto x
	}
	bU = *I(p.Add(a, v(u(l0))+32))
	if bU != 0 {
		goto B
	}
	*D(p.Add(a, u(l5))) = base.F64_neg(ax)
B:
	bv = d(0)
	if base.F64_ne(e, bv) != 0 {
		goto C
	}
	if base.F64_eq(at, d(0)) != 0 {
		bw = bv
		goto D
	}
C:
	ad = base.F64_add(at, aP)
	if base.F64_eq(ad, ad)&base.F64_eq(e, e) != 0 {
		goto E
	}
	h = base.F64_add(e, ad)
a:
	bw = h
D:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bw
	m.G0 = x + 32
	return
c:
	return
o:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bO != 1 {
		bi = ak
		bj = d(0)
		goto F
	}
	N = *D(p.Add(a, u(l0)))
	bP = m.G0
	T = bP - 16
	m.G0 = T
	aC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(N))>>32)) & 2147483647
	if 1072243195 < u(aC) {
		goto G
	}
	if u(aC) < 1045430272 {
		G = N
		goto e
	}
	cj = Fn11985(m, N, d(0), 0)
	a = m.M
	G = cj
e:
	m.G0 = T + 16
	co = *D(p.Add(a, u(l0)))
	bd = d(1)
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	bf = base.F64_mul(G, be)
	bg = d(0.5)
	cp = Fn9793(m, base.F64_div(base.F64_sub(bd, bf), base.F64_add(bf, bd)), base.F64_mul(be, bg))
	a = m.M
	cq = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), co), bg))
	a = m.M
	cr = *D(p.Add(a, v(u(l0))+24))
	bh = base.F64_mul(base.F64_div(cq, cp), cr)
	cs = Fn33775(m, l2, base.F64_add(aI, bh))
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	bi = cs
	bj = bh
F:
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	cu = *D(p.Add(a, v(u(l0))+24))
	w = base.F64_div(base.F64_neg(bi), cu)
	by = base.I64_reinterpret_f64(w)
	E = base.I32_wrap_i64(j(v(by)>>32)) & 2147483647
	if u(E) < 1141899264 {
		goto H
	}
	if base.F64_ne(w, w) != 0 {
		aK = w
		goto k
	}
	as = base.F64_copysign(d(1.5707963267948966), w)
r:
	bo = *D(p.Add(a, base.MemoryEA(m, 0, 18375976, 8)))
	e = l2
	at = aI
	aL = base.F64_mul(ct, d(-0.5))
	aM = w
	aN = base.F64_sub(bo, base.F64_add(as, as))
	aO = base.F64_neg(bo)
	aP = bj
	goto p
v:
	aI = base.F64_neg(l3)
	goto o
w:
	a4 = *D(p.Add(a, v(u(l0))+16))
	k = base.F64_mul(ak, a4)
	Z = *D(p.Add(a, v(u(l0))+24))
	if base.F64_eq(Z, Z)&base.F64_eq(k, k) != 0 {
		goto I
	}
	b = base.F64_add(k, Z)
b:
	aG = *D(p.Add(a, v(u(l0))+8))
	f = base.F64_add(b, b)
	bI = m.G0
	P = bI - 16
	m.G0 = P
	az = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(az) {
		goto J
	}
	if u(az) < 1045430272 {
		s = f
		goto f
	}
	b4 = Fn11985(m, f, d(0), 0)
	a = m.M
	s = b4
f:
	m.G0 = P + 16
	bK = m.G0
	Q = bK - 16
	m.G0 = Q
	aA = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aA) {
		goto K
	}
	if u(aA) < 1044816030 {
		t = d(1)
		goto g
	}
	b9 = Fn11982(m, f, d(0))
	a = m.M
	t = b9
g:
	m.G0 = Q + 16
	if base.F64_ne(ak, d(0)) != 0 {
		goto L
	}
	g = base.F64_mul(aG, t)
M:
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, 0, 18375976, 8)))
	aU = base.I64_reinterpret_f64(g)
	R = base.I32_wrap_i64(j(v(aU)>>32)) & 2147483647
	if u(R) < 1072693248 {
		goto N
	}
	if R+-1072693248|base.I32_wrap_i64(aU) != 0 {
		goto O
	}
	ac = base.F64_add(base.F64_mul(g, d(1.5707963267948966)), d(7.52316384526264e-37))
l:
	L = base.F64_mul(base.F64_add(a5, ac), d(0.5))
	bM = m.G0
	S = bM - 16
	m.G0 = S
	aB = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(L))>>32)) & 2147483647
	if 1072243195 < u(aB) {
		goto P
	}
	if u(aB) < 1044381696 {
		ap = L
		goto m
	}
	cf = Fn11988(m, L, d(0), 0)
	a = m.M
	ap = cf
m:
	m.G0 = S + 16
	e = base.F64_mul(l2, s)
	at = base.F64_sub(base.F64_mul(k, t), base.F64_mul(base.F64_mul(l3, aG), s))
	aL = base.F64_mul(ce, d(0.5))
	aM = ap
	aN = ac
	aO = a5
	aP = d(0)
	goto p
I:
	bx = base.I64_reinterpret_f64(Z)
	ay = base.I32_wrap_i64(j(v(bx) >> 32))
	aW = base.I32_wrap_i64(bx)
	if ay+-1072693248|aW == 0 {
		b0 = Fn11980(m, k)
		a = m.M
		b = b0
		goto b
	}
	aX = i(u(ay)>>30) & 2
	aT = base.I64_reinterpret_f64(k)
	af = aX | base.I32_wrap_i64(j(v(aT)>>63))
	O = base.I32_wrap_i64(j(v(aT)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aT) != 0 {
		goto Q
	}
	switch af {
	default:
		aF = k
	case 2:
		goto R
	case 3:
		goto S
	}
s:
	b = aF
	goto b
Q:
	ag = ay & 2147483647
	if ag|aW != 0 {
		goto T
	}
	b = base.F64_copysign(d(1.5707963267948966), k)
	goto b
S:
	b = d(-3.141592653589793)
	goto b
R:
	b = d(3.141592653589793)
	goto b
T:
	if ag != 2146435072 {
		goto U
	}
	if O == 2146435072 {
		b1 = *D(p.Add(a, base.MemoryEA(m, v(u(af<<3)), 9826144, 8)))
		b = b1
		goto b
	}
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(af<<3)), 9826176, 8)))
	aF = b3
	goto s
U:
	if O == 2146435072 {
		goto V
	}
	if u(O) <= u(ag+67108864) {
		goto W
	}
V:
	b = base.F64_copysign(d(1.5707963267948966), k)
	goto b
W:
	if aX == 0 {
		goto X
	}
	if u(O+67108864) < u(ag) {
		aa = d(0)
		goto Y
	}
X:
	b2 = Fn11980(m, base.F64_abs(base.F64_div(k, Z)))
	a = m.M
	aa = b2
Y:
	switch af {
	default:
		aF = aa
		goto s
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
	}
	b = base.F64_add(base.F64_add(aa, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aa:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(aa, d(-1.2246467991473532e-16)))
	goto b
Z:
	b = base.F64_neg(aa)
	goto b
J:
	if !(u(az) < 2146435072) {
		s = base.F64_sub(f, f)
		goto f
	}
	bJ = Fn11984(m, f, P)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	am = *D(p.Add(a, u(P)))
	switch bJ & 3 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	}
	b5 = Fn11985(m, am, al, 1)
	a = m.M
	s = b5
	goto f
ad:
	b8 = Fn11982(m, am, al)
	a = m.M
	s = base.F64_neg(b8)
	goto f
ac:
	b7 = Fn11985(m, am, al, 1)
	a = m.M
	s = base.F64_neg(b7)
	goto f
ab:
	b6 = Fn11982(m, am, al)
	a = m.M
	s = b6
	goto f
K:
	if !(u(aA) < 2146435072) {
		t = base.F64_sub(f, f)
		goto g
	}
	bL = Fn11984(m, f, Q)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ao = *D(p.Add(a, u(Q)))
	switch bL & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	ca = Fn11982(m, ao, an)
	a = m.M
	t = ca
	goto g
ag:
	cd = Fn11985(m, ao, an, 1)
	a = m.M
	t = cd
	goto g
af:
	cc = Fn11982(m, ao, an)
	a = m.M
	t = base.F64_neg(cc)
	goto g
ae:
	cb = Fn11985(m, ao, an, 1)
	a = m.M
	t = base.F64_neg(cb)
	goto g
L:
	g = base.F64_add(base.F64_mul(t, aG), base.F64_div(base.F64_mul(a4, base.F64_mul(l3, s)), ak))
	goto M
N:
	if 1071644671 < u(R) {
		goto ah
	}
	if u(R+-1048576) < 1044381696 {
		bc = g
		goto t
	}
	l = base.F64_mul(g, g)
	ac = base.F64_add(base.F64_mul(g, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), g)
	goto l
O:
	ac = base.F64_div(d(0), base.F64_sub(g, g))
	goto l
t:
	ac = bc
	goto l
ah:
	a6 = d(1)
	c = base.F64_mul(base.F64_sub(a6, base.F64_abs(g)), d(0.5))
	a7 = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), a6))
	K = base.F64_sqrt(c)
	if u(R) < 1072640819 {
		goto ai
	}
	a8 = base.F64_add(base.F64_mul(K, a7), K)
	aH = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(a8, a8), d(-6.123233995736766e-17)))
aj:
	if aU < 0 {
		goto ak
	}
	bb = aH
al:
	bc = bb
	goto t
ai:
	a9 = d(0.7853981633974483)
	ab = base.F64_reinterpret_i64(base.I64_reinterpret_f64(K) & -4294967296)
	ba = base.F64_div(base.F64_sub(c, base.F64_mul(ab, ab)), base.F64_add(K, ab))
	aH = base.F64_add(base.F64_sub(base.F64_sub(a9, base.F64_add(ab, ab)), base.F64_sub(base.F64_mul(base.F64_add(K, K), a7), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ba, ba)))), a9)
	goto aj
ak:
	bb = base.F64_neg(aH)
	goto al
P:
	if !(u(aB) < 2146435072) {
		ap = base.F64_sub(L, L)
		goto m
	}
	bN = Fn11984(m, L, S)
	a = m.M
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	ci = Fn11988(m, cg, ch, bN&1)
	a = m.M
	ap = ci
	goto m
G:
	if !(u(aC) < 2146435072) {
		G = base.F64_sub(N, N)
		goto e
	}
	bQ = Fn11984(m, N, T)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	ar = *D(p.Add(a, u(T)))
	switch bQ & 3 {
	default:
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	}
	ck = Fn11985(m, ar, aq, 1)
	a = m.M
	G = ck
	goto e
ao:
	cn = Fn11982(m, ar, aq)
	a = m.M
	G = base.F64_neg(cn)
	goto e
an:
	cm = Fn11985(m, ar, aq, 1)
	a = m.M
	G = base.F64_neg(cm)
	goto e
am:
	cl = Fn11982(m, ar, aq)
	a = m.M
	G = cl
	goto e
k:
	as = aK
	goto r
H:
	if 1071382527 < u(E) {
		goto ap
	}
	if 1044381696 <= u(E) {
		n = w
		U = -1
		goto h
	}
	aK = w
	goto k
h:
	aJ = base.F64_mul(n, n)
	o = base.F64_mul(aJ, aJ)
	bk = base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bl = base.F64_mul(aJ, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(E) {
		goto aq
	}
	as = base.F64_sub(n, base.F64_mul(n, base.F64_add(bk, bl)))
	goto r
ap:
	y = base.F64_abs(w)
	if 1072889855 < u(E) {
		goto ar
	}
	if 1072037887 < u(E) {
		goto as
	}
	n = base.F64_div(base.F64_add(base.F64_add(y, y), d(-1)), base.F64_add(y, d(2)))
	U = 0
	goto h
ar:
	if 1073971199 < u(E) {
		goto at
	}
	n = base.F64_div(base.F64_add(y, d(-1.5)), base.F64_add(base.F64_mul(y, d(1.5)), d(1)))
	U = 2
	goto h
as:
	n = base.F64_div(base.F64_add(y, d(-1)), base.F64_add(y, d(1)))
	U = 1
	goto h
at:
	n = base.F64_div(d(-1), y)
	U = 3
	goto h
aq:
	aY = U << 3
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 9826080, 8)))
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 9826112, 8)))
	bm = base.F64_sub(cv, base.F64_sub(base.F64_sub(base.F64_mul(n, base.F64_add(bk, bl)), cw), n))
	if by < 0 {
		goto au
	}
	bn = bm
av:
	aK = bn
	goto k
au:
	bn = base.F64_neg(bm)
	goto av
y:
	aj = Fn41819(m, x+16, -20)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = 395136991450
	*I(p.Add(a, v(u(x))+4)) = 569991
	*I(p.Add(a, u(x))) = 245766
	Fn41820(m, aj, x)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if !(u(aD) < 2146435072) {
		H = base.F64_sub(z, z)
		goto d
	}
	bT = Fn11984(m, z, V)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	av = *D(p.Add(a, u(V)))
	switch bT & 3 {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	}
	cz = Fn11985(m, av, au, 1)
	a = m.M
	H = cz
	goto d
az:
	cC = Fn11982(m, av, au)
	a = m.M
	H = base.F64_neg(cC)
	goto d
ay:
	cB = Fn11985(m, av, au, 1)
	a = m.M
	H = base.F64_neg(cB)
	goto d
ax:
	cA = Fn11982(m, av, au)
	a = m.M
	H = cA
	goto d
j:
	aw = aR
	goto q
A:
	if 1071382527 < u(F) {
		goto aA
	}
	if 1044381696 <= u(F) {
		q = A
		W = -1
		goto i
	}
	aR = A
	goto j
i:
	aQ = base.F64_mul(q, q)
	r = base.F64_mul(aQ, aQ)
	br = base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bs = base.F64_mul(aQ, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(F) {
		goto aB
	}
	aw = base.F64_sub(q, base.F64_mul(q, base.F64_add(br, bs)))
	goto q
aA:
	C = base.F64_abs(A)
	if 1072889855 < u(F) {
		goto aC
	}
	if 1072037887 < u(F) {
		goto aD
	}
	q = base.F64_div(base.F64_add(base.F64_add(C, C), d(-1)), base.F64_add(C, d(2)))
	W = 0
	goto i
aC:
	if 1073971199 < u(F) {
		goto aE
	}
	q = base.F64_div(base.F64_add(C, d(-1.5)), base.F64_add(base.F64_mul(C, d(1.5)), d(1)))
	W = 2
	goto i
aD:
	q = base.F64_div(base.F64_add(C, d(-1)), base.F64_add(C, d(1)))
	W = 1
	goto i
aE:
	q = base.F64_div(d(-1), C)
	W = 3
	goto i
aB:
	a1 = W << 3
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 9826080, 8)))
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 9826112, 8)))
	bt = base.F64_sub(cE, base.F64_sub(base.F64_sub(base.F64_mul(q, base.F64_add(br, bs)), cF), q))
	if bz < 0 {
		goto aF
	}
	bu = bt
aG:
	aR = bu
	goto j
aF:
	bu = base.F64_neg(bt)
	goto aG
E:
	bA = base.I64_reinterpret_f64(ad)
	aE = base.I32_wrap_i64(j(v(bA) >> 32))
	a2 = base.I32_wrap_i64(bA)
	if aE+-1072693248|a2 == 0 {
		cG = Fn11980(m, e)
		a = m.M
		h = cG
		goto a
	}
	a3 = i(u(aE)>>30) & 2
	aV = base.I64_reinterpret_f64(e)
	ah = a3 | base.I32_wrap_i64(j(v(aV)>>63))
	X = base.I32_wrap_i64(j(v(aV)>>32)) & 2147483647
	if X|base.I32_wrap_i64(aV) != 0 {
		goto aH
	}
	switch ah {
	default:
		aS = e
	case 2:
		goto aI
	case 3:
		goto aJ
	}
u:
	h = aS
	goto a
aH:
	ai = aE & 2147483647
	if ai|a2 != 0 {
		goto aK
	}
	h = base.F64_copysign(d(1.5707963267948966), e)
	goto a
aJ:
	h = d(-3.141592653589793)
	goto a
aI:
	h = d(3.141592653589793)
	goto a
aK:
	if ai != 2146435072 {
		goto aL
	}
	if X == 2146435072 {
		cH = *D(p.Add(a, base.MemoryEA(m, v(u(ah<<3)), 9826144, 8)))
		h = cH
		goto a
	}
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(ah<<3)), 9826176, 8)))
	aS = cJ
	goto u
aL:
	if X == 2146435072 {
		goto aM
	}
	if u(X) <= u(ai+67108864) {
		goto aN
	}
aM:
	h = base.F64_copysign(d(1.5707963267948966), e)
	goto a
aN:
	if a3 == 0 {
		goto aO
	}
	if u(X+67108864) < u(ai) {
		ae = d(0)
		goto aP
	}
aO:
	cI = Fn11980(m, base.F64_abs(base.F64_div(e, ad)))
	a = m.M
	ae = cI
aP:
	switch ah {
	default:
		aS = ae
		goto u
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
	}
	h = base.F64_add(base.F64_add(ae, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aR:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(ae, d(-1.2246467991473532e-16)))
	goto a
aQ:
	h = base.F64_neg(ae)
	goto a
aw:
	bX = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 10891920
	bY = Fn8971(m, aj+8)
	a = m.M
	bZ = Fn8959(m, aj)
	a = m.M
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto c
}
func Fn44896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, g, Z, aa, E, ab, F, G, ac, ad, H, ae, af, ag, l i
	var ah, K, ai, aj, ak, c, al, am, n, L, an, o, N, d, O, q i
	var ao, ap, aq, P, e, ar, r, s, as, at, t, Q, h, R, w, T i
	var x, au, y, z, av, A, C, aw, ax, ay, U, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, V, f, D, aN, aO, aP, aQ i
	var W, X i
	var aR, aS j
	_, _, _, _ = az, aG, aL, aP
	Y = m.G0
	b = Y - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 476, 4)))
	E = m.T0[aa].(func(*base.Module, i, i) i)(m, g, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = F
	if E != 0 {
		goto i
	}
	G = 2
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = G
	if E != 0 {
		X = -1
		goto c
	}
k:
	ac = *I(p.Add(a, v(u(l1))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	H = Fn14704(m, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if H != 0 {
		V = H
		goto d
	}
	af = *I(p.Add(a, v(u(l1))+4))
	ag = *I(p.Add(a, v(u(l1))+56))
	l = Fn14822(m, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(l1))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	m.T0[aj].(func(*base.Module, i, i, i))(m, K, l, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = Fn9626(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	L = Fn64572(m, am, 65536, n, n)
	a = m.M
	if L == n {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 1
l:
	an = *I(p.Add(a, u(c)))
	o = 0
	N = Fn64572(m, an, 2, o, o)
	a = m.M
	if N == o {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 10383
m:
	d = 36
n:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[32]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
	}
	d = d + -1
	goto n
a:
	return 0
i:
	G = F
	goto j
c:
	m.G0 = b + 32
	return X
d:
	f = *I(p.Add(a, v(u(l1))+4))
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = D
	*I(p.Add(a, v(u(f))+260)) = D
	*I(p.Add(a, v(u(f))+220)) = D
	aN = *I(p.Add(a, u(f)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 480, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if V != 137 {
		goto o
	}
	W = 0
p:
	X = W
	goto c
e:
	q = 0
	if d == 27 {
		goto q
	}
	if d != 16 {
		e = q
		goto b
	}
q:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[33]))), 0, 1))))
	if ao != 112 {
		e = q
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if ap != 108 {
		e = q
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if aq == 95 {
		goto r
	}
	P = 0
s:
	e = P
b:
	if e == 0 {
		goto f
	}
	ar = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ar, 512, r, r)
	a = m.M
	if s == r {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	as = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = as
f:
	at = *I(p.Add(a, u(c)))
	t = 0
	Q = Fn64572(m, at, 128, t, t)
	a = m.M
	if Q == t {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 756
t:
	h = 36
u:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[32]))), 0, 1))))
	if R == 47 {
		goto g
	}
	if R == 92 {
		goto g
	}
	w = -1
	T = h + w
	if T != w {
		h = T
		goto u
	}
	x = w
v:
	au = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, au, 64, y, y)
	a = m.M
	if z == y {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 35 - x
	*I(p.Add(a, u(z))) = x + 504397
w:
	av = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, av, 256, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 10
	*I(p.Add(a, u(C))) = 309883
x:
	Fn44897(m, b+4, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if ay < 0 {
		goto y
	}
	U = b + 4
z:
	*I(p.Add(a, u(b))) = U
	az = Fn9627(m, c, 10383, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto A
	}
	aI = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aI {
		goto B
	}
	aJ = *I(p.Add(a, v(u(b))+4))
	aK = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
B:
	aL = Fn9629(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = l
	goto d
r:
	P = 305676
	goto s
h:
	aF = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = Fn9629(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
g:
	x = h
	goto v
y:
	U = ax
	goto z
A:
	aB = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aC {
		goto C
	}
	aD = *I(p.Add(a, v(u(b))+4))
	aE = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto h
o:
	W = -1
	goto p
}
func Fn44968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, d, c, z, ak, g, al, A, C, n, o, am, t, an, D, q i
	var e, ao, E, ap, G, H, K, aq, ar, h, as, l, r, L, N, w i
	var at, O, s, P, au, x, av, aw, y, ax, ay, az i
	var aA, aB, aC, aD, aE, Q j
	var R, S f
	_ = aa
	T = m.G0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	Fn44866(m, l0+456, l1+6544, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l2 == 0 {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6544, 4)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6552, 8)))
	Fn43718(m, l0+168, W, aA)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6608, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, l1+6608, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, v(u(l1))+v(k[36]))))
	if ac != 1 {
		goto b
	}
	ad = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if ae&1 == ad {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711089, 1))))
	if af&1 != 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+v(k[37])))
	aB = *J(p.Add(a, v(u(l1))+v(k[38])))
	Fn43718(m, l0+72, ag, aB)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l1))+v(k[37])))
	aC = *J(p.Add(a, v(u(l1))+v(k[38])))
	Fn43718(m, l0+264, ai, aC)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	Fn23831(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l1))+1792))
	if ay != 1 {
		goto k
	}
	az = 0
	*B(p.Add(a, v(u(l1))+1816)) = b(az)
	*I(p.Add(a, v(u(l1))+1792)) = 3
k:
	return
a:
	return
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[37]))), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto l
	}
	q = 0
c:
	e = Fn9012(m, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 1
	*I(p.Add(a, v(u(e))+8)) = d
	*I(p.Add(a, v(u(e))+4)) = d
	E = 0
	*I(p.Add(a, u(e))) = E
	R = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ap = *I(p.Add(a, v(u(l0))+12))
	S = base.F32_convert_i32_u(ap + 1)
	if c == E {
		goto m
	}
	if base.F32_lt(base.F32_mul(R, base.F32_convert_i32_u(c)), S) == 0 {
		l = c
		r = q
		goto d
	}
m:
	G = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	H = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(S, R)))
	if u(H) < u(G) {
		goto n
	}
	K = H
o:
	Fn44971(m, l0, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto p
	}
	h = *I(p.Add(a, v(u(l0))+4))
	if h&(h+-1) != 0 {
		goto q
	}
	l = h
	r = (h + -1) & d
d:
	L = *I(p.Add(a, u(l0)))
	N = L + r<<2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if w != 0 {
		goto r
	}
	at = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, u(e))) = at
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, u(N))) = l0 + 8
	O = *I(p.Add(a, u(e)))
	if O == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = l + -1
	if l&P != 0 {
		goto s
	}
	x = s & P
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(L+x<<2)), 0, 4))) = e
e:
	aw = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = aw + 1
	y = e
t:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6552, 8)))
	if aE <= Q {
		goto b
	}
	*J(p.Add(a, v(u(y))+16)) = Q
	goto b
l:
	z = base.I32_popcnt(c)
	if 1 < u(z) {
		goto u
	}
	g = (c + -1) & d
g:
	al = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(al+g<<2)), 0, 4)))
	if A == 0 {
		q = g
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		q = g
		goto c
	}
	n = C
v:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == d {
		goto w
	}
	if 1 < u(z) {
		goto x
	}
	t = o & (c + -1)
h:
	if t == g {
		goto i
	}
	q = g
	goto c
u:
	if u(d) < u(c) {
		g = d
		goto g
	}
	ak = base.I32_rem_u_s(d, c)
	g = ak
	goto g
y:
	q = g
	goto c
i:
	D = *I(p.Add(a, u(n)))
	if D != 0 {
		n = D
		goto v
	}
	goto y
w:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if an == d {
		y = n
		goto t
	}
	goto i
x:
	if u(o) < u(c) {
		t = o
		goto h
	}
	am = base.I32_rem_u_s(o, c)
	t = am
	goto h
p:
	ar = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = T
	Fn9018(m, e, 24)
	a = m.M
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
n:
	K = G
	goto o
q:
	if !(u(h) <= u(d)) {
		l = h
		r = d
		goto d
	}
	as = base.I32_rem_u_s(d, h)
	l = h
	r = as
	goto d
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(e))) = av
	*I(p.Add(a, u(w))) = e
	goto e
s:
	if u(s) < u(l) {
		x = s
		goto f
	}
	au = base.I32_rem_u_s(s, l)
	x = au
	goto f
}
func Fn45624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ac, b, ad, n, H, ae, r, af, ag, K, s, ah, ai, L, t, N i
	var l, O, aj, ak, o, al, P, am, an, f, ao, Q, ap, aq, q, ar i
	var R, as, at, S, au, w, x, d, av, aw, g, ax, ay, az, c, aA i
	var aB, y, T, e, V, z, aC, aD, aE, W, h, aF, A, C, aG, aH i
	var D, X, aI, E, Y, Z, aJ, F, G, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aa, ab, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0 j
	_, _, _, _, _, _, _, _, _ = an, aq, at, ax, az, aS, aV, aX, aY
	ac = m.G0
	b = ac - 1088
	m.G0 = b
	ad = m.G1
	if l1 != 1 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if n == 0 {
		goto d
	}
	H = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6323, 1))))
	if ae != 0 {
		l = H
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	if l2 != 0 {
		goto l
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if af != 3 {
		l = H
		goto b
	}
l:
	if l2 != 0 {
		K = l2
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 600, 4)))
	K = ag
m:
	s = 1
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17708168, 4)))
	if ai == ah {
		goto n
	}
	if K&-9 == 1205 {
		l = s
		goto b
	}
n:
	L = r + 52
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if t != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		goto e
	}
	aj = *I(p.Add(a, v(u(n))+v(k[39])))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+36)), 0, 4)))
	if ak != 0 {
		goto e
	}
	o = l0 + 4
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if al&15 != 0 {
		goto r
	}
	P = 0
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if am == P {
		goto s
	}
r:
	an = Fn9547(m, o, 0)
	a = m.M
s:
	w = 2
	x = o
	d = b + 64
f:
	if l3 == 0 {
		g = d
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l3
	av = Fn9423(m, d, 1024, 1536641, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = d + av
t:
	ax = Fn9444(m, g, d-g+1024, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9550(m, x)
	a = m.M
	c = Fn9626(m, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = 0
	T = Fn64572(m, aB, 1, y, y)
	a = m.M
	if T == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 1
u:
	e = 37
v:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[40]))), 0, 1))))
	if V == 47 {
		goto g
	}
	if V == 92 {
		goto g
	}
	e = e + -1
	goto v
h:
	m.G0 = b + 1088
	return
w:
	aY = Fn9629(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto h
x:
	aX = Fn9550(m, f)
	a = m.M
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	Fn45625(m, l0+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = 1
	x = S
	d = l0 + 36
	goto f
e:
	q = l0 + 4
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ar&15 != 0 {
		goto y
	}
	R = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(R), base.Ui32(i(10))))
	if as == R {
		goto z
	}
y:
	at = Fn9547(m, q, 0)
	a = m.M
z:
	S = q
	goto i
d:
	f = l0 + 4
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ao&15 != 0 {
		goto A
	}
	Q = 0
	ap = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if ap == Q {
		goto B
	}
A:
	aq = Fn9547(m, f, 0)
	a = m.M
B:
	switch l1 + -1 {
	case 0:
		S = f
		goto i
	case 1, 2:
		w = l1
		x = f
		d = b + 64
		goto f
	default:
		goto x
	}
b:
	O = l
	goto q
C:
	l = s
	goto b
p:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 220, 4)))
	if N == 1297 {
		l = s
		goto b
	}
	if N != 1806 {
		L = t + 236
		goto o
	}
	goto C
a:
	return
g:
	z = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&35782656 == 0 {
		h = z
		goto c
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[41]))), 0, 1))))
	if aC != 112 {
		h = z
		goto c
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[42]))), 0, 1))))
	if aD != 108 {
		h = z
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[43]))), 0, 1))))
	if aE == 95 {
		goto D
	}
	W = 0
E:
	h = W
c:
	if h == 0 {
		goto j
	}
	aF = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aF, 512, A, A)
	a = m.M
	if C == A {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = h
	aG = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aG
j:
	aH = *I(p.Add(a, u(c)))
	D = 0
	X = Fn64572(m, aH, 65536, D, D)
	a = m.M
	if X == D {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = base.I64_extend_i32_u(w)
F:
	aI = *I(p.Add(a, u(c)))
	E = 0
	Y = Fn64572(m, aI, 2, E, E)
	a = m.M
	if Y == E {
		goto G
	}
	if l2 < 10000 {
		goto H
	}
	Z = l2
I:
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = base.I64_extend_i32_u(Z)
G:
	aJ = *I(p.Add(a, u(c)))
	F = 0
	G = Fn64572(m, aJ, 512, F, F)
	a = m.M
	if G == F {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 4
	*I(p.Add(a, u(G))) = 305676
J:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1136, 4)))
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto k
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aP != 0 {
		goto K
	}
	ab = 1409934
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = aN
	*I(p.Add(a, u(b))) = aK
	aS = Fn45122(m, c, 492933, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto k
	}
	goto w
D:
	W = 305676
	goto E
k:
	aU = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn9629(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
H:
	Z = 10584
	goto I
K:
	aQ = Fn9478(m, g)
	a = m.M
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+aQ+-1)), 0, 1))))
	if aR == 46 {
		goto M
	}
	aa = 1409934
N:
	ab = aa
	goto L
M:
	aa = 9359917
	goto N
}
func Fn45641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 float64) int32 {
	a := m.M
	var aG, c, aH, A, aI, h, aJ, aK, f, aL, N, aM, aN, C, aO, aP i
	var aQ, O, P, Q, R, aR, l, S, T, aS, V, W, q, X, aT, D i
	var E, aU, Y, Z, aV, aa, aW, aX, ab, F, aY, aZ, ac, a0, a1, r i
	var ad, ae, s, af, ag, n, ah, ai, t, aj, a2, ak, al, am, an, G i
	var g, H, o, ao, ap, aq, ar, w, x, as, at, a3, au, av, a4, a5 i
	var a6, aw, ax, ay, a7, e, a8, a9, ba, bb, bc, bd, be, az, y i
	var aA, K, bf, bg, bh, L, z, aB, bi, bj, aC, aD, bk, aE, aF, bl j
	_, _, _, _, _ = aJ, aK, aN, a6, a8
	aG = m.G0
	c = aG - 560
	m.G0 = c
	aA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = aA
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1496, 1))))
	if aH != 1 {
		y = -2
		goto e
	}
	A = c + 544
	K = base.I64_trunc_sat_f64_u(base.F64_mul(l4, d(1e+09)))
	aI = m.G0
	h = aI - 16
	m.G0 = h
	if K != -2 {
		goto h
	}
	aJ = 0
	bf = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = bf
	bg = *J(p.Add(a, k[44]))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = bg
i:
	m.G0 = h + 16
	f = l0 + 1140
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aL&15 != 0 {
		goto j
	}
	N = 0
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(N), base.Ui32(i(10))))
	if aM == N {
		goto k
	}
j:
	aN = Fn9547(m, f, 0)
	a = m.M
k:
	C = l0 + 1252
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	m.T0[aP].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, C, f, 14769284, c+528, 124221, 513104, 621)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6988), 4)))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = 511
	if u(P) < u(Q) {
		goto l
	}
	R = Q
m:
	aR = *I(p.Add(a, u(l2)))
	l = 0
n:
	S = c + 16 + l
	if R == l {
		goto o
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(T)
	if T != 0 {
		l = l + 1
		goto n
	}
p:
	V = c + 16
	W = Fn9486(m, V, 47)
	a = m.M
	if W != 0 {
		goto q
	}
	q = V
r:
	X = Fn9486(m, q, 46)
	a = m.M
	if X != 0 {
		D = X
		goto s
	}
	aT = Fn9478(m, q)
	a = m.M
	D = q + aT
s:
	E = -2
	if l3 < 0 {
		e = E
		goto a
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aU&255 == 0 {
		e = -2
		goto a
	}
	Y = D + 1
	Z = Fn9460(m, Y, c+12, 10)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+12))
	if aa == Y {
		e = -2
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aW != 0 {
		e = -2
		goto a
	}
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if aX != 0 {
		e = 0
		goto a
	}
	aE = 4
	if v(aE) < v(l3) {
		goto t
	}
	aF = aE
u:
	ab = l0 + 6368
	F = 0
v:
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6988), 4)))))
	if O != aY {
		goto b
	}
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1500), 4)))))
	if aZ == 0 {
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6368, 1))))
	if ac == 0 {
		goto d
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6937, 1))))
	if a0&1 != 0 {
		goto d
	}
	a1 = i(*B(p.Add(a, v(u(l0))+v(k[21]))))
	if a1&1 != 0 {
		goto d
	}
	r = l0 + 6369
	ad = ac
	ae = 0
w:
	if ad&255 == 47 {
		goto x
	}
	s = ae
y:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if af != 0 {
		r = r + 1
		ad = af
		ae = s
		goto w
	}
	if s != 0 {
		goto z
	}
	ag = 0
A:
	n = ab + ag
	ah = c + 16
	ai = Fn9486(m, n, 47)
	a = m.M
	if ai != 0 {
		goto B
	}
	t = n
C:
	aj = Fn9486(m, t, 46)
	a = m.M
	if aj != 0 {
		ak = aj
		goto D
	}
	a2 = Fn9478(m, t)
	a = m.M
	ak = t + a2
D:
	al = ak + 1
	am = al - n
	if am != 0 {
		goto E
	}
	au = 0
F:
	if au == 0 {
		goto G
	}
	e = -2
a:
	a8 = Fn9550(m, f)
	a = m.M
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4)))
	m.T0[ba].(func(*base.Module, i, i, i, i, i))(m, l1, c+528, 124221, 513104, 767)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bc != 0 {
		y = E
		goto e
	}
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6988), 4)))))
	if O != bd {
		y = E
		goto e
	}
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1500), 4)))))
	if be != 0 {
		goto H
	}
	az = -2
I:
	y = az
e:
	m.G0 = c + 560
	return y
h:
	aK = Fn9092(m, 0, h)
	a = m.M
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	L = 10000000
	z = 100
	aB = base.I64_div_u_s(K, z)
	bi = j(*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))))
	bj = base.I64_div_u_s(bi, z)
	aC = bh*L + aB + bj
	aD = base.I64_div_u_s(aC, L)
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = aD
	bk = (aC-aD*L)*z + (K - aB*z)
	*U(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = u(bk)
	goto i
c:
	return 0
l:
	R = P
	goto m
o:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(aS)
	goto p
q:
	q = W
	goto r
t:
	aF = l3
	goto u
J:
	e = ay
	goto a
d:
	if base.F64_gt(l4, d(0)) != 0 {
		goto K
	}
	a6 = Fn9520(m, C, f, 0)
	a = m.M
L:
	ay = F + 1
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if a7 == 0 {
		F = ay
		goto v
	}
	goto J
b:
	e = F
	goto a
x:
	s = r + -1
	goto y
z:
	ag = s - ab + 1
	goto A
G:
	av = Fn9460(m, al, c+8, 10)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if av != Z {
		goto M
	}
	bl = *J(p.Add(a, v(u(l0))+v(k[45])))
	if v(bl) < v(aF) {
		goto g
	}
	goto b
B:
	t = ai
	goto C
E:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if an != 0 {
		goto N
	}
	as = ah
	at = 0
O:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	au = at - a3
	goto F
N:
	G = n + 1
	g = ah
	H = am + -1
	o = an
P:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if o&255 != ao {
		w = g
		x = o
		goto f
	}
	if ao == 0 {
		w = g
		x = o
		goto f
	}
	if H == 0 {
		w = g
		x = o
		goto f
	}
	ap = 1
	aq = g + ap
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ar != 0 {
		G = G + ap
		g = aq
		H = H + -1
		o = ar
		goto P
	}
	w = aq
	x = 0
f:
	as = w
	at = x & 255
	goto O
g:
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if a5 == 0 {
		goto d
	}
	goto b
M:
	if u(Z) < u(av) {
		goto b
	}
	goto g
K:
	aw = -1
	ax = Fn9520(m, C, f, c+544)
	a = m.M
	if ax == 73 {
		e = aw
		goto a
	}
	if ax == 218 {
		e = aw
		goto a
	}
	goto L
H:
	az = e
	goto I
}
func Fn45831(m *base.Module) {
	var aP u
	a := m.M
	var aQ, aj, aR, aS, e, K, x, ak, y, L, aT, j, al, am, aU, aV i
	var z, an, N, aW, l, ao, ap, aX, O, aY, g, n, P, A, aq, ar i
	var o, as, aZ, C, f, Q, D, at, E, R, a0, q, au, av, a1, a2 i
	var F, aw, S, a3, r, ax, ay, a4, T, a5, h, s, V, G, az, W i
	var a6, t, aA, aB, a7, H, c, aC, a8, aD, a9, aE, ba, bb, bc, bd i
	var be, bf, bg, X, bh, bi, bj, bk, bl, bm, bn, bo, Y, aF, Z, aG i
	var aa, ab, bp, bq, aH, J, w, br, aI, ac, aJ, ad, bs, bt, d, aK i
	var bu, aL, bv, aM, bw, bx, by, bz, bA, bB, bC, ae, bD, bE, bF, bG i
	var bH, bI, bJ, bK, af, aN, ag, aO, ah, ai, bL i
	_, _, _, _, _, _, _, _, _ = aR, aT, aW, a0, a3, a6, a8, bt, bu
	aQ = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	aR = Fn9563(m, aj+4, aQ)
	a = m.M
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(aS)
	e = 0
	K = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if K == e {
		goto b
	}
	x = 18381848
	ak = x
	y = K
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	aT = base.B2i32(L < e)
	if L < e {
		goto l
	}
	j = y
m:
	if L < e {
		goto n
	}
	al = 0
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y+al)), 0, 4)))
	if am != 0 {
		ak = j
		y = am
		goto k
	}
	if j != x {
		goto p
	}
q:
	z = K
	an = x
r:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	aW = base.B2i32(N < e)
	if N < e {
		goto s
	}
	l = z
t:
	if N < e {
		goto u
	}
	ao = 0
v:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z+ao)), 0, 4)))
	if ap != 0 {
		z = ap
		an = l
		goto r
	}
	if l == x {
		goto b
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if e < aX {
		goto b
	}
	O = l + 24
f:
	aY = *I(p.Add(a, k[46]))
	g = O
	n = aY
g:
	P = 18382896
	if n == 0 {
		C = P
		goto c
	}
	A = n
	aq = 18381848
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if ar < 0 {
		goto x
	}
	o = A
y:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ar)>>29)&4)), 0, 4)))
	if as != 0 {
		A = as
		aq = o
		goto w
	}
	if o == 18381848 {
		C = P
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if 0 < aZ {
		C = P
		goto c
	}
	C = o + 24
c:
	if g != C {
		goto z
	}
	f = 1
	Q = *I(p.Add(a, k[46]))
	if Q == 0 {
		goto d
	}
	D = 18381848
	at = D
	E = Q
A:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	a0 = base.B2i32(R < f)
	if R < f {
		goto B
	}
	q = E
C:
	if R < f {
		goto D
	}
	au = 0
E:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E+au)), 0, 4)))
	if av != 0 {
		at = q
		E = av
		goto A
	}
	if q != D {
		goto F
	}
G:
	F = Q
	aw = D
H:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	a3 = base.B2i32(S < f)
	if S < f {
		goto I
	}
	r = F
J:
	if S < f {
		goto K
	}
	ax = 0
L:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F+ax)), 0, 4)))
	if ay != 0 {
		F = ay
		aw = r
		goto H
	}
	if r == D {
		goto d
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f < a4 {
		goto d
	}
	T = r + 24
h:
	a5 = *I(p.Add(a, k[46]))
	h = T
	s = a5
i:
	V = 18382896
	if s == 0 {
		H = V
		goto e
	}
	G = s
	az = 18381848
M:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	a6 = base.B2i32(W < 1)
	if W < 1 {
		goto N
	}
	t = G
O:
	if W < 1 {
		goto P
	}
	aA = 0
Q:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G+aA)), 0, 4)))
	if aB != 0 {
		G = aB
		az = t
		goto M
	}
	if t == 18381848 {
		H = V
		goto e
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if 1 < a7 {
		H = V
		goto e
	}
	H = t + 24
e:
	if h == H {
		goto R
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if c == 0 {
		Y = s
		goto S
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9708, 4)))
	a8 = Fn9563(m, aC+4, 0)
	a = m.M
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(aD)
	a9 = i(*B(p.Add(a, v(u(c))+1496)))
	if a9 != aD {
		goto T
	}
	aE = *I(p.Add(a, v(u(c))+1508))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 36, 4)))
	m.T0[bb].(func(*base.Module, i))(m, aE)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9716, 1))) = b(bd)
	be = 0
	*B(p.Add(a, v(u(c))+1496)) = b(be)
T:
	bf = *I(p.Add(a, v(u(c))+v(k[47])))
	Fn45656(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+v(k[47])))
	if X == 0 {
		goto U
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 4)))
	m.T0[bi].(func(*base.Module, i))(m, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
U:
	bk = *I(p.Add(a, u(c)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	m.T0[bl].(func(*base.Module, i))(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = 0
	*I(p.Add(a, v(u(h))+28)) = bn
	bo = *I(p.Add(a, k[46]))
	Y = bo
S:
	aF = *I(p.Add(a, v(u(h))+4))
	if aF == 0 {
		goto V
	}
	Z = aF
W:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aG != 0 {
		Z = aG
		goto W
	}
	h = Z
	s = Y
	goto i
b:
	O = 18382896
	goto f
l:
	j = ak
	goto m
n:
	al = 4
	goto o
p:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if e < aU {
		goto q
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	O = aV
	goto f
s:
	l = an
	goto t
u:
	ao = 4
	goto v
x:
	o = aq
	goto y
z:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if d == 0 {
		af = n
		goto X
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9708, 4)))
	bu = Fn9563(m, aK+4, 0)
	a = m.M
	aL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(aL)
	bv = i(*B(p.Add(a, v(u(d))+1496)))
	if bv != aL {
		goto Y
	}
	aM = *I(p.Add(a, v(u(d))+1508))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 36, 4)))
	m.T0[bx].(func(*base.Module, i))(m, aM)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9716, 1))) = b(bz)
	bA = 0
	*B(p.Add(a, v(u(d))+1496)) = b(bA)
Y:
	bB = *I(p.Add(a, v(u(d))+v(k[47])))
	Fn45656(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+v(k[47])))
	if ae == 0 {
		goto Z
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 16, 4)))
	m.T0[bE].(func(*base.Module, i))(m, ae)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
Z:
	bG = *I(p.Add(a, u(d)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 16, 4)))
	m.T0[bH].(func(*base.Module, i))(m, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 0
	*I(p.Add(a, v(u(g))+28)) = bJ
	bK = *I(p.Add(a, k[46]))
	af = bK
X:
	aN = *I(p.Add(a, v(u(g))+4))
	if aN == 0 {
		goto aa
	}
	ag = aN
ab:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if aO != 0 {
		ag = aO
		goto ab
	}
	g = ag
	n = af
	goto g
d:
	T = 18382896
	goto h
B:
	q = at
	goto C
D:
	au = 4
	goto E
F:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if f < a1 {
		goto G
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	T = a2
	goto h
I:
	r = aw
	goto J
K:
	ax = 4
	goto L
R:
	bq = 0
	aH = *I(p.Add(a, k[48]))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))) = b(bq)
	J = aH + 4
ac:
	aP++
	if aP&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	aI = 0
	ac = w & 2147483647
	if ac == 1 {
		goto ad
	}
	aJ = w + -1
ae:
	if ac == 2147483647 {
		goto af
	}
	ad = aJ
ag:
	bs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, J, i(0), 4))), base.Ui32(w), base.Ui32(ad)))
	if w != bs {
		goto ac
	}
	if ad != 0 {
		goto j
	}
	if br != 0 {
		goto ah
	}
	if -1 < w {
		goto j
	}
ah:
	bt = Fn9368(m, J, ac)
	a = m.M
j:
	return
N:
	t = az
	goto O
P:
	aA = 4
	goto Q
a:
	return
V:
	aa = h
ai:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if base.B2i32(aa == bp) == 0 {
		aa = ab
		goto ai
	}
	h = ab
	s = Y
	goto i
ad:
	aJ = aI
	goto ae
af:
	ad = aI
	goto ag
aa:
	ah = g
aj:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if base.B2i32(ah == bL) == 0 {
		ah = ai
		goto aj
	}
	g = ai
	n = af
	goto g
}
func Fn46688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, x, c, h, y, z, A, C, D, E, F, G, H, K, L, N i
	var O, P, Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, e, ak, l, al, am, g, n, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, o, aE, q i
	var aF, r, aG, aH, s, aI, t, aJ, w, aK, aL i
	var d, aM, aN j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = y, C, F, K, O, R, V, Y, ab, ae, ar, at, aB
	f = 0
	x = m.G0
	c = x - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = f
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(f)
	*I(p.Add(a, v(u(c))+116)) = l5
	*I(p.Add(a, v(u(c))+112)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = 1099511627776
	*J(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+16)) = d
	*B(p.Add(a, v(u(c))+44)) = b(f)
	*J(p.Add(a, v(u(c))+36)) = 1391569404160
	*I(p.Add(a, v(u(c))+12)) = c + 48
	h = c + 16
	y = Fn46689(m, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn46691(m, c+12, 455671, 17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46690(m, c+12, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46692(m, c+12, 80413)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn46691(m, c+12, 283417, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn46690(m, c+12, 6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn46693(m, c+12, 80300)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn46691(m, c+12, 283377, 11)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn46690(m, c+12, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn46692(m, c+12, 80019)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn46691(m, c+12, 389276, 14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn46691(m, c+12, l2, base.I64_extend_i32_u(l3))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn46691(m, c+12, 97900, 9)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 420, 4)))
	m.T0[ah].(func(*base.Module, i, i, i))(m, l4, c+72, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = aj + -8
	e = *I(p.Add(a, v(u(c))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	l = *I(p.Add(a, v(u(e))+12))
	if 0 < ak-l {
		g = l
		goto c
	}
	Fn17613(m, e, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(e))+12))
	g = am
c:
	n = 1
	*I(p.Add(a, v(u(e))+12)) = g + n
	an = 125
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(an)
	ao = i(*B(p.Add(a, v(u(c))+120)))
	if ao&n == 0 {
		goto d
	}
	ap = 0
	aq = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385555, 1))))
	if aq < ap {
		goto e
	}
	ar = 0
	as = *I(p.Add(a, k[49]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = as
	aM = *J(p.Add(a, k[50]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aM
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s == 0 {
		goto f
	}
	aI = Fn17647(m, s)
	a = m.M
	Fn9018(m, aI, 12)
	a = m.M
f:
	t = c + 48
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9058(m, aJ)
	a = m.M
	w = *I(p.Add(a, v(u(t))+4))
	if w == 0 {
		goto g
	}
	Fn9018(m, w, 1)
	a = m.M
g:
	aK = *I(p.Add(a, v(u(c))+76))
	if -1 < aK {
		goto h
	}
	aL = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, aL)
	a = m.M
h:
	m.G0 = c + 128
	return
a:
	aD = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if o == 0 {
		goto i
	}
	aE = Fn17647(m, o)
	a = m.M
	Fn9018(m, aE, 12)
	a = m.M
i:
	q = c + 48
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9058(m, aF)
	a = m.M
	r = *I(p.Add(a, v(u(q))+4))
	if r == 0 {
		goto j
	}
	Fn9018(m, r, 1)
	a = m.M
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if -1 < aG {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	Fn9058(m, aH)
	a = m.M
k:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	return
d:
	ax = Fn17594(m, c+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+60))
	aA = *I(p.Add(a, v(u(c))+56))
	aB = Fn18321(m, l0, ax, az-aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
e:
	at = 0
	au = *I(p.Add(a, k[50]))
	av = *I(p.Add(a, k[51]))
	Fn16351(m, l0, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn46694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, x, c, h, y, z, A, C, D, E, F, G, H, K, L, N i
	var O, P, Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, e, ak, l, al, am, g, n, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, o, aE, q i
	var aF, r, aG, aH, s, aI, t, aJ, w, aK, aL i
	var d, aM, aN j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = y, C, F, K, O, R, V, Y, ab, ae, ar, at, aB
	f = 0
	x = m.G0
	c = x - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = f
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(f)
	*I(p.Add(a, v(u(c))+116)) = l5
	*I(p.Add(a, v(u(c))+112)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = 1099511627776
	*J(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+16)) = d
	*B(p.Add(a, v(u(c))+44)) = b(f)
	*J(p.Add(a, v(u(c))+36)) = 1391569404160
	*I(p.Add(a, v(u(c))+12)) = c + 48
	h = c + 16
	y = Fn46689(m, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn46691(m, c+12, 455671, 17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46690(m, c+12, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46692(m, c+12, 80413)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn46691(m, c+12, 283417, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn46690(m, c+12, 6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn46693(m, c+12, 80300)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn46691(m, c+12, 283377, 11)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn46690(m, c+12, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn46692(m, c+12, 80019)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn46691(m, c+12, 389276, 14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn46691(m, c+12, l2, base.I64_extend_i32_u(l3))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn46690(m, c+12, 5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn46691(m, c+12, 97900, 9)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 120, 4)))
	m.T0[ah].(func(*base.Module, i, i, i))(m, l4, c+72, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = aj + -8
	e = *I(p.Add(a, v(u(c))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	l = *I(p.Add(a, v(u(e))+12))
	if 0 < ak-l {
		g = l
		goto c
	}
	Fn17613(m, e, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(e))+12))
	g = am
c:
	n = 1
	*I(p.Add(a, v(u(e))+12)) = g + n
	an = 125
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(an)
	ao = i(*B(p.Add(a, v(u(c))+120)))
	if ao&n == 0 {
		goto d
	}
	ap = 0
	aq = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385555, 1))))
	if aq < ap {
		goto e
	}
	ar = 0
	as = *I(p.Add(a, k[49]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = as
	aM = *J(p.Add(a, k[50]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aM
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s == 0 {
		goto f
	}
	aI = Fn17647(m, s)
	a = m.M
	Fn9018(m, aI, 12)
	a = m.M
f:
	t = c + 48
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9058(m, aJ)
	a = m.M
	w = *I(p.Add(a, v(u(t))+4))
	if w == 0 {
		goto g
	}
	Fn9018(m, w, 1)
	a = m.M
g:
	aK = *I(p.Add(a, v(u(c))+76))
	if -1 < aK {
		goto h
	}
	aL = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, aL)
	a = m.M
h:
	m.G0 = c + 128
	return
a:
	aD = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if o == 0 {
		goto i
	}
	aE = Fn17647(m, o)
	a = m.M
	Fn9018(m, aE, 12)
	a = m.M
i:
	q = c + 48
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9058(m, aF)
	a = m.M
	r = *I(p.Add(a, v(u(q))+4))
	if r == 0 {
		goto j
	}
	Fn9018(m, r, 1)
	a = m.M
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if -1 < aG {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	Fn9058(m, aH)
	a = m.M
k:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	return
d:
	ax = Fn17594(m, c+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+60))
	aA = *I(p.Add(a, v(u(c))+56))
	aB = Fn18321(m, l0, ax, az-aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
e:
	at = 0
	au = *I(p.Add(a, k[50]))
	av = *I(p.Add(a, k[51]))
	Fn16351(m, l0, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn48021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, g, b, K, L, h, N, o, O, t, P, Q, R, T, d, U i
	var V, w, x, y, W, X, Y, Z, c, aa, ab, ac, ad, ae, af, k i
	var ag, z, ah, A, ai, aj, C, q, D, r, s, ak, al, am, an, e i
	var ao, ap, f, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, l, aG, E, aH, F, aI, aJ, aK, aL, aM, aN, aO, aP i
	var n, aQ, G, aR, H, aS, aT, aU, aV, aW i
	var aX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, R, W, ab, ag, ai, al, ar, aw, ay, aB, aG, aI, aL, aQ, aS
	_ = aV
	J = m.G0
	g = J - 160
	m.G0 = g
	b = Fn23158(m, g+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 75, 1))))
	N = base.B2i32(h < 0)
	if h < 0 {
		goto e
	}
	o = h
f:
	if o == 0 {
		goto g
	}
	O = *I(p.Add(a, v(u(l1))+64))
	if h < 0 {
		goto h
	}
	t = l1 + 64
i:
	P = Fn9639(m, b+8, t, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9639(m, P, 1555617, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	d = b + 8
	U = Fn9639(m, d, 1529802, 7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 1))))
	if w != 0 {
		goto j
	}
	x = 9359890
k:
	if w != 0 {
		goto l
	}
	y = 1
m:
	W = Fn9639(m, U, x, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 77, 1))))
	if Y != 0 {
		goto n
	}
	Z = *I(p.Add(a, v(u(l1))+28))
	c = Z
c:
	if c == l1+32 {
		goto d
	}
	aa = *I(p.Add(a, v(u(l1))+28))
	if c == aa {
		goto o
	}
	ab = Fn9639(m, d, 9330612, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	ad = Fn9639(m, d, 1555544, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	ag = base.B2i32(k < 0)
	if k < 0 {
		goto p
	}
	z = c + 20
q:
	ah = *I(p.Add(a, v(u(c))+24))
	if k < 0 {
		goto r
	}
	A = k
s:
	ai = Fn9639(m, ad, z, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto t
	}
	q = C
u:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D != 0 {
		q = D
		goto u
	}
	c = q
	goto c
b:
	return
a:
	aU = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	aV = Fn23160(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto b
e:
	o = L
	goto f
h:
	t = O
	goto i
j:
	x = 9340619
	goto k
l:
	y = 10
	goto m
d:
	an = *I(p.Add(a, v(u(l1))+40))
	e = an
v:
	ao = *I(p.Add(a, v(u(l1))+44))
	if e != ao {
		goto w
	}
	ap = *I(p.Add(a, v(u(l1))+52))
	f = ap
x:
	aq = *I(p.Add(a, v(u(l1))+56))
	if f != aq {
		goto y
	}
	ar = Fn9639(m, d, 9359890, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, g+159)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	au = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < au {
		goto z
	}
	av = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, av)
	a = m.M
z:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	aw = Fn8423(m, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn8075(m, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = g + 160
	return
n:
	al = Fn9639(m, d, 1410103, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
p:
	z = af
	goto q
r:
	A = ah
	goto s
t:
	r = c
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if base.B2i32(r == ak) == 0 {
		r = s
		goto A
	}
	c = s
	goto c
w:
	aK = *I(p.Add(a, v(u(l1))+40))
	if e != aK {
		goto B
	}
	aL = Fn9639(m, d, 1532005, 6)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
B:
	aN = Fn9639(m, d, 1555543, 3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aQ = base.B2i32(n < 0)
	if n < 0 {
		goto C
	}
	G = e
D:
	aR = *I(p.Add(a, v(u(e))+4))
	if n < 0 {
		goto E
	}
	H = n
F:
	aS = Fn9639(m, aN, G, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = e + 12
	goto v
y:
	aA = *I(p.Add(a, v(u(l1))+52))
	if f != aA {
		goto G
	}
	aB = Fn9639(m, d, 1534415, 7)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
G:
	aD = Fn9639(m, d, 1555543, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aG = base.B2i32(l < 0)
	if l < 0 {
		goto H
	}
	E = f
I:
	aH = *I(p.Add(a, v(u(f))+4))
	if l < 0 {
		goto J
	}
	F = l
K:
	aI = Fn9639(m, aD, E, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = f + 12
	goto x
H:
	E = aF
	goto I
J:
	F = aH
	goto K
C:
	G = aP
	goto D
E:
	H = aR
	goto F
}
func Fn50502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, r, f, s, t, w, x, y, z, A, C, D, g, E i
	var F, G, H, K, h, L, N, O, P, Q, R, T, V, l, W, X i
	var Y, Z, aa, c, ab, ac, ad, ae, af, ag, ah, ai, n, d, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var e, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 j
	_, _, _ = ae, an, aF
	o = m.G0
	b = o - 32
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	aR = m.T0[t].(func(*base.Module, i) j)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = aR
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	m.T0[y].(func(*base.Module, i))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	aS = m.T0[F].(func(*base.Module, i) j)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = aS
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	aT = m.T0[N].(func(*base.Module, i) j)(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = aT
	aU = Fn47993(m, l1, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = aU
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if 80015 < u(R) {
		goto c
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
g:
	c = Fn11138(m, b+20, 9359917)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 132, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto h
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < az {
		goto b
	}
	aA = *I(p.Add(a, u(c)))
	Fn9058(m, aA)
	a = m.M
b:
	e = Fn11138(m, b+8, 9359917)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn48761(m, b+20, l1, 6, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 152, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l0, b+20)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto i
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < aN {
		goto j
	}
	aO = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, aO)
	a = m.M
j:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aP {
		goto k
	}
	aQ = *I(p.Add(a, u(e)))
	Fn9058(m, aQ)
	a = m.M
k:
	m.G0 = b + 32
	return 0
a:
	return 0
e:
	n = 8
	d = Fn11138(m, b+n, 9359917)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn48761(m, b+20, l1, n, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 132, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, l0, b+20)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto l
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < av {
		goto m
	}
	aw = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, aw)
	a = m.M
m:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ax {
		goto b
	}
	ay = *I(p.Add(a, u(d)))
	Fn9058(m, ay)
	a = m.M
	goto b
c:
	T = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	aV = m.T0[X].(func(*base.Module, i) j)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+56)) = u(aV)
	Z = i(*B(p.Add(a, k[52])))
	if Z != 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if 80016 < u(aa) {
		goto e
	}
	goto g
h:
	ag = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ah {
		goto n
	}
	ai = *I(p.Add(a, u(c)))
	Fn9058(m, ai)
	a = m.M
n:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
f:
	as = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, u(d)))
	Fn9058(m, au)
	a = m.M
o:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	ap = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < aq {
		goto p
	}
	ar = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, ar)
	a = m.M
p:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto f
d:
	aK = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aL {
		goto q
	}
	aM = *I(p.Add(a, u(e)))
	Fn9058(m, aM)
	a = m.M
q:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
i:
	aH = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < aI {
		goto r
	}
	aJ = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, aJ)
	a = m.M
r:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto d
}
func Fn52101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var x u
	a := m.M
	var aG, o, aH, aI, aJ, c, aK, Y, aL, aM, aN, Z, aO, y, aP, aQ i
	var aR, aS, aT, aU, h, z, A, C, g, D, k, E, aV, aW, F, e i
	var b, aX, aY, aZ, a0, a1, aa, a2, a3, q, ab, a4, a5, a6, a7, ac i
	var r, a8, a9, ba, ad, bb, bc, ae, bd, af, l, be, bf, bg, G, H i
	var bh, bi, bj, bk, ag, ah, bl, ai, aj, ak, al, am, an, bm, K, d i
	var L, s, bn, bo, N, bp, ao, bq, O, br, bs, bt, bu, ap, bv, bw i
	var aq, ar, bx, as, by, bz, bA, bB, bC, at, au, P, t, bD, bE, bF i
	var bG, av, aw, Q, bH, ax, bI, bJ, bK, R, bL, n, bM, bN, S, bO i
	var ay, T, bP, f, bQ, bR, bS, V, W, bT, bU, bV, bW, az, aA i
	var bX, aB, bY, bZ, b0, w, X, b1, aC, b2, b3, aD, aE, b4, b5, b6 j
	var aF, b7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aQ, aY, a3, a8, bc, bf, bi, br, bw, bz, bM, bR, bU, bW
	aG = m.G0
	o = aG - 16
	m.G0 = o
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aH != 0 {
		goto m
	}
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1240, 8)))
	aB = 1
	*J(p.Add(a, v(u(l0))+1240)) = bX + aB
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1248, 8)))
	*J(p.Add(a, v(u(l0))+1248)) = bY + aB
	aI = Fn52216(m, l2, l5, l6, l3, 4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	az = aI
n:
	m.G0 = o + 16
	if az != 0 {
		goto o
	}
	aA = l5
p:
	return aA
m:
	c = l0 + 112
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aK&15 != 0 {
		goto q
	}
	Y = 0
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if aL == Y {
		goto r
	}
q:
	aM = Fn9547(m, c, 0)
	a = m.M
r:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if aN != 1 {
		goto e
	}
	Z = l0 + 140
s:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if aO != 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if y != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
u:
	*I(p.Add(a, u(Z))) = l1
v:
	aQ = Fn9522(m, l1, c)
	a = m.M
	aR = *I(p.Add(a, v(u(l1))+52))
	if aR != 0 {
		goto v
	}
	aS = i(*B(p.Add(a, v(u(l0))+1)))
	if aS != 0 {
		goto s
	}
e:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = aT + 1
	aU = m.G1
	bZ = j(*U(p.Add(a, v(u(l0))+8)))
	b0 = base.I64_rem_u_s(l3, bZ)
	X = l3
	z = l6
	C = 0
	D = base.I32_wrap_i64(b0)
	E = l5
	w = X
	h = z
	A = C
	g = D
	k = E
w:
	aV = i(*B(p.Add(a, v(u(l0))+3)))
	if aV != 1 {
		goto x
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1240, 8)))
	*J(p.Add(a, v(u(l0))+1240)) = b1 + 1
	aW = *I(p.Add(a, v(u(l0))+8))
	F = aW - g
	if u(F) < u(h) {
		goto y
	}
	e = h
z:
	aC = w - base.I64_extend_i32_u(g)
	b = Fn52102(m, l0, l1, l2, aC, l4, 0, o+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if b != 0 {
		goto A
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1248, 8)))
	*J(p.Add(a, v(u(l0))+1248)) = b2 + 1
	aY = Fn9550(m, c)
	a = m.M
	aZ = Fn52216(m, l2, k, e, w, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, u(c))))
	if a1&15 != 0 {
		goto B
	}
	aa = 0
	a2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(aa), base.Ui32(i(10))))
	if a2 == aa {
		goto C
	}
B:
	a3 = Fn9547(m, c, 0)
	a = m.M
C:
	O = base.B2i32(aZ != 0)
D:
	if u(F) < u(h) {
		X = aC + base.I64_extend_i32_u(e+g)
		z = h - e
		C = O
		D = 0
		E = k + e
		w = X
		h = z
		A = C
		g = D
		k = E
		goto w
	}
	S = O
f:
	bO = *I(p.Add(a, v(u(l0))+72))
	ay = bO + -1
	*I(p.Add(a, v(u(l0))+72)) = ay
	if ay != 0 {
		goto g
	}
	T = *I(p.Add(a, v(u(l0))+144))
	if T == 0 {
		goto g
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	f = bP
E:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if bQ != 0 {
		goto F
	}
	bR = Fn9521(m, f, 1)
	a = m.M
G:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*I(p.Add(a, v(u(f))+52)) = 0
	if f != T {
		f = bV
		goto E
	}
	*I(p.Add(a, v(u(l0))+144)) = 0
g:
	bW = Fn9550(m, c)
	a = m.M
	az = S
	goto n
a:
	return 0
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = aP
	*I(p.Add(a, v(u(y))+52)) = l1
	goto u
H:
	ar = *I(p.Add(a, v(u(b))+16))
	if ar == 0 {
		goto I
	}
	bx = *I(p.Add(a, v(u(b))+44))
	as = bx | 8
	*I(p.Add(a, v(u(b))+44)) = as
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 4)))
	if by == 0 {
		at = as
		goto J
	}
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l1
	bz = Fn9522(m, l1, l0+112)
	a = m.M
	*I(p.Add(a, v(u(b))+64)) = 0
	bA = *I(p.Add(a, v(u(b))+16))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 24, 4)))
	if bB != 0 {
		goto K
	}
	bC = *I(p.Add(a, v(u(b))+44))
	at = bC
J:
	*I(p.Add(a, v(u(b))+44)) = at & -9
I:
	Fn52104(m, l0, b, 0)
	a = m.M
	au = *I(p.Add(a, v(u(b))+44))
	if au&128 != 0 {
		goto h
	}
	if au&1 != 0 {
		goto L
	}
	P = *I(p.Add(a, u(b)))
	if P != b {
		goto M
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
i:
	*I(p.Add(a, u(b))) = 0
L:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if bF != 1 {
		goto N
	}
	bG = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = bG + -1
N:
	av = 0
	*I(p.Add(a, v(u(b))+48)) = av
	aw = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, v(u(b))+8))
	if Q == av {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = aw
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = Q
	bH = *I(p.Add(a, v(u(b))+16))
	Fn52107(m, l0, bH)
	a = m.M
	ax = 0
	*I(p.Add(a, v(u(b))+16)) = ax
	*J(p.Add(a, v(u(b))+40)) = 0
	bI = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+36)) = bI
	bJ = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, u(b))) = bJ
	bK = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = bK + 1
	R = *I(p.Add(a, v(u(b))+24))
	if R == ax {
		goto h
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 52, 4)))
	n = bL
P:
	bM = Fn9517(m, n)
	a = m.M
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	*I(p.Add(a, v(u(n))+52)) = 0
	if n != R {
		n = bN
		goto P
	}
	*I(p.Add(a, v(u(b))+24)) = 0
h:
	S = 1
	goto f
x:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1240, 8)))
	aF = 1
	*J(p.Add(a, v(u(l0))+1240)) = b6 + aF
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1248, 8)))
	*J(p.Add(a, v(u(l0))+1248)) = b7 + aF
	br = Fn9550(m, c)
	a = m.M
	bs = Fn52216(m, l2, k, h, w, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = i(*B(p.Add(a, u(c))))
	if bu&15 != 0 {
		goto Q
	}
	ap = 0
	bv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(ap), base.Ui32(i(10))))
	if bv == ap {
		goto R
	}
Q:
	bw = Fn9547(m, c, 0)
	a = m.M
R:
	if bs != 0 {
		goto S
	}
	aq = A
T:
	S = aq
	goto f
y:
	e = F
	goto z
A:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if q&1 != 0 {
		r = q
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if ab == 0 {
		goto U
	}
	a4 = *I(p.Add(a, v(u(l0))+8))
	Fn52103(m, l0, l1, b, a4, e+g, base.B2i32(ab == 1))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(b))+44))
	r = a6
c:
	if r&1 != 0 {
		goto j
	}
	a8 = Fn9550(m, c)
	a = m.M
	if e == 0 {
		goto V
	}
	a9 = *I(p.Add(a, v(u(b))+32))
	base.MemoryCopy(m, k, a9+g, e)
V:
	ba = i(*B(p.Add(a, u(c))))
	if ba&15 != 0 {
		goto W
	}
	ad = 0
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(ad), base.Ui32(i(10))))
	if bb == ad {
		goto j
	}
W:
	bc = Fn9547(m, c, 0)
	a = m.M
j:
	ae = *I(p.Add(a, v(u(b))+16))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	af = bd + -1
	*I(p.Add(a, v(u(ae))+24)) = af
	if af != 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if l == 0 {
		goto d
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if be != 0 {
		goto X
	}
	bf = Fn9521(m, l, 1)
	a = m.M
d:
	bj = i(*B(p.Add(a, v(u(b))+44)))
	if bj&1 != 0 {
		goto H
	}
	bk = *I(p.Add(a, v(u(b))+28))
	ag = bk + -1
	*I(p.Add(a, v(u(b))+28)) = ag
	if ag != 0 {
		goto b
	}
	ah = 1
	bl = i(*B(p.Add(a, v(u(b))+44)))
	if bl&ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if ai == 0 {
		ak = ah
		goto Y
	}
	aj = ai + -1
	*I(p.Add(a, v(u(b))+52)) = aj
	ak = base.B2i32(aj == 0)
Y:
	al = 0
	if ak == al {
		K = al
		goto k
	}
	b3 = *J(p.Add(a, v(u(l0))+16))
	am = *I(p.Add(a, v(u(l0))+68))
	if v(base.I64_extend_i32_u(am)) <= v(b3) {
		K = 0
		goto k
	}
	an = 1
	bm = *I(p.Add(a, v(u(b))+48))
	if bm != an {
		goto Z
	}
	*I(p.Add(a, v(u(l0))+68)) = am + -1
Z:
	*I(p.Add(a, v(u(b))+48)) = 2
	K = an
k:
	Fn52110(m, l0, b, K, 1)
	a = m.M
	aD = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = aD
	aE = aD + 1
	*J(p.Add(a, v(u(l0))+32)) = aE
	d = *I(p.Add(a, v(u(l0))+108))
	if d == 0 {
		goto b
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	b5 = *J(p.Add(a, v(u(l0))+24))
	if v(aE-b4) <= v(b5) {
		goto b
	}
	L = *I(p.Add(a, u(d)))
	if L != d {
		goto aa
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
l:
	N = 0
	*I(p.Add(a, u(d))) = N
	Fn52110(m, l0, d, N, N)
	a = m.M
	bp = *I(p.Add(a, v(u(d))+48))
	if bp == 1 {
		goto b
	}
	ao = 1
	*I(p.Add(a, v(u(d))+48)) = ao
	bq = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = bq + ao
b:
	O = A
	goto D
U:
	a7 = *I(p.Add(a, v(u(b))+40))
	if u(e+g) <= u(a7) {
		r = q
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+496)), 0, 4))) = -1
	ac = q | 1
	*I(p.Add(a, v(u(b))+44)) = ac
	r = ac
	goto c
X:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if bg == 0 {
		goto ab
	}
	G = l + 8
ac:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bh = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(H), base.Ui32(H+1)))
	if H != bh {
		goto ac
	}
	bi = Fn9368(m, G, 1)
	a = m.M
ab:
	goto d
aa:
	s = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = s
	bn = *I(p.Add(a, v(u(l0))+104))
	if bn != d {
		goto ad
	}
	*I(p.Add(a, v(u(l0))+104)) = s
ad:
	bo = *I(p.Add(a, v(u(l0))+108))
	if bo != d {
		goto l
	}
	*I(p.Add(a, v(u(l0))+108)) = s
	goto l
S:
	aq = 1
	goto T
M:
	t = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = t
	bD = *I(p.Add(a, v(u(l0))+104))
	if bD != b {
		goto ae
	}
	*I(p.Add(a, v(u(l0))+104)) = t
ae:
	bE = *I(p.Add(a, v(u(l0))+108))
	if bE != b {
		goto i
	}
	*I(p.Add(a, v(u(l0))+108)) = t
	goto i
F:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bS == 0 {
		goto af
	}
	V = f + 8
ag:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(W), base.Ui32(W+1)))
	if W != bT {
		goto ag
	}
	bU = Fn9368(m, V, 1)
	a = m.M
af:
	goto G
o:
	aA = 0
	goto p
}
func Fn52184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, af, d, c, J, ag, K, ah, ai, f, s, L, k, e, N, t i
	var w, aj, O, P, Q, l, R, ak, al, x, am, T, an, ao, y, z i
	var g, n, V, h, o, ap, W, X, Y, aq, Z, aa, A, ar, ab, as i
	var C, D, ac, E, at, au, av, ad, ae, q, r, F, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, G, aF, aG i
	var aH j
	_, _, _ = ai, aC, aG
	H = l2
	af = m.G0
	d = af - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18399588, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 195
	*I(p.Add(a, v(u(d))+8)) = 514911
	*I(p.Add(a, v(u(d))+4)) = 18400816
	J = 18400816
	ag = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if ag&15 != 0 {
		goto f
	}
	K = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, J, i(4), 4))), base.Ui32(K), base.Ui32(i(10))))
	if ah == K {
		goto g
	}
f:
	ai = Fn9547(m, J, 0)
	a = m.M
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = *I(p.Add(a, u(c)))
	L = f - s
	k = L >> 3
	if u(l0) < u(k) {
		goto a
	}
	e = l0 + 1
	if u(e) <= u(k) {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = e - k
	if u((N-f)>>3) < u(t) {
		goto i
	}
	w = t << 3
	if w == 0 {
		goto j
	}
	base.MemoryFill(m, f, i(0), w)
j:
	*I(p.Add(a, v(u(c))+4)) = f + w
a:
	au = *I(p.Add(a, u(c)))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(au+l0<<3)), 4, 1))))
	ad = 18400684
	switch H {
	case 0:
		goto k
	default:
	case 3:
		q = ad
		r = 18400676
		F = 1
		goto e
	case 4:
		goto l
	}
	ae = 18400680
m:
	q = ad
	r = ae
	F = 1
e:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = aw + F
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = ax + 1
k:
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18399608, 4)))
	az = Fn52209(m, ay, l1, 1040)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aE = *I(p.Add(a, u(c)))
	G = aE + l0<<3
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 1))) = b(H)
	aF = *I(p.Add(a, u(G)))
	*I(p.Add(a, u(G))) = az
	Fn9058(m, aF)
	a = m.M
	aG = Fn9550(m, 18400816)
	a = m.M
	m.G0 = d + 16
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aC = Fn12971(m, d+4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
d:
	return
h:
	if u(k) <= u(e) {
		goto a
	}
	D = s + e<<3
	if D == f {
		goto n
	}
	ac = f
o:
	E = ac + -8
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, at)
	a = m.M
	if E != D {
		ac = E
		goto o
	}
n:
	*I(p.Add(a, v(u(c))+4)) = D
	goto a
i:
	if u(e) < 536870912 {
		goto p
	}
	Fn52185(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto c
p:
	O = N - s
	P = O >> 2
	if u(e) < u(P) {
		goto q
	}
	Q = e
r:
	if u(O) < 2147483640 {
		goto s
	}
	l = 536870911
t:
	if u(l) < 536870912 {
		goto u
	}
	R = Fn9036(m, 4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 9706628
	Fn9040(m, R, 9706744, 3542)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto c
u:
	x = Fn52206(m, l<<3, 1040)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if x != 0 {
		goto v
	}
	T = Fn9036(m, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9706628
	Fn9040(m, T, 9706744, 3542)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
q:
	Q = P
	goto r
s:
	l = Q
	goto t
v:
	y = x + L
	z = t << 3
	if z == 0 {
		goto w
	}
	base.MemoryFill(m, y, i(0), z)
w:
	g = *I(p.Add(a, u(c)))
	n = *I(p.Add(a, v(u(c))+4))
	V = y + (g - n)
	if g == n {
		C = g
		goto x
	}
	h = g
	o = V
y:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = 0
	*I(p.Add(a, u(h))) = W
	X = 4
	Y = h + X
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*B(p.Add(a, u(Y))) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = ap
	*B(p.Add(a, base.MemoryEA(m, v(u(o+X)), 0, 1))) = b(aq)
	Z = 8
	aa = h + Z
	if aa != n {
		h = aa
		o = o + Z
		goto y
	}
	A = g
z:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, ar)
	a = m.M
	ab = A + 8
	if ab != n {
		A = ab
		goto z
	}
	as = *I(p.Add(a, u(c)))
	C = as
x:
	*I(p.Add(a, v(u(c))+8)) = x + l<<3
	*I(p.Add(a, v(u(c))+4)) = y + z
	*I(p.Add(a, u(c))) = V
	if C == 0 {
		goto a
	}
	Fn9058(m, C)
	a = m.M
	goto a
A:
	ae = 18400676
	goto m
l:
	if av == 0 {
		goto A
	}
	q = 18400676
	r = 18400680
	F = -1
	goto e
}
func Fn53019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, Q, q, R, S, g, T, V, W, X, y, c, Y, z, Z, r i
	var aa, ab, h, e, ac, A, k, ad, d, ae, af, C, ag, s, D, ah i
	var ai, aj, ak, t, al, am, an, E, F, G, ao, ap, aq, ar, H, as i
	var at, J, au, w, K, av, f, aw, ax, L, N, ay, l, az, aA, aB i
	var aC, aD, x, aE, aF, O, aG, aH, aI, aJ, n, P, aK, aL i
	var aM j
	_ = aa
	o = m.G0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	Fn52817(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn52818(m, q, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+504))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 49, 1))))
	if V&128 == 0 {
		goto l
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if X == 3 {
		goto m
	}
	y = 0
n:
	P = y
o:
	Fn52819(m, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto p
	}
	return P
a:
	return 0
l:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))))
	if Y != 1 {
		h = g
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	if z == 0 {
		goto q
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 6321, 1))))
	if Z != 0 {
		h = g
		goto g
	}
q:
	r = 0
	*B(p.Add(a, v(u(c))+239)) = b(r)
	*I(p.Add(a, v(u(c))+240)) = r
	aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(18426988), 4))), base.Ui32(i(1))))
	ab = *I(p.Add(a, v(u(l0))+504))
	h = ab
g:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = e
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	A = 1
	*I(p.Add(a, v(u(h))+16)) = ac | A
	k = *I(p.Add(a, v(u(l0))+504))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = ad & -9
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 1))) = b(e)
	*I(p.Add(a, v(u(k))+48)) = e
	d = *I(p.Add(a, v(u(l0))+504))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 1))) = b(e)
	*B(p.Add(a, v(u(d))+197)) = b(e)
	ae = i(*B(p.Add(a, v(u(d))+228)))
	if ae != A {
		s = d
		goto r
	}
	af = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+16)) = af&-97 | 64
	C = 0
	*I(p.Add(a, v(u(d))+232)) = C
	*B(p.Add(a, v(u(d))+228)) = b(C)
	ag = *I(p.Add(a, v(u(l0))+504))
	s = ag
r:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 1))))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 49, 1))))
	if ai&1 == 0 {
		goto h
	}
	if D&1 == 0 {
		goto h
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	if aj != 5 {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if 7 < u(t) {
		goto i
	}
	if i(1)<<(uint(t)%32)&176 == 0 {
		goto i
	}
s:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 320, 4)))
	m.T0[am].(func(*base.Module, i))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	E = 3
	*I(p.Add(a, v(u(l0))+544)) = E
	F = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4))) = E
	G = Fn58093(m, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if G != 10 {
		goto t
	}
	ap = i(*B(p.Add(a, v(u(l0))+548)))
	if ap != 0 {
		goto c
	}
u:
	f = 3
d:
	aw = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 116, 4))) = f
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4)))
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(L)
	N = *I(p.Add(a, v(u(l0))+32))
	ay = m.G0
	l = ay - 16
	m.G0 = l
	Fn14679(m, l1, L, N, l+8)
	a = m.M
	az = i(*B(p.Add(a, v(u(c))+225)))
	if az != 0 {
		goto j
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if aA&24 == 0 {
		goto j
	}
	Fn14679(m, l1, 1, N, l+8)
	a = m.M
j:
	aB = 1
	*B(p.Add(a, v(u(c))+225)) = b(aB)
	m.G0 = l + 16
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if 1 < u(aC) {
		goto v
	}
	aD = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(c))+428)) = aD + 1
v:
	x = 0
	if l2 == x {
		n = x
		goto e
	}
	aE = i(*B(p.Add(a, v(u(c))+204)))
	if aE&1 != 0 {
		n = x
		goto e
	}
	aF = 1
	*B(p.Add(a, v(u(c))+204)) = b(aF)
	O = 0
	Fn52818(m, c, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	n = O
e:
	P = n
	goto o
m:
	y = 131
	goto n
b:
	aH = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn52819(m, q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto w
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
c:
	H = *I(p.Add(a, v(u(c))+220))
	if l2 != 2 {
		goto f
	}
	if H == 3 {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if at != 0 {
		goto f
	}
	f = 5
	goto d
t:
	aq = Fn52799(m, G, 0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	n = aq
	goto e
i:
	if t != 40 {
		goto c
	}
	goto s
h:
	if D&1 == 0 {
		goto u
	}
	goto c
f:
	if 1 < u(H) {
		goto k
	}
	switch l2 + -2 {
	case 0, 3:
		goto x
	default:
	}
k:
	K = *I(p.Add(a, v(u(l0))+544))
	if K != 255 {
		f = K
		goto d
	}
	Fn58989(m, 785003, 518332, 18842)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	J = 5
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if 6 < u(w) {
		goto y
	}
	if i(1)<<(uint(w)%32)&82 != 0 {
		f = J
		goto d
	}
y:
	if w == 41 {
		f = J
		goto d
	}
	goto k
w:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53025(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var r, z, A, Y, Z, C, aa, D, ab, l, E, n, ac, ad, ae, af i
	var ag, ah, ai, F, aj, G, e, ak, al, H, am, an, ao, ap, aq, ar i
	var f, s, as, at, t, K, au, w, av, aw, g, L, d, ax, o, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var c, h, N, aK, O, P, b, Q, R, x, aL, S, T, y, V, W j
	var X, q, aM, aN, aO j
	_, _ = ah, aG
	r = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if z == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	if A != 0 {
		C = A
		goto h
	}
g:
	Y = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	C = Z
h:
	Fn52817(m, l0, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Fn52895(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 224, 4))) = D
	if D != 10 {
		goto i
	}
	E = *I(p.Add(a, v(u(l))+4))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 288, 8)))
	if c != 0 {
		G = l
		goto e
	}
	*I(p.Add(a, v(u(l))+224)) = 48
	n = *I(p.Add(a, v(u(E))+284))
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ac))
	ad = base.AtomicLoad32_8u(m, n, i(28))
	if ad != 1 {
		goto j
	}
	ae = 0
	base.AtomicStore32_8(m, n, i(28), ae)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ai + 1
j:
	F = *I(p.Add(a, v(u(l0))+504))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 224, 4)))
	if aj == 10 {
		G = F
		goto e
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = -1
	return
a:
	return
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	Fn52818(m, e, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 168, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 364, 4)))
	h = m.T0[an].(func(*base.Module, i) j)(m, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if v(l2) < 2 {
		b = c
		goto c
	}
	ap = *I(p.Add(a, v(u(l0))+504))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 50, 1))))
	if ar&8 != 0 {
		b = c
		goto c
	}
	if v(c^-1) < v(l2) {
		b = c
		goto c
	}
	if v(h) <= v(c) {
		b = c
		goto c
	}
	N = l2 + (l1 ^ -1) + c
	aK = base.I64_rem_u_s(N, l2)
	O = N - aK + l1
	if v(O) < v(h) {
		goto k
	}
	P = c
l:
	b = P
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 420, 4)))
	if f != 0 {
		goto m
	}
	if l3 == 0 {
		goto n
	}
	s = base.I32_wrap_i64(l3)
o:
	*I(p.Add(a, v(u(e))+420)) = s
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if v(b) < v(Q) {
		goto p
	}
	R = b
q:
	y = R
	t = s
f:
	*J(p.Add(a, u(l4))) = y
	K = t
r:
	V = base.I64_extend_i32_u(K)
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = V
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18403164, 4)))
	if au != 0 {
		goto s
	}
	w = *I(p.Add(a, v(u(l0))+504))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 282, 1))))
	if av != 1 {
		goto t
	}
s:
	W = *J(p.Add(a, u(l4)))
	if v(h) < v(W) {
		goto u
	}
	X = W
v:
	q = Fn52810(m, X, V, l2, l1, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+504))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 200, 8))) = q
	aM = *J(p.Add(a, u(l4)))
	if v(aM) <= v(q) {
		goto w
	}
	*J(p.Add(a, u(l4))) = -1
	d = g
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 8))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 8))) = l1
	ax = *I(p.Add(a, v(u(d))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 284, 4)))
	ay = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(ay))
	az = base.AtomicLoad32_8u(m, o, i(28))
	if az != 1 {
		goto x
	}
	aA = 0
	base.AtomicStore32_8(m, o, i(28), aA)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aG = 0
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = aH + 1
x:
	Fn52819(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto y
	}
	return
b:
	aD = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	Fn52819(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto z
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
k:
	P = O
	goto l
m:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	as = *I(p.Add(a, v(u(l0))+504))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 200, 8)))
	if aL != 0 {
		goto A
	}
	if v(b) < v(x) {
		goto B
	}
	S = b
C:
	y = S
	t = f
	goto f
n:
	s = 1
	goto o
p:
	R = Q
	goto q
A:
	if v(x) <= v(h) {
		K = f
		goto r
	}
	T = base.I64_extend_i32_u(f)
	if v(T) < v(b) {
		goto D
	}
	Fn58989(m, 101859, 518332, 20030)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	S = x
	goto C
D:
	y = b + (T ^ -1)
	t = f
	goto f
t:
	*J(p.Add(a, v(u(w))+200)) = 0
	d = w
	goto d
u:
	X = b
	goto v
w:
	L = *I(p.Add(a, v(u(g))+4))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 288, 8)))
	if v(q) <= v(aN) {
		d = g
		goto d
	}
	*J(p.Add(a, v(u(L))+288)) = q
	d = g
	goto d
z:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, H, d, K, o, L, N, O, e, P, Q, R, S i
	var T, f, q, h, r, s, t, V, W, X, Y, g, w, l, x, Z i
	var aa, ab, ac, ad, ae, af, y, z, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, A, av, aw, ax, ay, C i
	var n, D, az, aA, aB j
	_, _, _, _, _ = V, ae, ag, ai, ak
	E = m.G0
	c = E - 160
	m.G0 = c
	F = Fn52798(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if d == 0 {
		goto c
	}
	Fn52818(m, d, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if o == 0 {
		goto d
	}
	if o == 1 {
		goto f
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))))
	if L&1 == 0 {
		goto d
	}
f:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if u(N) < 2 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = 20000
	O = m.G0
	e = O - 16
	m.G0 = e
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8)))
	if n < 1 {
		goto g
	}
	D = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = D
	az = D*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(az)
	P = m.G1
k:
	Q = Fn9094(m, e, e)
	a = m.M
	if Q != -1 {
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P+28)), 0, 4)))
	if R == 27 {
		goto k
	}
g:
	m.G0 = e + 16
	goto f
c:
	at = Fn52798(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if A == 0 {
		goto l
	}
	av = Fn53142(m, A)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn9058(m, av)
	a = m.M
l:
	ax = Fn52798(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		C = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = C
		m.G0 = c + 160
		return C
	}
a:
	return 0
e:
	Fn52819(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	Fn58885(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
n:
	ap = 0
	*B(p.Add(a, v(u(d))+225)) = b(ap)
	goto e
b:
	am = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto o
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
d:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 225, 1))))
	if S != 0 {
		goto h
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if u(T) < 2 {
		goto h
	}
	f = 50
p:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[54]))), 0, 1))))
	if q == 47 {
		goto i
	}
	if q == 92 {
		goto i
	}
	h = -1
	r = f + h
	if r != h {
		f = r
		goto p
	}
	s = h
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = 10876
	t = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 4))) = s + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = 6432
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 1
	*I(p.Add(a, v(u(c))+80)) = 65536
	V = Fn16056(m, 1, c+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
h:
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if u(X) < 2 {
		goto r
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if Y == 3 {
		goto s
	}
	g = 50
t:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[54]))), 0, 1))))
	if w == 47 {
		goto j
	}
	if w == 92 {
		goto j
	}
	l = -1
	x = g + l
	if x != l {
		g = x
		goto t
	}
	y = l
u:
	z = 64
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = 10877
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = y + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 6452
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 2
	*I(p.Add(a, u(c))) = 65536
	ag = Fn16056(m, 1, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn53141(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto e
i:
	s = f
	goto q
v:
	ak = Fn58780(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto n
j:
	y = g
	goto u
r:
	ae = Fn53141(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto e
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 388, 4)))
	if Z != 0 {
		goto w
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4)))
	if aa == 0 {
		goto v
	}
w:
	Fn58883(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	Fn52819(m, d)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, d, w, x, k, y, z, l, A, B, C, D, E, n, F, G i
	var o, H, J, K, L, N, q, O, P, b, Q, R, T, U, V, W i
	var r, e, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, c, au, av, aw, s, f, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, g, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, h, a0, a1 i
	var a2, a3, a4, a5, a6 i
	var a7, a8, a9 j
	t = m.G0
	d = t - 16
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-148)), 0, 4)))
	k = l0 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	l = m.T0[z].(func(*base.Module, i) i)(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, u(l)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-148)), 0, 4)))
	n = l1 + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	o = m.T0[G].(func(*base.Module, i) i)(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	K = *I(p.Add(a, u(o)))
	if B-C == J-K {
		goto c
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-148)), 0, 4)))
	q = l0 + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 104, 4)))
	b = m.T0[P].(func(*base.Module, i) i)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 260, 4)))
	m.T0[T].(func(*base.Module, i, i))(m, b, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(b)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+-48)), 0, 4)))
	r = b + W
	e = Fn11138(m, d+4, 967292)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	m.T0[Z].(func(*base.Module, i, i))(m, r, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto e
	}
	af = *I(p.Add(a, u(e)))
	Fn9058(m, af)
	a = m.M
e:
	ag = *I(p.Add(a, u(b)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 64, 4)))
	m.T0[ah].(func(*base.Module, i, i))(m, b, 9)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 72, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, b, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 88, 4)))
	m.T0[an].(func(*base.Module, i, i))(m, b, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	m.T0[aq].(func(*base.Module, i, j))(m, b, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 296, 4)))
	c = m.T0[at].(func(*base.Module, i) i)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+-48)), 0, 4)))
	s = c + aw
	f = Fn11138(m, d+4, 762230)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 24, 4)))
	m.T0[az].(func(*base.Module, i, i))(m, s, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto f
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aE {
		goto g
	}
	aF = *I(p.Add(a, u(f)))
	Fn9058(m, aF)
	a = m.M
g:
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 56, 4)))
	m.T0[aH].(func(*base.Module, i, i))(m, c, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 128, 4)))
	m.T0[aK].(func(*base.Module, i, i))(m, c, 2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, u(c)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 120, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, c, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = Fn11138(m, d+4, 11153792)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 112, 4)))
	m.T0[aR].(func(*base.Module, i, i))(m, c, g)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto h
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aW {
		goto i
	}
	aX = *I(p.Add(a, u(g)))
	Fn9058(m, aX)
	a = m.M
i:
	aY = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 164, 4)))
	h = m.T0[aZ].(func(*base.Module, i, i) i)(m, c, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 60, 4)))
	m.T0[a2].(func(*base.Module, i, i))(m, h, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, u(h)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 52, 4)))
	m.T0[a5].(func(*base.Module, i, i))(m, h, 2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
a:
	return
d:
	ab = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ac {
		goto j
	}
	ad = *I(p.Add(a, u(e)))
	Fn9058(m, ad)
	a = m.M
j:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
f:
	aB = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aC {
		goto k
	}
	aD = *I(p.Add(a, u(f)))
	Fn9058(m, aD)
	a = m.M
k:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
h:
	aT = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aU {
		goto l
	}
	aV = *I(p.Add(a, u(g)))
	Fn9058(m, aV)
	a = m.M
l:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, n, R, o, T, U, V, W, X, Y, Z, aa i
	var ab, ac, q, ad, d, r, s, t, ae, af, f, e, w, g, x, y i
	var z, ag, A, h, ah, C, D, ai, aj, l, E, ak, al, am, an, ao i
	var ap, aq, ar, as, at, c, F, G, au, H, K, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV i
	var L, aW, aX, aY, aZ j
	_, _, _, _, _ = al, au, av, aC, aO
	N = m.G0
	b = N - 8416
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	n = Fn53981(m, P, Q, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 4))) = o
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = o
	*J(p.Add(a, v(u(b))+176)) = L
	Fn53974(m, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn54231(m, V, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = 11200428
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, v(u(b))+176))
	aa = i(*S(p.Add(a, v(u(b))+187)))
	ab = *I(p.Add(a, v(u(b))+192))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 203, 1))))
	q = Fn15420(m, b+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+168)) = 4294981369
	d = 14073
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if s == r {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ae == 0 {
		goto d
	}
	af = Fn11504(m, t, d)
	a = m.M
	h = af
e:
	ah = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(b))+12)) = Y
	if aa < 0 {
		goto g
	}
	C = b + 176
h:
	*I(p.Add(a, v(u(b))+8)) = C
	if ac < 0 {
		goto i
	}
	D = b + 192
j:
	*I(p.Add(a, v(u(b))+4)) = D
	*I(p.Add(a, u(b))) = ah
	ai = Fn9423(m, b+224, 8192, h, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = 0
	if u(ai+-1) <= 8190 {
		goto k
	}
	l = 0
	c = l
	F = l
	G = l
l:
	au = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto m
	}
	H = b + 208
n:
	if base.I32_extend8_s(c) < 0 {
		goto o
	}
	K = c & 255
p:
	av = Fn9639(m, q, H, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto q
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 219, 1))))
	if -1 < aL {
		goto r
	}
	aM = *I(p.Add(a, v(u(b))+208))
	aN = *I(p.Add(a, v(u(b))+216))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
r:
	*I(p.Add(a, v(u(b))+24)) = 11150416
	aO = Fn59015(m, b+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = i(*S(p.Add(a, v(u(b))+187)))
	if -1 < aQ {
		goto s
	}
	aR = *I(p.Add(a, v(u(b))+176))
	aS = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
s:
	aT = i(*S(p.Add(a, v(u(b))+203)))
	if -1 < aT {
		goto c
	}
	aU = *I(p.Add(a, v(u(b))+192))
	aV = *I(p.Add(a, v(u(b))+200))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
c:
	m.G0 = b + 8416
	return
b:
	return
a:
	aE = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < aF {
		goto t
	}
	aG = *I(p.Add(a, v(u(b))+176))
	aH = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
t:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 203, 1))))
	if -1 < aI {
		goto u
	}
	aJ = *I(p.Add(a, v(u(b))+192))
	aK = *I(p.Add(a, v(u(b))+200))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto b
d:
	f = r
	e = -40
v:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 4)))
	if d < g {
		goto w
	}
	if d < w+g {
		goto x
	}
w:
	x = e + 4
	if x != 0 {
		f = w + f
		e = x
		goto v
	}
	h = 0
	goto e
x:
	y = 0
	z = f + d - g
	if z < y {
		A = y
		goto y
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z*24+i(k[55]))), 0, 4)))
	A = ag
y:
	h = A
	goto e
g:
	C = Z
	goto h
i:
	D = ab
	goto j
f:
	aB = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn15421(m, q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
k:
	E = b + 224
	ak = Fn9478(m, E)
	a = m.M
	al = Fn7953(m, b+208, E, ak)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		ar = *I(p.Add(a, v(u(b))+212))
		as = *I(p.Add(a, v(u(b))+208))
		at = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 219, 1))))
		c = at
		F = ar
		G = as
		goto l
	}
	an = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 219, 1))))
	if -1 < ao {
		goto z
	}
	ap = *I(p.Add(a, v(u(b))+208))
	aq = *I(p.Add(a, v(u(b))+216))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto f
q:
	ax = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 219, 1))))
	if -1 < ay {
		goto A
	}
	az = *I(p.Add(a, v(u(b))+208))
	aA = *I(p.Add(a, v(u(b))+216))
	Fn9018(m, az, aA&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto f
m:
	H = G
	goto n
o:
	K = F
	goto p
}
func Fn54543(m *base.Module, l0 int32, l1 int32) int32 {
	var ac u
	a := m.M
	var G, ad, e, ae, af, ag, K, ah, y, c, L, z, N, ai, A, q i
	var r, s, aj, t, ak, O, al, am, P, an, ao, Q, R, ap, aq, S i
	var w, ar, x, as, at, T, g, au, l, av, aw, C, n, D, V, ax i
	var ay, az, aA, W, aB, E, f, X, Y, o, aC, aD, Z, F, aE, aF i
	var aG, aa, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, ab, aS i
	var d, aT, aU, aV, aW, aX, aY, aZ, a0 j
	_ = aP
	G = l1
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = Fn54544(m, l0+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	Fn58989(m, 1464817, 507107, 1218)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	if G != 0 {
		goto g
	}
	T = 18407716
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
i:
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(204), 4)))))
	l = au
c:
	ac++
	if ac&8191 == 0 {
		base.SpinRelax()
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	C = av + aw&l<<3
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	D = l + 1
	if n != D {
		goto j
	}
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(204), 4))), base.Ui32(l), base.Ui32(n)))
	if V == l {
		goto k
	}
	l = V
	goto c
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	ah = *I(p.Add(a, v(u(l0))+76))
	if ah != 0 {
		goto l
	}
	S = K
	w = 0
m:
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	x = m.T0[ar].(func(*base.Module, i, i) i)(m, S+20, w&65535)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
l:
	y = 0
	c = K + 20
	L = y
	z = y
	N = y
n:
	ai = *I(p.Add(a, v(u(l0))+64))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ai+z)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+15)), 0, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))) = b(r)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(q)
	aT = j(v(d) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(aT)
	aU = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 1))) = b(aU)
	aV = j(v(d) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(aV)
	aW = j(v(d) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))) = b(aW)
	aX = j(v(d) >> 40)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+10)), 0, 1))) = b(aX)
	aY = j(v(d) >> 48)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+9)), 0, 1))) = b(aY)
	s = 8
	aZ = j(v(d) >> 56)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(aZ)
	aj = i(u(r) >> (uint(s) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))) = b(aj)
	t = 16
	ak = i(u(r) >> (uint(t) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))) = b(ak)
	O = 24
	al = i(u(r) >> (uint(O) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(al)
	am = i(u(q) >> (uint(s) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(am)
	P = 1
	an = i(u(q) >> (uint(t) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 1))) = b(an)
	ao = i(u(q) >> (uint(O) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ao)
	Q = L + t
	R = N + P
	ap = *I(p.Add(a, v(u(l0))+76))
	if u(R) < u(ap) {
		c = c + t
		L = Q
		z = z + s
		N = R
		goto n
	}
	aq = *I(p.Add(a, v(u(l0))+92))
	S = aq
	w = Q
	goto m
b:
	return 0
g:
	T = 18407720
	goto h
o:
	E = *I(p.Add(a, v(u(l0))+92))
	f = *I(p.Add(a, v(u(e))+12))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))) = b(X)
	Y = 0
	*H(p.Add(a, u(E))) = h(Y)
	o = 8
	aC = i(u(X) >> (uint(o) % 32))
	*B(p.Add(a, v(u(E))+2)) = b(aC)
	aD = *I(p.Add(a, v(u(l0))+92))
	Z = 24
	F = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = x<<(uint(Z)%32) | x&F<<(uint(o)%32) | (i(u(x)>>(uint(o)%32))&F | i(u(x)>>(uint(Z)%32)))
	aE = *I(p.Add(a, v(u(l0))+92))
	aF = w<<(uint(o)%32) | i(u(w&F)>>(uint(o)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 2))) = h(aF)
	aG = *I(p.Add(a, v(u(l0))+92))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 10, 1))) = b(G)
	aa = *I(p.Add(a, v(u(l0))+92))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+19)), 0, 1))) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))) = l0
	aH = 1
	base.AtomicStore32_8(m, l0, i(44), aH)
	aI = *I(p.Add(a, v(u(l0))+92))
	Fn54546(m, f, aI, 8192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+56)) = aK
	a0 = *J(p.Add(a, v(u(l0))+80))
	*J(p.Add(a, v(u(l0))+80)) = a0 + 8192
	aL = *I(p.Add(a, v(u(l0))+92))
	base.MemoryFill(m, aL, i(0), i(8192))
	aM = *I(p.Add(a, k[56]))
	if 4294967293 < u(aM+-6) {
		goto p
	}
	aN = *I(p.Add(a, v(u(f))+4))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	aP = Fn57595(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto q
	}
p:
	ab = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4))) = ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(172), 4))), u(ab))
	aS = i(*H(p.Add(a, v(u(f))+32)))
	m.G0 = e + 16
	return aS
r:
	if n == D {
		goto o
	}
	W = Fn9143(m)
	a = m.M
	if W != 0 {
		goto s
	}
t:
	goto i
d:
	goto r
k:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = ay
	az = *I(p.Add(a, v(u(g))+68))
	aA = az + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(aA))
	goto d
j:
	if n < D {
		goto d
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(204), 4)))))
	l = ax
	goto c
s:
	aB = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aB+28)), 0, 4))) = W
	goto t
q:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, o, T, U, q, V, W, A, C, X, r, Y, Z, s, f i
	var D, t, aa, E, d, ab, w, g, ac, F, ad, G, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, H, au, av, aw i
	var ax, J, h, ay, az, aA, aB, x, aC, K, aD, aE, aF, aG, L, l i
	var aH, aI, aJ, y, aK, c, aL, n, aM, N, aN, O, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var P, a5, e, a6, z, Q j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T, ac, ae, ag, ai, ak, am, ao, aq, az, aI, aM, aO, aQ, aS, aU
	_, _, _, _, _ = aW, aY, a0, a3, a6
	R = m.G0
	b = R - 480
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = 0
	a5 = Fn9101(m, o, P, 1)
	a = m.M
	e = Fn9101(m, o, P, 2)
	a = m.M
	a6 = Fn9101(m, o, a5, 0)
	a = m.M
	T = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	q = U & 131071
	V = *I(p.Add(a, k[57]))
	W = *I(p.Add(a, k[58]))
	A = V - W
	C = 20
	X = base.I32_div_s(A, C)
	r = *I(p.Add(a, k[59]))
	if A != C {
		goto f
	}
	s = r + 512
c:
	f = s * q
	z = base.I64_extend_i32_u(f)
	D = *I(p.Add(a, v(u(l0))+16))
	if l1 == 0 {
		goto d
	}
	if v(e) <= v(z) {
		goto d
	}
	t = Fn52838(m, b+328, 3, 13548)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150376
	E = 4
	d = t + E
	ab = *I(p.Add(a, v(u(l0))+4))
	w = l0 + E
	g = i(*S(p.Add(a, v(u(l0))+15)))
	ac = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	F = w
h:
	ad = *I(p.Add(a, v(u(l0))+8))
	if g < 0 {
		goto i
	}
	G = g
j:
	ae = Fn9639(m, d, F, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, d, 1516128, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn8123(m, d, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9639(m, d, 1518411, 12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn8127(m, d, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9639(m, d, 143606, 6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn59015(m, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+4))
	at = i(*S(p.Add(a, v(u(l0))+15)))
	if at < 0 {
		goto k
	}
	H = w
l:
	au = Fn57615(m, H, D, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(l0))+4))
	ax = i(*S(p.Add(a, v(u(l0))+15)))
	if ax < 0 {
		goto m
	}
	J = w
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 4))) = J
	h = Fn52841(m, b+168, 1, 13562, b+328)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4))) = 1728
	*I(p.Add(a, v(u(h))+152)) = 507107
	*I(p.Add(a, u(h))) = 11200404
	az = Fn59017(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 480
	return
o:
	a3 = Fn59015(m, y)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = i(*B(p.Add(a, u(l0))))
	if Y&1 == 0 {
		s = r
		goto c
	}
	Z = base.I32_div_u_s(i(512), i(u(X)>>1))
	s = Z + r
	goto c
d:
	if v(z) <= v(e) {
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	x = l0 + 4
	aC = i(*S(p.Add(a, v(u(l0))+15)))
	if aC < 0 {
		goto p
	}
	K = x
q:
	Q = e & (0 - base.I64_extend_i32_u(q))
	aD = Fn57623(m, D, K, q, Q, f-base.I32_wrap_i64(Q))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 10 {
		goto r
	}
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = i(*S(p.Add(a, v(u(l0))+15)))
	if aG < 0 {
		goto s
	}
	L = x
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 4))) = L
	l = Fn52841(m, b+8, 1, 13563, b+328)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4))) = 1739
	*I(p.Add(a, v(u(l))+152)) = 507107
	*I(p.Add(a, u(l))) = 11200404
	aI = Fn59017(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = ab
	goto h
i:
	G = ad
	goto j
k:
	H = as
	goto l
m:
	J = aw
	goto n
p:
	K = aB
	goto q
r:
	y = Fn52838(m, b+328, 3, 13549)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 11150376
	c = y + 4
	aL = *I(p.Add(a, v(u(l0))+4))
	n = i(*S(p.Add(a, v(u(l0))+15)))
	aM = base.B2i32(n < 0)
	if n < 0 {
		goto u
	}
	N = x
v:
	aN = *I(p.Add(a, v(u(l0))+8))
	if n < 0 {
		goto w
	}
	O = n
x:
	aO = Fn9639(m, c, N, O)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9639(m, c, 1516053, 19)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn8123(m, c, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9639(m, c, 1513715, 7)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9639(m, c, 1518619, 5)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn8127(m, c, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9639(m, c, 143606, 6)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto o
s:
	L = aF
	goto t
u:
	N = aL
	goto v
w:
	O = aN
	goto x
e:
	return
}
func Fn54938(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, t, c, L, l, N, O, n, w, b, f, P, o, Q, R, S i
	var x, T, y, W, X, z, Y, Z, aa, d, ab, ac, ad, A, ae, af i
	var ag, ah, C, ai, aj, ak, al, am, an, ao, ap, aq, D, E, q, F i
	var ar, G, as, at, au, av, e, g, aw, r, ax, ay, az, H, aA, aB i
	var aC, aD i
	var aE, aF, h, aG, aH, aI, aJ, s, aK j
	_, _, _, _ = ap, au, ax, aA
	K = m.G0
	t = 32
	c = K - t
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 2127
	*I(p.Add(a, v(u(c))+24)) = 504076
	aE = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aE
	Fn52839(m, l0+t, c+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9004, 4)))
	if l == 0 {
		goto i
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if N != 1 {
		w = l
		goto f
	}
i:
	O = *I(p.Add(a, v(u(l0))+v(k[60])))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 9012, 4)))
	*I(p.Add(a, v(u(l0))+v(k[61]))) = n
	if n != 0 {
		w = n
		goto f
	}
	q = 0
j:
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(F))
	ar = base.AtomicLoad32_8u(m, l0, i(60))
	if ar != 1 {
		e = q
		g = F
		goto b
	}
	G = 0
	base.AtomicStore32_8(m, l0, i(60), G)
	as = *I(p.Add(a, v(u(l0))+36))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = av + 1
	e = q
	g = G
b:
	if e == 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18427028, 4)))
	if -1 < aw {
		goto d
	}
	h = base.I64_extend_i32_u(e)
	r = 0
	ax = 18436312
	aG = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(18436312), 8)))))
	aH = aG + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, r, i(18436312), 8))), v(aH))
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427032, 1))))
	if ay&2 == r {
		goto g
	}
	az = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, az, i(18436408), 8))), v(h))
	aI = *J(p.Add(a, base.MemoryEA(m, 0, 18436416, 8)))
	if h <= aI {
		goto g
	}
	*J(p.Add(a, k[62])) = h
g:
	H = 0
	aA = 18436216
	aJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(18436216), 8)))))
	s = aJ + h
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, H, i(18436216), 8))), v(s))
	aK = *J(p.Add(a, base.MemoryEA(m, 0, 18436224, 8)))
	if s <= aK {
		goto d
	}
	*J(p.Add(a, k[63])) = s
d:
	m.G0 = c + 32
	return g
a:
	return 0
k:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = w
	f = 0
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(l0))+v(k[61]))) = P
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if o == 0 {
		goto m
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if Q != R {
		goto l
	}
	S = base.AtomicLoad32_8u(m, o, i(32))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	T = *I(p.Add(a, v(u(b))+80))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(24), 4)))))
	if x != y {
		goto o
	}
	if S != 0 {
		goto k
	}
o:
	if x == y {
		goto p
	}
	W = Fn53745(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	e = f
	g = 1
	goto b
q:
	q = D
	goto j
e:
	D = f + 1
	E = *I(p.Add(a, v(u(l0))+v(k[61])))
	if E != 0 {
		b = E
		f = D
		goto n
	}
	goto q
p:
	z = i(*B(p.Add(a, v(u(b))+21)))
	if u(z+-1) < 2 {
		goto r
	}
	if z != 0 {
		goto s
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, v(u(c))+20)) = 2145
	*I(p.Add(a, v(u(c))+16)) = 504076
	aF = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aF
	Fn53641(m, d, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn54924(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto t
	}
	A = 1
	ae = Fn53646(m, b, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
	e = f
	g = A
	goto b
s:
	d = b + 240
	goto h
r:
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	aa = i(*B(p.Add(a, v(u(b))+23)))
	d = Z + aa*9120 + 192
	goto h
c:
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, d, i(16))
	if al != 1 {
		goto e
	}
	am = 0
	base.AtomicStore32_8(m, d, i(16), am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = aq + 1
	goto e
t:
	ag = Fn54925(m, b, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	C = 1
	ai = Fn54933(m, l0, b, 2, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		e = f
		g = C
		goto b
	}
	goto c
	goto c
}
func Fn55813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, b, o, q, c, r, x, y, z, ac, A, ad, ae, h, s, af i
	var ag, ah, t, C, l, w, n, D, f, ai, aj, E, ak, al, am, an i
	var k, g, F, G, ao, ap, aq, ar i
	var as, at, au, av, aw, d, H, K, L, N, O, P, Q, R, e, S j
	var T, U, V, W, X, Y, Z, ax, aa j
	ab = m.G0
	b = ab - 400
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if 337 <= u(q) {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(x+-5) <= 4294967292 {
		goto g
	}
	y = *I(p.Add(a, v(u(o))+12))
	z = *I(p.Add(a, v(u(o))+8))
	base.MemoryFill(m, b+360, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4))) = b
	if x != 2 {
		h = q
		s = y
		goto d
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if ac != 1 {
		h = q
		s = y
		goto d
	}
	A = *I(p.Add(a, v(u(r))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	h = ae
	s = ad
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = h
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, b, s, h)
h:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	ag = Fn59005(m, af, b+352, b+340)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	if z == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 352, 4)))
	C = t + 16
	l = z
	w = 1
	n = 10
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if D == -1 {
		goto k
	}
	f = *I(p.Add(a, v(u(l))+12))
	switch w + -1 {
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
	Fn58989(m, 0, 513946, 3162)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 861813, 513946, 3193)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 769503, 513946, 3090)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1085011, 513946, 3111)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	Fn58989(m, 1050686, 513946, 3169)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if k|base.B2i32(F == 5) == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+196)) = g
	m.G0 = b + 400
	return base.B2i32(g == 10)
b:
	F = w + 1
	G = *I(p.Add(a, v(u(l))+8))
	if G == 0 {
		goto q
	}
	if k == 0 {
		l = G
		w = F
		n = g
		goto j
	}
q:
	goto p
c:
	k = 0
	g = n
	goto b
k:
	Fn58989(m, 869532, 513946, 3125)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aa = *J(p.Add(a, v(u(c))+160))
	k = base.B2i32(aa != 0) & base.B2i32(v(aa) < v(R))
	g = n
	goto b
o:
	E = 0
	ak = Fn55825(m, c, C, C, b+360, f, D, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = E
	g = ak
	goto b
n:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	S = 56
	T = 65280
	U = 40
	V = 16711680
	W = 24
	X = 4278190080
	Y = 8
	Z = e<<(uint(S)%64) | e&T<<(uint(U)%64) | (e&V<<(uint(W)%64) | e&X<<(uint(Y)%64)) | (j(v(e)>>(uint(Y)%64))&X | j(v(e)>>(uint(W)%64))&V | (j(v(e)>>(uint(U)%64))&T | j(v(e)>>(uint(S)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = Z
	aj = *I(p.Add(a, v(u(c))+132))
	if aj != 2 {
		goto c
	}
	ax = *J(p.Add(a, v(u(c))+152))
	k = base.B2i32(v(Z) < v(ax))
	g = n
	goto b
m:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	H = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	R = d<<(uint(H)%64) | d&K<<(uint(L)%64) | (d&N<<(uint(O)%64) | d&P<<(uint(Q)%64)) | (j(v(d)>>(uint(Q)%64))&P | j(v(d)>>(uint(O)%64))&N | (j(v(d)>>(uint(L)%64))&K | j(v(d)>>(uint(H)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 8))) = R
	ai = *I(p.Add(a, v(u(c))+132))
	if ai == 2 {
		goto r
	}
	goto c
l:
	as = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	at = j(*B(p.Add(a, u(f))))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 8)))
	*J(p.Add(a, v(u(t))+32)) = as<<16 | at<<24 | au<<8 | av + aw
	goto c
}
func Fn56192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var as, c, at, z, au, A, C, av, aw, D, ax, ay, az, E, aA, d i
	var F, G, aB, aC, f, aD, g, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, o, K, L, q, aS, aT, aU, e, aV, aW, aX i
	var N, aY, O, P, aZ, r, k, Q, a0, a1, a2, R, S, T, l, U i
	var V, W, s, X, Y, Z, t, w, x, aa, ab, ac, ad, ae, a3, af i
	var ag, ah, ai, a4, aj, y, ak, a5, al, a6, a7, a8, am, a9, ba, bb i
	var bc, an, bd, be, bf, bg, bh, ao, ap, bi, bj, aq, bk, bl, bm, bn i
	var bo, n i
	var ar, bp j
	_, _, _ = aI, aN, a0
	as = m.G0
	c = as - 64
	m.G0 = c
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 49, 1))))
	if au&32 == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+8))
	if A == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	if C != 0 {
		D = C
		goto f
	}
e:
	av = m.G1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+384)), 0, 4)))
	D = aw
f:
	ax = *I(p.Add(a, v(u(z))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ax
	Fn52877(m, D, 2, 1814, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 155
b:
	m.G0 = c + 64
	return n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	Fn52820(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+32))
	aA = *I(p.Add(a, v(u(l0))+504))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	F = *I(p.Add(a, v(u(l0))+8))
	if F == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	if G != 0 {
		f = G
		goto h
	}
g:
	aB = m.G1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+384)), 0, 4)))
	f = aC
h:
	aD = m.G0
	g = aD - 16
	m.G0 = g
	Fn14679(m, f, 0, E, g+8)
	a = m.M
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 225, 1))))
	if aE != 0 {
		goto c
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1442, 1))))
	if aF&24 == 0 {
		goto c
	}
	Fn14679(m, f, 1, E, g+8)
	a = m.M
c:
	aG = 1
	*B(p.Add(a, v(u(d))+225)) = b(aG)
	m.G0 = g + 16
	Fn58913(m, d, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn58901(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+504))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 264, 4)))
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18403132, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18403152, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, aM, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if u(l4) < u(o) {
		goto i
	}
	K = o
j:
	if l4 != 0 {
		goto k
	}
	L = o
l:
	q = Fn58187(m, L, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = q
	if q != 0 {
		goto m
	}
	n = 168
	goto b
a:
	return 0
i:
	K = l4
	goto j
k:
	L = K
	goto l
m:
	aT = *I(p.Add(a, v(u(l0))+504))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 132, 4)))
	*I(p.Add(a, v(u(c))+56)) = aU
	e = Fn56193(m, c+60, c+56)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(l0))+504))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	*J(p.Add(a, v(u(c))+24)) = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 100, 4)))
	*I(p.Add(a, v(u(c))+32)) = N
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 48, 4)))
	P = 1
	aZ = O & P
	*B(p.Add(a, v(u(c))+36)) = b(aZ)
	r = c + 40
	k = O & 255
	Q = i(u(k)>>(uint(P)%32)) & 15
	if Q != 0 {
		goto n
	}
	ar = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	T = base.I32_wrap_i64(ar) & 131071
	l = base.I32_wrap_i64(j(v(ar) >> 32))
o:
	U = k & 32
	if k&128 != 0 {
		goto p
	}
	V = i(u(U) >> 5)
q:
	W = l & 131071
	if W == 16384 {
		t = 0
		goto r
	}
	s = 10
	X = 0
s:
	Y = X + 64
	Z = 1
	if u(Z<<(uint(s)%32)) < u(W) {
		s = s + Z
		X = Y
		goto s
	}
	t = Y
r:
	if V != 0 {
		goto t
	}
	w = t
u:
	if l&131072 == 0 {
		ad = w
		goto v
	}
	x = 10
	aa = 0
w:
	ab = aa + 2
	ac = 1
	if u(ac<<(uint(x)%32)) < u(T) {
		x = x + ac
		aa = ab
		goto w
	}
	ad = ab | w
v:
	ae = ad | k<<4&3072
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 1))))
	af = i(u(ae)>>6) & 15
	if af != 0 {
		goto x
	}
	ag = 16384
y:
	ah = ag & 130560
	ai = a3<<16&-131072 | ah
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = i(u(ae)>>1) & 15
	if aj != 0 {
		goto z
	}
	y = ai & 16645632
	ak = ah
A:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(y)
	a5 = i(u(y) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 1))) = b(a5)
	*I(p.Add(a, u(r))) = ak | a4&-131072
	*J(p.Add(a, v(u(c))+48)) = -4294967296
	*I(p.Add(a, v(u(c))+20)) = 11171600
	*I(p.Add(a, v(u(c))+16)) = 23706
	*I(p.Add(a, v(u(c))+8)) = e
	al = Fn58223(m, e+112, d, c+24, c+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto B
	}
	bc = *I(p.Add(a, v(u(c))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	if an == 0 {
		goto C
	}
	bd = *I(p.Add(a, v(u(c))+8))
	m.T0[an].(func(*base.Module, i))(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto D
	}
C:
	if al == 10 {
		goto E
	}
	bg = Fn56195(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn9058(m, bg)
	a = m.M
	ao = *I(p.Add(a, v(u(l0))+8))
	if ao == 0 {
		goto F
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 44, 4)))
	if ap != 0 {
		aq = ap
		goto G
	}
F:
	bi = m.G1
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+384)), 0, 4)))
	aq = bj
G:
	bk = Fn52799(m, al, 0, aq)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	n = bk
	goto b
n:
	a0 = 0
	a1 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	R = (a1 | a2<<16) & 131071
	if R != 0 {
		goto H
	}
	S = 147456
I:
	T = i(512) << (uint(Q) % 32) & 130048
	l = S
	goto o
H:
	S = R | 131072
	goto I
p:
	V = base.B2i32(U != 0) & i(u(l&131072)>>17)
	goto q
t:
	w = t | 33
	goto u
x:
	ag = i(512) << (uint(af) % 32)
	goto y
z:
	y = ai | 131072
	ak = i(512) << (uint(aj) % 32) & 130048
	goto A
B:
	a7 = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if am == 0 {
		goto J
	}
	a9 = *I(p.Add(a, v(u(c))+8))
	m.T0[am].(func(*base.Module, i))(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto K
	}
J:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	*I(p.Add(a, u(l1))) = e
	Fn52891(m, l0, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(l0))+504))
	Fn58268(m, e, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = 0
	goto b
}
func Fn56608(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, b, W, X, Y, Z, s, aa, ab, ac, ad, ae, t, c, af, w i
	var f, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, x, aq, h, y i
	var ar, z, as, at, A, C, au, d, k, D, av, aw, E, F, l, G i
	var H, K, n, ax, ay, e, az, aA, L, aB, N, aC, aD, O, aE, P i
	var o, Q, R, q, r, aF, aG, aH i
	var T j
	_, _ = av, az
	V = m.G0
	b = V - 32
	m.G0 = b
	W = Fn57956(m, 0, l0, 1, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if Y != 1 {
		goto e
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 1))))
	if Z != 0 {
		goto f
	}
	s = 0
	aa = Fn57956(m, s, l0, 3, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn56601(m, l0, b+8, b+15, b+4, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(b))+8))
	if u(ad+-1) < 2 {
		r = s
		goto b
	}
	ae = i(*B(p.Add(a, v(u(b))+15)))
	if ae != 1 {
		goto g
	}
	t = 0
	c = Fn59055(m, t, 500, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	w = c + 16
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = T
	f = c + 24
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ag
	*I(p.Add(a, u(w))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	ai = ah + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(ai))
h:
	aj = Fn56624(m, l0, c, b+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	al = Fn56615(m, g, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn54284(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn59042(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	h = x
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, c, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto j
	}
i:
	r = al + 1
b:
	m.G0 = b + 32
	return r
a:
	return 0
c:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1086148, 513745, 1473)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1076434, 513745, 1472)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = -4
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	A = i(u(as<<8|at)>>1) & 1023
	C = A + z
	if C != 0 {
		goto k
	}
	q = 0
l:
	r = i(j(q)+j(C<<(uint(base.B2i32(127 < u(q)))%32))) + 7
	goto b
k:
	au = *I(p.Add(a, v(u(b))+4))
	d = l0 + aa + au
	k = 4
	D = 0
m:
	av = Fn57956(m, 0, l0, k, b+20)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if E != -1 {
		o = E
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if base.I32_extend8_s(l) < 0 {
		goto n
	}
	G = F
o:
	H = G | l&64<<8
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	if K < 0 {
		goto p
	}
	n = H
q:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	e = l & 63
	az = base.B2i32(u(e) < 6)
	if u(e) < 6 {
		goto r
	}
	if 1 < u(e+-12) {
		O = n
		goto s
	}
r:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))))
	L = K<<8&32512 | aA
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18407348, 4)))
	if L != 0 {
		goto t
	}
	N = aB
u:
	aC = Fn54297(m, n, N)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = aC
s:
	if u(e) < 6 {
		goto v
	}
	if 1 < u(e+-12) {
		goto w
	}
v:
	Fn52803(m, i(u(O)>>16), b+28, b+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
w:
	if 16 < u(e) {
		goto c
	}
	P = i(1) << (uint(e) % 32)
	if P&42828 == 0 {
		goto x
	}
	o = ax<<8 | ay
d:
	Q = o + D
	R = k + 1
	if A != R {
		d = d + 6
		k = R
		D = Q
		goto m
	}
	q = Q
	goto l
n:
	G = F | 1024
	goto o
p:
	n = H | 256
	goto q
t:
	N = L
	goto u
x:
	if P&88114 == 0 {
		goto c
	}
	o = 0
	goto d
}
func Fn56624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, c, aa, ab, ac, ad, D, o, f, E, q, r, F, G, s, ae i
	var af, t, w, d, n, ag, ah, J, ai, g, aj, ak, al, K, L, e i
	var am, an, ao, N, O, x, y, z, ap, aq, ar, k, as, at, P, au i
	var av, Q, l, A, R, S, T, aw, ax, V, W, C, ay, X, az, aA i
	var Y, aB, aC, aD, aE i
	var aF j
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = Fn57956(m, 0, l0, 1, c+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ac != 1 {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 1))))
	if ad != 0 {
		goto d
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 2))))
	o = (i(u(D)>>9) | D<<7) & 1023
	if u(o) <= 4 {
		goto e
	}
	f = o + -4
	E = f * 20
	q = E + 28
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	G = (E + 35) & 2147483640
	aF = j(*U(p.Add(a, v(u(r))+28)))
	if v(base.I64_extend_i32_u(F)+base.I64_extend_i32_u(G)) <= v(aF) {
		t = r
		w = F
		goto b
	}
	s = Fn59052(m, l1, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	d = 0
g:
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), q)
h:
	n = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(n)
	*H(p.Add(a, v(u(d))+2)) = h(f)
	*H(p.Add(a, u(d))) = h(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = n
	*I(p.Add(a, v(u(d))+8)) = d + 28
	*H(p.Add(a, v(u(d))+4)) = h(f)
	ag = Fn57956(m, n, l0, 3, c+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	J = 0
	Fn56601(m, l0, J, c+7, c+8, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = 0
	aj = i(*B(p.Add(a, v(u(c))+7)))
	ak = Fn59044(m, 752869, g, f, g, g, aj, g, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 752869
	L = 0
	e = Fn59045(m, K, K, L, L, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = ak
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	*I(p.Add(a, v(u(e))+44)) = an | 1048576
	ao = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+8))
	O = ao - N
	*I(p.Add(a, v(u(c))+12)) = O
	if O != f*6 {
		goto i
	}
	x = 16
	y = l0 + ag + N
	z = 4
j:
	ap = *I(p.Add(a, v(u(d))+8))
	aq = Fn57956(m, 0, l0, z, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = ap + x
	as = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 4))) = as
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 1))) = b(at)
	*I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4))) = l0 + aq
	P = k + -4
	Fn56602(m, P, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, v(u(e))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	R = 1
	S = 1023
	*I(p.Add(a, v(u(l))+52)) = (A+R)&S | A&-1024
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	*I(p.Add(a, v(u(l))+56)) = (T+1024)&1047552 | T&-1047553
	aw = *I(p.Add(a, v(u(c))+12))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	V = A & S
	W = V * 24
	C = 255
	Fn59047(m, ax+W, V, Q&C, av, i(u(Q)>>8)&65535, R, -1, C, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(e))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 64, 4)))
	Fn59038(m, e, X, az+W, aw, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Y = z + 1
	if o != Y {
		x = x + 20
		y = y + 6
		z = Y
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	m.G0 = c + 16
	return d
a:
	return 0
i:
	Fn58989(m, 908909, 513745, 1376)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 827862, 513745, 1359)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1086148, 513745, 1358)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1076434, 513745, 1357)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = w + G
	d = t + w
	goto g
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = s
	w = af
	goto b
}
func Fn56626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var O, b, q, P, Q, R, T, U, r, V, c, d, W, e, X, Y i
	var s, t, Z, aa, w, ab, ac, ad, x, y, z, A, C, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, l, ar, as, at, au, av i
	var aw, ax, ay, f, D, E, az, aA, aB, aC, aD, F, G, aE, g, aF i
	var H, aG, aH, h, aI, aJ, aK, aL, aM, aN, aO, aP, n, K, L, aQ i
	var aR, aS, aT, aU, aV, aW, N, aX, aY, aZ, o i
	var a0, a1, a2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T, X, ae, ag, ak, an, ap, ar, au, aG, aJ, aM, aO, aQ, aT, aV
	_ = aY
	O = m.G0
	b = O - 336
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 324, 4))) = l4
	q = Fn56639(m, l6, l0, l2, l3, b+324, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q != 0 {
		o = q
		goto d
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 14862284, 4)))
	T = Fn54463(m, Q, R, l6, l2, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = Fn56639(m, l6, l0, l2, l3, b+324, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r != 0 {
		o = r
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	d = Fn52838(m, b+172, 1, 12433)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	e = d + 4
	X = Fn9639(m, e, 1526021, 38)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	t = s & 255
	Z = i(*B(p.Add(a, v(u(c))+40)))
	aa = i(*B(p.Add(a, v(u(c))+41)))
	w = Z<<8 | aa
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if -1 < s {
		goto e
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	x = w + i(u(t<<8&32512|ac)>>1) + -120
	y = -132
f:
	z = y + ab
	A = z - x
	if u(z) < u(A) {
		goto g
	}
	C = A
h:
	ae = Fn8123(m, e, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn9639(m, e, 1520717, 14)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = Fn56615(m, l2, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = Fn8123(m, e, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	ap = Fn59015(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = *I(p.Add(a, k[64]))
	ar = Fn9391(m, 1527028, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn54513(m, l, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9391(m, 9329718, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 332, 4))) = 3470
	*I(p.Add(a, v(u(b))+328)) = 513745
	aw = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+172)) = aw
	ax = *I(p.Add(a, v(u(l1))+4))
	ay = *I(p.Add(a, v(u(l1))+8))
	a1 = *J(p.Add(a, v(u(b))+328))
	*J(p.Add(a, v(u(b))+8)) = a1
	f = 0
	*I(p.Add(a, v(u(b))+176)) = ax&(f-ay&131071) + 1
	D = 8
	E = l1 + D
	az = Fn53750(m, b+172, E, 2, f, f, b+D, l5, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 184, 4)))
	aC = *I(p.Add(a, v(u(l1))+4))
	aD = *I(p.Add(a, v(u(l1))+8))
	F = base.I32_rem_u_s(aC, aD&131071)
	G = 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB+i(u(F)>>(uint(G)%32)))), 94, 1))))
	g = Fn52838(m, b+172, G, 12434)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	H = g + 4
	aG = Fn9639(m, H, 1526008, 5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	h = Fn59032(m, H, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = Fn9639(m, h, 1520977, 7)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aM = Fn8123(m, h, aL&131071)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn9639(m, h, 1512539, 14)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	n = 2
	K = i(u(aE) >> (uint(F<<(uint(n)%32)&4) % 32))
	L = 1
	aQ = Fn8123(m, h, (0-K&L)&n|i(u(K&n)>>(uint(L)%32)))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aV = Fn59015(m, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = Fn52838(m, b+20, 1, 15117)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 11150416
	aY = Fn59015(m, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	o = 0
d:
	m.G0 = b + 336
	return o
a:
	return 0
c:
	am = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn59015(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
e:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	x = w + i(u(ad<<1|t<<9)>>2) + -125
	y = -137
	goto f
g:
	C = 0
	goto h
b:
	aS = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = Fn59015(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
}
func Fn57674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, c, q, A, C, g, Y, D, Z, aa, r, ab, E, F, G, f i
	var ac, ad, K, ae, af, ag, ah, k, L, d, l, s, n, N, ai, aj i
	var ak, O, al, am, t, w, x, an, ao, ap, P, aq, ar, as, y, at i
	var Q, au, av, R, S, z, aw, ax, ay, az, aA, aB, aC, T, aD, aE i
	var U, V, o, aF, W, aG, aH, e i
	var aI, aJ, aK, aL j
	_, _, _, _ = Y, au, ax, aD
	X = m.G0
	c = X - 160
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 2))))
	C = 8
	g = A<<(uint(C)%32) | i(u(A)>>(uint(C)%32))
	Y = base.B2i32(2 < u((g+-15)&65535))
	if 2 < u((g+-15)&65535) {
		goto i
	}
	if q == 0 {
		e = 105
		goto a
	}
i:
	D = 10
	if 2 < u((g+-15)&65535) {
		e = D
		goto a
	}
	if q == 0 {
		e = D
		goto a
	}
	if g&65535 != 16 {
		f = l3
		goto c
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 33, 1))))
	r = Z<<8 | aa
	ab = i(*B(p.Add(a, v(u(l2))+26)))
	if ab != 1 {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = (r + E + 37) & (0 - E)
c:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 29, 1))))
	ad = i(*B(p.Add(a, v(u(l2))+28)))
	if l4 != 0 {
		goto k
	}
	K = Fn57580(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	k = ag
	L = af
	d = K
l:
	if L != 1 {
		goto m
	}
	l = f + -38
	s = l & 15
	if s == 0 {
		t = l
		goto n
	}
	n = l2 + f
	N = -32
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(n+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aL
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	al = Fn52392(m, c, 32, k+l+N, ai, aj, 5, ak, O, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == -1 {
		goto d
	}
	t = f + -70
n:
	w = l2 + 38
	x = l & -16
	if t == 0 {
		goto o
	}
	base.MemoryCopy(m, k, w, t)
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	P = 0
	aq = Fn52392(m, k, x, w, an, ao, 5, ap, P, P)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == -1 {
		goto d
	}
	if s == 0 {
		goto p
	}
	base.MemoryCopy(m, w+x, k+x, s)
p:
	switch g&65535 + -15 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	aA = 3584
	*H(p.Add(a, v(u(l2))+24)) = h(aA)
e:
	T = 10
	if d == 0 {
		e = T
		goto a
	}
	o = T
f:
	aF = 0
	base.AtomicStore32_8(m, d, i(72), aF)
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if u(d) < u(aG) {
		goto s
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if u(d) <= u(aH+-76) {
		e = o
		goto a
	}
s:
	Fn9058(m, d)
	a = m.M
	e = o
a:
	m.G0 = c + 160
	return e
j:
	F = 32
	if u(F) < u(r) {
		goto t
	}
	G = F
u:
	f = G + 38
	goto c
t:
	G = r
	goto u
d:
	V = 105
	if d == 0 {
		e = V
		goto a
	}
	o = V
	goto f
g:
	U = 48
	if d != 0 {
		o = U
		goto f
	}
	e = U
	goto a
v:
	aD = Fn59015(m, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto h
	}
	goto g
q:
	aC = 0
	*H(p.Add(a, v(u(l2))+28)) = h(aC)
	*B(p.Add(a, v(u(l2))+25)) = b(ac)
	*B(p.Add(a, v(u(l2))+24)) = b(ad)
	goto e
r:
	aB = 48709
	*H(p.Add(a, v(u(l2))+24)) = h(aB)
	goto e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u(f) <= u(l5) {
		k = l4
		L = q
		d = 0
		goto l
	}
	Fn58989(m, 294614, 517944, 1319)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if as&4 != 0 {
		goto g
	}
	y = Fn52838(m, c, 1, 12674)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 11150416
	Q = y + 4
	au = Fn9639(m, Q, 1542827, 38)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	R = *I(p.Add(a, u(l0)))
	if R == 1 {
		goto w
	}
	S = 1017866
x:
	if R != 0 {
		goto y
	}
	z = 862720
z:
	aw = Fn9478(m, z)
	a = m.M
	ax = Fn9639(m, Q, z, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto v
w:
	S = 758812
	goto x
y:
	z = S
	goto z
h:
	return 0
}
func Fn57737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, at, c, d, F, G, r, s, J, au, av, aw, K, ax, t, g i
	var w, ay, az, L, N, e, O, P, Q, R, T, j, aA, f, x, U i
	var V, aB, y, aC, z, W, aD, aE, X, aF, aG, Y, Z, aa, aH, ab i
	var A, ac, ad, C, ae, af, aI, aJ, ag, l, ah, aK, ai, aL, aM, aN i
	var aO, aj, aP, aQ, aR, aS, ak, aT, aU, n, D, aV, al, aW, aX, aY i
	var aZ, am, a0, a1, o, an, ao, ap, q, aq, ar, as, a2, a3, a4, a5 i
	_ = a3
	E = 0
	at = m.G0
	c = at - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	F = l2 << 1
	G = d - F + l0
	r = G + -10
	s = E - d
	J = r & s
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 42, 1))))
	if aw < E {
		goto e
	}
	K = -6
f:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+au<<8+av+K)), 0, 1))))
	t = ax & 15
	g = i(u(t) >> 1)
	w = G + -8
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	L = w&s + ay<<8 + az
	if u(t) < 2 {
		V = L
		goto g
	}
	N = d + -1
	e = L
	O = g
h:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	Q = 8
	R = P<<(uint(Q)%32) | i(u(P)>>(uint(Q)%32))
	T = R & 65535
	j = e & s
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 42, 1))))
	if -1 < aA {
		f = T
		goto d
	}
	if R&65535 != 0 {
		goto i
	}
	f = 0
d:
	if u(d) <= u(f) {
		goto j
	}
	if f != 0 {
		goto k
	}
	x = 0
l:
	U = O + -1
	if U != 0 {
		e = x
		O = U
		goto h
	}
	V = x
g:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))))
	y = 8
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	z = aB<<(uint(y)%32) | aC
	W = z + 1
	aD = W<<(uint(y)%32) | i(u(W&65280)>>(uint(y)%32))
	*H(p.Add(a, v(u(l0))+38)) = h(aD)
	if l1 == 0 {
		Y = d
		goto m
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = l0 + 38
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aE+(d+-1)&X)), 0, 2))) = h(aF)
	aG = *I(p.Add(a, k[65]))
	Y = aG
m:
	Z = (z - l2) << 1
	if Z == 0 {
		goto n
	}
	aa = l0 + (z^-1)<<1 + Y
	base.MemoryCopy(m, aa+-8, aa+-6, Z)
n:
	aH = 0
	ab = *I(p.Add(a, k[65]))
	A = l0 + (ab - F)
	ac = A + -10
	ad = -1
	C = (ab + ad) & V
	ae = 8
	af = C & 65280
	aI = C<<(uint(ae)%32) | i(u(af)>>(uint(ae)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))) = h(aI)
	aJ = *I(p.Add(a, k[65]))
	ag = ac & (aH - aJ)
	l = ag + af + C&255
	ah = A + -12
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 42, 1))))
	if ad < aK {
		goto o
	}
	ai = l + -5
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	aM = aL&240 | g
	*B(p.Add(a, u(ai))) = b(aM)
	if l1 == 0 {
		goto b
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-3)), 0, 1))))
	if aN&7 == 3 {
		goto b
	}
	Fn57769(m, l1, l, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	aR = 0
	aS = *I(p.Add(a, k[65]))
	ak = (aR - aS) & ah
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-11)), 0, 1))))
	n = ak + aT<<8 + aU
	D = t - g
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 42, 1))))
	if -1 < aV {
		goto p
	}
	al = n + -5
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aX = aW&240 | D
	*B(p.Add(a, u(al))) = b(aX)
	if l1 == 0 {
		goto c
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-3)), 0, 1))))
	if aY&7 == 3 {
		goto c
	}
	Fn57769(m, l1, n, D)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
e:
	K = -5
	goto f
j:
	o = *I(p.Add(a, v(u(j))+34))
	an = 24
	ao = 65280
	ap = 8
	q = *I(p.Add(a, v(u(j))+4))
	aq = 24
	ar = 65280
	as = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q<<(uint(aq)%32) | q&ar<<(uint(as)%32) | (i(u(q)>>(uint(as)%32))&ar | i(u(q)>>(uint(aq)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o<<(uint(an)%32) | o&ao<<(uint(ap)%32) | (i(u(o)>>(uint(ap)%32))&ao | i(u(o)>>(uint(an)%32)))
	*I(p.Add(a, u(c))) = f
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = N & e
	a2 = *I(p.Add(a, k[64]))
	a3 = Fn9386(m, a2, 1557723, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = N & (e + T)
	goto d
k:
	x = j + f
	goto l
o:
	aj = l + -6
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	aQ = aP&240 | g
	*B(p.Add(a, u(aj))) = b(aQ)
	goto b
a:
	return
p:
	am = n + -6
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	a1 = a0&240 | D
	*B(p.Add(a, u(am))) = b(a1)
	goto c
}
func Fn57944(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, b, C, l, D, E, c, F, af, ag, d, ah, e, ai, f, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, G, J, av, aw, K i
	var n, L, ax, N, ay, az, O, P, o, Q, R, q, aA, S, aB, aC i
	var T, U, r, V, W, aD, X, s, Y, aE, t, aF, Z, aG, aH, w i
	var g, aI, h, aJ, aK, aL, aM, aN, aO, aP, aa, x, ab, aQ, y, aR i
	var ac, aS, aT, z, aU, aV, aW, aX, aY, aZ, a0, a1, k, a2, A, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ad i
	var bg, bh, bi j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = af, aj, al, an, aq, at, aJ, aL, aN, aU, aX, a0, a3, a5, a7, ba
	_, _ = bc, be
	ae = m.G0
	b = ae - 160
	m.G0 = b
	if l0 == 0 {
		goto i
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 2))))
	l = (i(u(C)>>9) | C<<7) & 1023
	if l == 0 {
		goto j
	}
	D = l0 + -6
	E = 0
	c = E
	F = E
k:
	af = Fn57956(m, 0, l0, c, b+156)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if d == -1 {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(d) < u(ah) {
		goto e
	}
	e = Fn52838(m, b+4, 1, 12748)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	f = e + 4
	aj = Fn9639(m, f, 1527470, 13)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn8123(m, f, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn9639(m, f, 1517963, 5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, v(u(b))+156))
	aq = Fn8123(m, f, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	be = Fn59015(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
f:
	ad = 0
l:
	m.G0 = b + 160
	return ad
j:
	k = Fn52838(m, b+4, 1, 12747)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150416
	A = k + 4
	a3 = Fn9639(m, A, 1514010, 11)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	a5 = Fn8123(m, A, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	a7 = Fn9639(m, A, 164979, 7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	bc = Fn59015(m, k)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
m:
	a0 = Fn59015(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
i:
	Fn58989(m, 502297, 518078, 1406)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	s = i(u(aD<<8|X)>>(uint(W)%32)) & 1023
	if s != 0 {
		goto o
	}
	w = 0
g:
	if r == w {
		ad = W
		goto l
	}
	g = Fn52838(m, b+4, 1, 12749)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	h = g + 4
	aJ = Fn9639(m, h, 1526882, 21)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = Fn8123(m, h, r)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	aN = Fn9639(m, h, 1517962, 6)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	x = i(u(aP<<8|aa)>>1) & 1023
	if x != 0 {
		goto p
	}
	z = 0
h:
	aU = Fn8123(m, h, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	goto m
a:
	return 0
e:
	if d != -1 {
		U = d
		goto q
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	if c != 0 {
		goto r
	}
	J = 1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	P = G & J
	o = J
	Q = av & 64
	R = 0
s:
	if Q != 0 {
		goto t
	}
	q = -6
u:
	if P == 0 {
		goto v
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(q-o))), 0, 1))))
	T = aA & 127
w:
	U = T - R
q:
	r = U + F
	V = c + 1
	if V != l {
		c = V
		F = r
		goto k
	}
	goto n
b:
	as = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn59015(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	K = aw & 64
	if K != 0 {
		goto x
	}
	n = -6
y:
	L = G & 1
	if L == 0 {
		goto z
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(n-c))), 0, 1))))
	O = ax & 127
A:
	P = L
	o = c + 1
	Q = K
	R = O
	goto s
x:
	n = -7
	goto y
z:
	N = l0 + (n - c<<1)
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = ay<<8&16128 | az
	goto A
t:
	q = -7
	goto u
v:
	S = l0 + (q - o<<1)
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	T = aB<<8&16128 | aC
	goto w
o:
	Y = -6
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+Y)), 0, 1))))
	if aE&64 != 0 {
		goto B
	}
	t = Y
C:
	if X&1 == 0 {
		goto D
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(t-s))), 0, 1))))
	w = aF & 127
	goto g
B:
	t = -7
	goto C
D:
	Z = l0 + (t - s<<1)
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1, 1))))
	w = aG<<8&16128 | aH
	goto g
c:
	aW = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = Fn59015(m, g)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
p:
	ab = -6
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+ab)), 0, 1))))
	if aQ&64 != 0 {
		goto E
	}
	y = ab
F:
	if aa&1 == 0 {
		goto G
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(y-x))), 0, 1))))
	z = aR & 127
	goto h
E:
	y = -7
	goto F
G:
	ac = l0 + (y - x<<1)
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	z = aS<<8&16128 | aT
	goto h
d:
	a9 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = Fn59015(m, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
}
func Fn58201(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, b, aa, ab, e, ac, f, D, E, F, w, ad, ae, x, g, af i
	var h, y, z, G, K, ag, L, ah, ai, aj, N, O, ak, al, am, P i
	var A, an, ao, ap, aq, ar, as, B, at, au, Q, R, av, T, c, U i
	var V, W, X, aw, l, n, ax, d, o, q, r, s, t, ay, az, aA i
	var aB, aC, Y, C i
	var aD, aE, aF j
	_ = az
	Z = m.G0
	b = Z - 80
	m.G0 = b
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u((aa-ab)&ac)), 12, 4)))
	D = 24
	E = 65280
	F = 8
	w = f<<(uint(D)%32) | f&E<<(uint(F)%32) | (i(u(f)>>(uint(F)%32))&E | i(u(f)>>(uint(D)%32)))
	if w != -1 {
		goto f
	}
	ad = *I(p.Add(a, u(l0)))
	Fn57561(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = 1502
b:
	m.G0 = b + 80
	return C
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d != 0 {
		goto h
	}
	Y = 0
i:
	*I(p.Add(a, v(u(e))+8)) = Y
	C = 10
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = aD
	if u(g+50800016) < 50800000 {
		goto k
	}
	af = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if h == af {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	z = *I(p.Add(a, u(h)))
	if y != z {
		goto l
	}
	L = 0
m:
	if L == 0 {
		goto d
	}
k:
	Fn58989(m, 1437684, 517356, 490)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ai != 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+68)) = w
	*I(p.Add(a, v(u(b))+64)) = g
	*I(p.Add(a, v(u(b))+60)) = 495
	*I(p.Add(a, v(u(b))+56)) = 517356
	aj = *I(p.Add(a, u(l0)))
	aE = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+32)) = aE
	N = 1
	O = 0
	ak = Fn53750(m, b+64, b+72, N, O, N, b+32, aj, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = ak
o:
	at = *I(p.Add(a, u(l0)))
	Fn57566(m, at, x, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+16)) = B
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 184, 4)))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 42, 1))))
	if av < Q {
		goto p
	}
	T = 101
q:
	c = R + T
	*I(p.Add(a, v(u(e))+8)) = c
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	V = 8
	W = U<<(uint(V)%32) | i(u(U)>>(uint(V)%32))
	X = W & 65535
	aw = 0
	l = *I(p.Add(a, k[65]))
	n = c & (aw - l)
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if ax <= -1 {
		goto r
	}
	d = X
e:
	if u(d) < u(l) {
		goto g
	}
	o = *I(p.Add(a, v(u(n))+34))
	q = *I(p.Add(a, v(u(n))+4))
	r = 24
	s = 65280
	t = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = q<<(uint(r)%32) | q&s<<(uint(t)%32) | (i(u(q)>>(uint(t)%32))&s | i(u(q)>>(uint(r)%32)))
	*I(p.Add(a, u(b))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = (l + -1) & c
	*I(p.Add(a, v(u(b))+12)) = o<<(uint(r)%32) | o&s<<(uint(t)%32) | (i(u(o)>>(uint(t)%32))&s | i(u(o)>>(uint(r)%32)))
	ay = *I(p.Add(a, k[64]))
	az = Fn9386(m, ay, 1557723, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
l:
	G = Fn9494(m, z, g, (y-z)>>2)
	a = m.M
	if G != 0 {
		goto s
	}
	K = y
t:
	ag = *I(p.Add(a, v(u(h))+4))
	L = base.B2i32(K != ag)
	goto m
s:
	K = G
	goto t
n:
	*I(p.Add(a, v(u(b))+68)) = w
	*I(p.Add(a, v(u(b))+64)) = g
	*I(p.Add(a, v(u(b))+52)) = 501
	*I(p.Add(a, v(u(b))+48)) = 517356
	am = *I(p.Add(a, u(l0)))
	aF = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+40)) = aF
	P = 0
	A = Fn53750(m, b+64, b+72, 8, P, 1, b+40, am, P)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l0)))
	ap = Fn53757(m, 1, A, 52, 517356, 504, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l0)))
	Fn57566(m, ar, A, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ap == 0 {
		C = 22
		goto b
	}
	B = A
	goto o
p:
	T = 99
	goto q
r:
	if W&65535 == 0 {
		d = Q
		goto e
	}
	d = (l + -1) & (c + X)
	goto e
j:
	return 0
h:
	Y = n + d
	goto i
}
func Fn60833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, P, Q, R, S, T, U, V, W, l, X, Y, d, Z, aa i
	var n, D, ab, o, E, e, F, q, ac, ad, ae, G, f, af, r, s i
	var ag, ah, t, H, g, K, w, L, x, ai, y, z, aj, A, C, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, h i
	var N, aw, ax, ay j
	_, _, _, _ = S, am, ap, ar
	O = m.G0
	c = O - 18560
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if P != 0 {
		goto g
	}
	h = -4
b:
	m.G0 = c + 18560
	return h
g:
	base.MemoryFill(m, c+40, i(0), i(18520))
	N = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = N
	*J(p.Add(a, v(u(c))+48)) = N
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(Q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 8))) = 223673892864
	*I(p.Add(a, v(u(c))+168)) = 16
	*J(p.Add(a, v(u(c))+160)) = 1125865547366392
	*J(p.Add(a, v(u(c))+152)) = 520192
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18552, 4))) = 366885
	*I(p.Add(a, v(u(c))+v(k[66]))) = l1
	*I(p.Add(a, v(u(c))+204)) = 1024
	*J(p.Add(a, v(u(c))+56)) = 9223372036854775807
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+200)) = R | 46401536
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 14887500, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, 0, 14887536, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l1, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, v(u(c))+64)) = aw
	l = Fn60832(m, l0, l1, c+32, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l == 0 {
		h = l
		goto b
	}
	Y = i(*B(p.Add(a, v(u(c))+212)))
	if Y&1 == 0 {
		h = l
		goto b
	}
	d = Fn9626(m, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	D = Fn64572(m, aa, 65536, n, n)
	a = m.M
	if D == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 2
h:
	ab = *I(p.Add(a, u(d)))
	o = 0
	E = Fn64572(m, ab, 2, o, o)
	a = m.M
	if E == o {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10754
i:
	e = 25
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[67]))), 0, 1))))
	if F == 47 {
		goto d
	}
	if F == 92 {
		goto d
	}
	e = e + -1
	goto j
a:
	return 0
d:
	q = 0
	if e != 0 {
		f = q
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[68]))), 0, 1))))
	if ac != 112 {
		f = q
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[69]))), 0, 1))))
	if ad != 108 {
		f = q
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[70]))), 0, 1))))
	if ae == 95 {
		goto k
	}
	G = 0
l:
	f = G
c:
	if f == 0 {
		goto e
	}
	af = *I(p.Add(a, u(d)))
	r = 0
	s = Fn64572(m, af, 512, r, r)
	a = m.M
	if s == r {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ag = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ag
e:
	ah = *I(p.Add(a, u(d)))
	t = 0
	H = Fn64572(m, ah, 128, t, t)
	a = m.M
	if H == t {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 996
m:
	g = 40
n:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[71]))), 0, 1))))
	if K == 47 {
		goto f
	}
	if K == 92 {
		goto f
	}
	w = -1
	L = g + w
	if L != w {
		g = L
		goto n
	}
	x = w
o:
	ai = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, ai, 64, y, y)
	a = m.M
	if z == y {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 39 - x
	*I(p.Add(a, u(z))) = x + 511425
p:
	aj = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, aj, 256, A, A)
	a = m.M
	if C == A {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 8
	*I(p.Add(a, u(C))) = 366885
q:
	ak = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+496)), 0, 4)))
	ax = *J(p.Add(a, v(u(c))+v(k[72])))
	*J(p.Add(a, v(u(c))+4)) = ax
	*I(p.Add(a, u(c))) = al
	am = Fn9627(m, d, 10754, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto r
	}
	ar = Fn9629(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = at & -262145
	au = Fn60832(m, l0, l1, c+32, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = au
	goto b
k:
	G = 305676
	goto l
r:
	ao = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn9629(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
f:
	x = g
	goto o
}
func Fn61310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, c, aS, aT, g, aU, Q, aV, aW, h, R, aX, S, aY, w, e i
	var T, aZ, V, a0, a1, W, x, y, X, Y, Z, aa, ab, ac, a2, a3 i
	var ad, ae, af, z, ag, ah, A, l, C, n, D, E, ai, a4, aj, a5 i
	var ak, al, F, am, an, ao, a6, G, ap, H, aq, a7, o, q, ar, as i
	var K, at, L, a8, r, N, au, d, a9, ba, av, bb, aw, ax, ay, bc i
	var bd, az, be, aA, aB, bf, bg, aC, bh, bi, aD, bj, bk, bl, bm, bn i
	var bo, s, aE, aF, aG, bp, aH, bq, br, f, bs, t, O, bt, bu, aI i
	var bv, bw, aJ, bx, aK, aL, by, bz, aM, aN, bA, bB, aO, aP, aQ i
	var P, bC, bD, bE j
	_, _, _, _, _, _, _ = a2, bk, bm, br, bt, by, bA
	aR = m.G0
	c = aR - 1728
	m.G0 = c
	base.MemoryFill(m, c+1544, i(0), i(184))
	aS = Fn52070(m, c+512, l0, 9359917, 892623, 260)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = Fn52214(m, aS, 67108864, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if g < 0 {
		goto k
	}
	Q = 0
	aV = Fn52077(m, c+1544, g, 16384, 1, 0, Q, 20, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto l
	}
	h = c | 15
	R = 0
	w = R
	e = R
b:
	T = Fn52073(m, c+1544, c, 511)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if T == 0 {
		goto m
	}
	V = T + c + -1
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if a0 != 10 {
		goto n
	}
	a1 = 0
	*B(p.Add(a, u(V))) = b(a1)
n:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if W == 0 {
		goto b
	}
	if W == 35 {
		goto o
	}
	e = e + 1
	goto b
d:
	m.G0 = c + 1728
	return aQ
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = aP
	aQ = 0
	goto d
f:
	bA = Fn52215(m, g, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aO = aM
	aP = aN
	goto e
g:
	by = Fn52094(m, c+1544)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aM = aK
	aN = aL
	goto f
p:
	bw = m.G1
	aJ = bw + 496
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	aK = aJ
	aL = bx
	goto g
k:
	bu = m.G1
	aI = bu + 496
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aO = aI
	aP = bv
	goto e
a:
	return 0
l:
	aX = m.G1
	S = aX + 496
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aM = S
	aN = aY
	goto f
m:
	au = e << 4
	d = Fn52206(m, au+144, 48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if d != 0 {
		goto q
	}
	ba = m.G1
	av = ba + 496
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aK = av
	aL = bb
	goto g
o:
	x = c | 1
	y = 1020149
	X = 14
r:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if Y != Z {
		goto s
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		x = x + aa
		y = y + aa
		X = ab
		goto r
	}
	ac = 0
t:
	if ac != 0 {
		goto b
	}
	a2 = 14890532
	a3 = *I(p.Add(a, base.MemoryEA(m, 14890532, 0, 4)))
	if a3 != 0 {
		goto u
	}
	N = 0
h:
	w = N
	goto b
s:
	ac = Y - Z
	goto t
u:
	ad = *I(p.Add(a, base.MemoryEA(m, 14890532, 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae != 0 {
		goto v
	}
	af = 0
	K = af
	at = af
w:
	L = 0
	if K == L {
		r = L
		goto c
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if a8 == 0 {
		r = L
		goto c
	}
	if K != 1 {
		r = -1
		goto c
	}
	r = at + 1
c:
	N = r
	goto h
v:
	z = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	A = ae
	l = z
	C = z
	n = z
x:
	if ah&255 != 0 {
		goto y
	}
	an = h
	ao = A
z:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	G = an
	ap = a6
A:
	if ap&255 != 0 {
		goto B
	}
	H = G
C:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if aq == 32 {
		goto D
	}
	if aq == 0 {
		goto E
	}
	o = l
	q = C
i:
	ar = n + 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ar<<2)), 0, 4)))
	if as != 0 {
		A = as
		l = o
		C = q
		n = ar
		goto x
	}
	K = o
	at = q
	goto w
y:
	D = h
	E = A
	ai = ah
F:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+ai&255)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+aj)), 0, 1))))
	if a4 != a5 {
		G = D
		ap = aj
		goto A
	}
	ak = 1
	al = E + ak
	F = D + ak
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if am != 0 {
		D = F
		E = al
		ai = am
		goto F
	}
	an = F
	ao = al
	goto z
B:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if a7 != 0 {
		o = l
		q = C
		goto i
	}
	o = l + 1
	q = n
	goto i
D:
	H = H + 1
	goto C
E:
	N = n + 1
	goto h
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = e
	aw = d + 144
	*I(p.Add(a, u(d))) = aw
	ax = 0
	if ax < w {
		goto G
	}
	ay = ax
H:
	*I(p.Add(a, v(u(d))+44)) = ay
	*I(p.Add(a, v(u(d))+8)) = aw + au
	if e != 0 {
		goto I
	}
	bc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 1))) = b(bc)
I:
	Fn52072(m, c+1544, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	az = Fn52073(m, c+1544, c, 511)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if az == 0 {
		goto J
	}
	aA = az
K:
	aB = aA + c + -1
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if bf != 10 {
		goto L
	}
	bg = 0
	*B(p.Add(a, u(aB))) = b(bg)
L:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aC == 0 {
		goto j
	}
	if aC == 35 {
		goto j
	}
	bh = m.T0[l1].(func(*base.Module, i, i) i)(m, l2, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto p
	}
j:
	aD = Fn52073(m, c+1544, c, 511)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aD != 0 {
		aA = aD
		goto K
	}
J:
	bk = Fn52094(m, c+1544)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn52215(m, g, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = 0
	bo = m.G0
	s = bo - 32
	aE = s + 16
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = P
	aF = s + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = P
	bC = *J(p.Add(a, v(u(s))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+116)), 0, 8))) = bC
	bD = *J(p.Add(a, u(aE)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+124)), 0, 8))) = bD
	bE = *J(p.Add(a, u(aF)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+132)), 0, 8))) = bE
	*I(p.Add(a, v(u(d))+76)) = d
	aG = 18400816
	bp = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if bp&15 != 0 {
		goto M
	}
	aH = 0
	bq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aG, i(4), 4))), base.Ui32(aH), base.Ui32(i(10))))
	if bq == aH {
		goto N
	}
M:
	br = Fn9547(m, aG, 0)
	a = m.M
N:
	f = d + 68
	bs = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18527744, 4)))
	if t == bs {
		goto O
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if O == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = f
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = O
	*I(p.Add(a, u(t))) = f
Q:
	*I(p.Add(a, k[73])) = f
	*I(p.Add(a, v(u(d))+72)) = t
	bt = Fn9550(m, 18400816)
	a = m.M
	aQ = d
	goto d
G:
	ay = w
	goto H
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	goto Q
}
func Fn62189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ab, c, ac, A, C, ad, k, e, D, E, ae, af, ag, F, G, d i
	var H, ah, ai, aj, ak, al, g, q, K, am, l, r, s, t, L, w i
	var an, ao, ap, aq, N, ar, n, O, as, at, P, au, Q, R, av, S i
	var T, h, aw, U, ax, ay, V, o, x, az, W, aA, aB, aC, aD, f i
	var y, aE, aF, X, Y, Z, aG, aH, aI, aJ i
	var aK, aL, aM, aa, aN, aO, z j
	_, _ = af, aE
	ab = m.G0
	c = ab - 2128
	m.G0 = c
	if l2 == 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ac == 0 {
		goto c
	}
	A = c + 1036
	C = l0 + 40
	ad = m.G1
	k = c + 8
	e = l2
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if D != 8 {
		d = e
		H = D
		goto g
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1088)), 0, 8))) = aK
	aL = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1080, 8))) = aL
	E = e
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, l1, c+1080, c+1096)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = c + 1080
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1088, 4)))
	if G == 8 {
		E = F
		goto h
	}
	d = F
	H = G
g:
	if l5 == 0 {
		goto i
	}
	ah = Fn62194(m, l0, d, l6)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if aj != 7 {
		goto j
	}
k:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aH = *I(p.Add(a, u(d)))
	Fn62189(m, l0, l1, aG, l3, aH, 1, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aJ != 0 {
		e = e + 16
		goto f
	}
c:
	m.G0 = c + 2128
	return
a:
	return
d:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1044)), 0, 8))) = z
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1052)), 0, 1))) = b(O)
	*J(p.Add(a, u(c))) = z
	if n == O {
		goto l
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296072, 4)))
	*I(p.Add(a, u(c))) = n
	at = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = at
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1072, 4)))
	*I(p.Add(a, v(u(c))+1040)) = P
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1076, 4)))
	*I(p.Add(a, v(u(c))+1044)) = au
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	R = Fn26889(m, Q, Q, c+1064, as, P, l3, c+1048, k, A, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(c))+1036))
	T = 1024
	if u(S) < u(T) {
		goto m
	}
	h = T
n:
	*I(p.Add(a, v(u(c))+1036)) = h
	if R == k {
		U = h
		goto o
	}
	if h == 0 {
		goto p
	}
	base.MemoryCopy(m, k, R, h)
p:
	aw = *I(p.Add(a, v(u(c))+1036))
	U = aw
o:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+U)), 0, 1))) = b(ax)
	ay = 1
	*B(p.Add(a, v(u(c))+1052)) = b(ay)
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = *I(p.Add(a, v(u(l0))+36))
	if o < 0 {
		goto q
	}
	x = o
r:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if -1 < o {
		goto s
	}
	W = az
t:
	if x != W {
		f = o
		y = V
		goto u
	}
	aA = Fn62199(m, l0+32, x<<1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+44))
	aD = *I(p.Add(a, v(u(l0))+36))
	f = aD
	y = aC
u:
	aE = base.B2i32(f < 0)
	if f < 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+36)) = f + 1
w:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if f < 0 {
		goto x
	}
	X = C
y:
	if f < 0 {
		goto z
	}
	Y = f
A:
	Z = 1056
	base.MemoryCopy(m, X+Y*Z, c, Z)
	goto b
j:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1072)), 0, 8))) = aN
	aO = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1064, 8))) = aO
	ak = *I(p.Add(a, u(d)))
	if l4 == 0 {
		l = c
		goto e
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if al == 0 {
		l = c
		goto e
	}
	g = 0
B:
	q = c + g
	if g == 63 {
		goto C
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(K)
	if K != 0 {
		g = g + 1
		goto B
	}
C:
	am = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(am)
	l = q + 1
e:
	r = ak
	s = l
	t = l - c + -64
D:
	if t == 0 {
		goto E
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(L)
	w = 1
	if L != 0 {
		r = r + w
		s = s + w
		t = t + w
		goto D
	}
E:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+63)), 0, 1))) = b(an)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn9478(m, c)
	a = m.M
	N = Fn52155(m, ap, c, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1064)) = N
	n = N
	goto d
i:
	if H == 7 {
		goto k
	}
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1072)), 0, 8))) = aM
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1064, 8))) = aa
	n = base.I32_wrap_i64(aa)
	goto d
m:
	h = S
	goto n
q:
	x = V
	goto r
s:
	W = 200
	goto t
v:
	*I(p.Add(a, v(u(l0))+44)) = y + 1
	goto w
x:
	X = aF
	goto y
z:
	Y = y
	goto A
}
func Fn62872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, G, o, q, c, r, s, d, t, w, H, K, x, y i
	var k, z, A, e, C, L, f, l, D, E, g, F, N, h, O, P j
	var Q, R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag j
	var ah, ai, aj, ak, al j
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(G)
	o = l0 + 28
	q = l1 + 16
	if o == q {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
	if 191 < u(c+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = c
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, o, q, c)
a:
	r = l0 + 224
	s = l1 + 212
	if r == s {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	if 191 < u(d+-1) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4))) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, r, s, d)
b:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 624, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = k
	t = *I(p.Add(a, v(u(l0))+12))
	if k == 0 {
		goto c
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 640, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 8)))
	if v(A) < v(z) {
		goto c
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 8))) = e * A
	*J(p.Add(a, v(u(l0))+440)) = e * z
	C = *J(p.Add(a, v(u(l1))+632))
	*J(p.Add(a, v(u(l0))+432)) = e * C
	L = base.I64_div_u_s(C, k)
	*J(p.Add(a, v(u(l0))+448)) = e * L
f:
	w = l0 + 464
	l = *J(p.Add(a, v(u(l1))+408))
	if l == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = l
	D = *J(p.Add(a, v(u(l1))+424))
	E = *J(p.Add(a, v(u(l1))+432))
	if v(E) < v(D) {
		goto h
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 8))) = g * E
	*J(p.Add(a, v(u(l0))+480)) = g * D
	F = *J(p.Add(a, v(u(l1))+416))
	*J(p.Add(a, v(u(l0))+472)) = g * F
	N = base.I64_div_u_s(F, l)
	*J(p.Add(a, v(u(l0))+488)) = g * N
i:
	O = *J(p.Add(a, v(u(l1))+440))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8))) = O
	P = *J(p.Add(a, v(u(l1))+448))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8))) = P
	Q = *J(p.Add(a, v(u(l1))+456))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 8))) = Q
	R = *J(p.Add(a, v(u(l1))+472))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8))) = R
	S = *J(p.Add(a, v(u(l1))+480))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = S
	T = *J(p.Add(a, v(u(l1))+488))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = T
	V = *J(p.Add(a, v(u(l1))+496))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 8))) = V
	W = *J(p.Add(a, v(u(l1))+504))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 8))) = W
	X = *J(p.Add(a, v(u(l1))+464))
	*J(p.Add(a, v(u(l0))+528)) = X * 1000000
	Y = *J(p.Add(a, v(u(l1))+512))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 8))) = Y
	Z = *J(p.Add(a, v(u(l1))+520))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 584, 8))) = Z
	aa = *J(p.Add(a, v(u(l1))+528))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 8))) = aa
	ab = *J(p.Add(a, v(u(l1))+536))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 8))) = ab
	ac = *J(p.Add(a, v(u(l1))+544))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8))) = ac
	ad = *J(p.Add(a, v(u(l1))+552))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 8))) = ad
	ae = *J(p.Add(a, v(u(l1))+560))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 8))) = ae
	af = *J(p.Add(a, v(u(l1))+568))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 8))) = af
	ag = *J(p.Add(a, v(u(l1))+576))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 8))) = ag
	ah = *J(p.Add(a, v(u(l1))+584))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 8))) = ah
	ai = *J(p.Add(a, v(u(l1))+592))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 8))) = ai * 1000
	aj = *J(p.Add(a, v(u(l1))+600))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8))) = aj
	ak = *J(p.Add(a, v(u(l1))+608))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 8))) = ak
	al = *J(p.Add(a, v(u(l1))+616))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 680, 8))) = al
j:
	if n&3 != 2 {
		y = 134
		goto k
	}
	H = 0
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if n == K {
		goto l
	}
	x = 134
m:
	y = x
k:
	return y
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4))) = 0
	goto b
c:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = f
	goto f
g:
	base.MemoryFill(m, w, i(0), i(224))
	goto j
h:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+480)), 0, 8))) = h
	goto i
l:
	x = H
	goto m
}
func Fn64184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, F, G, g, K, s, L, N, O, e, y, P, Q, R, k, S i
	var t, T, U, V, c, z, l, w, W, X, n, Y, x, Z, aa, ab i
	var d, A, C, D, f i
	var o, E, q j
	r = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		f = 0
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4))) = f
	return 0
e:
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	x = *I(p.Add(a, v(u(n))+4))
	if u(Y-x) < 88 {
		goto f
	}
	*I(p.Add(a, v(u(n))+4)) = x + 88
	d = x
g:
	A = 0
	if d == A {
		f = A
		goto a
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = C
	q = 0
	*J(p.Add(a, v(u(d))+24)) = q
	*I(p.Add(a, v(u(d))+12)) = C
	*J(p.Add(a, v(u(d))+4)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = q
	D = 1
	*B(p.Add(a, v(u(d))+52)) = b(D)
	*I(p.Add(a, v(u(d))+44)) = 967119
	*I(p.Add(a, u(d))) = 11574116
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = q
	*B(p.Add(a, v(u(d))+76)) = b(D)
	*I(p.Add(a, v(u(d))+68)) = 964849
	*I(p.Add(a, v(u(d))+40)) = 11549156
	*I(p.Add(a, v(u(d))+64)) = 11549208
	*I(p.Add(a, v(u(d))+20)) = d + 64
	*I(p.Add(a, v(u(d))+16)) = d + 40
	f = d
	goto a
d:
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	t = *I(p.Add(a, v(u(k))+4))
	if u(S-t) < 736 {
		goto h
	}
	*I(p.Add(a, v(u(k))+4)) = t + 736
	c = t
i:
	z = 0
	if c == z {
		f = z
		goto a
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = E
	l = 0
	*I(p.Add(a, v(u(c))+12)) = l
	*J(p.Add(a, v(u(c))+4)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11573928
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = l
	*I(p.Add(a, v(u(c))+56)) = 1011325
	w = 1
	*H(p.Add(a, v(u(c))+48)) = h(w)
	*I(p.Add(a, v(u(c))+36)) = 11561648
	*H(p.Add(a, v(u(c))+64)) = h(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = l
	*B(p.Add(a, v(u(c))+404)) = b(w)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(l)
	f = c
	goto a
c:
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	s = *I(p.Add(a, v(u(g))+4))
	if u(K-s) < 64 {
		goto j
	}
	*I(p.Add(a, v(u(g))+4)) = s + 64
	e = s
k:
	y = 0
	if e == y {
		f = y
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = o
	*I(p.Add(a, v(u(e))+12)) = 0
	*J(p.Add(a, v(u(e))+4)) = o
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 1))) = b(P)
	*I(p.Add(a, v(u(e))+44)) = 860351
	*I(p.Add(a, u(e))) = 11574040
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = o
	*I(p.Add(a, v(u(e))+40)) = 11559060
	*I(p.Add(a, v(u(e))+16)) = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = o
	f = e
	goto a
j:
	L = Fn52150(m, g, 64)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		e = L
		goto k
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	T = Fn52150(m, k, 736)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = T
		goto i
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = Fn52150(m, n, 88)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = Z
		goto g
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, eN, bP, bQ, as, d, Q, bR, eO, bS, bT, eP, eQ, eR, aQ, at i
	var t, R, aR, S, y, bU, bV, bW, eS, eT, eU, aS, au, w, T, aT i
	var U, bX, bY, V, eV, eW, bZ, eX, k, eY, eZ, e0, W, aU, b0, aV i
	var b1, b2, b3, X, b4, e1, b5, aW, b6, e2, b7, e3, b8, b9, ca, cb i
	var e4, cc, cd, ce, e5, cf, cg, e6, ch, e7, ci, cj, e8, ck, e9, cl i
	var aX, cm, cn, av, aw, co, cp, cq, fa, aY, fb, cr, fc, cs, Y, ct i
	var cu, cv, cw, cx, cy, cz, fd, f, cA, cB, z, cC, cD, cE, fe, cF i
	var cG, ff, fg, aZ, cH, a0, cI, cJ, cK, cL, cM, fh, ax, fi, fj, fk i
	var a1, cN, cO, a2, cP, a3, cQ, a4, cR, cS, cT, cU, a5, cV, a6, cW i
	var cX, cY, cZ, c0, c1, c2, c3, fl, fm, a7, c4, a8, c5, c6, c7, c8 i
	var c9, da, a9, db, dc, dd, fn, ay, ba, fo, bb, az, de, aA, df, dg i
	var dh, bc, bd, l, be, fp, A, di, bf, dj, Z, fq, C, dk, fr, dl i
	var dm, dn, do, dp, bg, bh, n, bi, fs, aa, dq, dr, bj, ab, ft, ac i
	var ds, fu, dt, du, aB, aC, bk, bl, dv, dw, dx, aD, dy, dz, fv, ad i
	var bm, bn, ae, D, fw, E, bo, dA, fx, dB, dC, dD, fy, aE, aF, F i
	var G, fz, af, dE, fA, dF, fB, bp, g, ag, bq, dG, H, o, br, fC i
	var dH, fD, bs, ah, dI, h, fE, dJ, ai, bt, aj, fF, fG, K, fH, dK i
	var bu, dL, dM, bv, dN, bw, dO, bx, e, dP, dQ, dR, by, bz, dS, dT i
	var dU, bA, dV, L, dW, bB, q, bC, dX, dY, dZ, d0, fI, d1, d2, N i
	var O, d3, d4, aG, bD, d5, bE, fJ, d6, d7, d8, aH, ak, fK, fL, al i
	var d9, bF, ea, fM, fN, eb, fO, ec, ed, bG, ee, ef, bH, eg, bI, eh i
	var fP, fQ, ei, ej, ek, el, aI, bJ, fR, aJ, em, bK, fS, en, eo, bL i
	var ep, eq, P, x, er, es, et, eu, bM, ev, fT, fU, am, an, fV, ao i
	var ew, ex, fW, ey, fX, ap, fY, ez, eA, aK, fZ, bN, f0, eB, f1 i
	var eC, eD, r, f2, f3, f4, f5, f6, f7, f8, f9, s, ga, gb, gc, gd j
	var ge, gf, gg, gh, aL, gi, eE, eF, eG, eH, aq, aM, gj, eI, eJ, eK j
	var eL, ar, aN, gk, gl, gm, gn, aO, gp, gq, gr, gs, gt, eM, bO, gu j
	var gv, aP, gw, gx, gy, gz, gA, gB, gC, gD j
	_ = fY
	c = l4 + l5
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	bP = base.B2i32(l7 != 0) & base.B2i32(u(eN+-1) < 2)
	if bP != 0 {
		goto y
	}
	bQ = -2097151998
z:
	if bP != 0 {
		goto A
	}
	as = 2097151998
B:
	if u(as) < u(l5) {
		goto C
	}
	d = l4
D:
	if u(l5) < u(as) {
		goto E
	}
	Q = as
F:
	bR = 0
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	bS = base.B2i32(l1 != bR) & base.B2i32(eO == 1)
	if l5 == bR {
		goto G
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != bT {
		goto H
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	eR = *I(p.Add(a, v(u(l0))+8))
	R = eP
	aR = eQ
	S = eR
q:
	y = d + Q
	*I(p.Add(a, u(l0))) = y
	if u(y) <= u(S+aR) {
		goto r
	}
	if u(S+R) <= u(d) {
		goto r
	}
	bU = y - S
	if u(bU) < u(R) {
		goto I
	}
	bV = R
J:
	*I(p.Add(a, v(u(l0))+16)) = bV
r:
	if bS == 0 {
		goto s
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != bW {
		goto K
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	eU = *I(p.Add(a, v(u(l1))+8))
	T = eS
	aT = eT
	U = eU
t:
	*I(p.Add(a, u(l1))) = y
	if u(y) <= u(U+aT) {
		goto n
	}
	if u(U+T) <= u(d) {
		goto n
	}
	bX = y - U
	if u(bX) < u(T) {
		goto L
	}
	bY = T
M:
	*I(p.Add(a, v(u(l1))+16)) = bY
n:
	V = l3 + 84
	eV = *I(p.Add(a, v(u(l3))+48))
	if eV != 0 {
		bZ = 0
		goto N
	}
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bZ = c - eW
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = bZ
	eX = m.G0
	k = eX - 32
	m.G0 = k
	eY = *I(p.Add(a, v(u(l1))+4))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = 4294967295
	eC = -1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	b0 = 64
	if u(W) < u(b0) {
		goto O
	}
	aV = b0
P:
	if u(aU+-1) < u(aV) {
		goto Q
	}
	b1 = 0
R:
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = (eC<<(uint(base.I64_extend_i32_u(aU))%64) ^ eC) << (uint(base.I64_extend_i32_u(b1)) % 64)
	if u(c) <= u(d) {
		goto S
	}
	b2 = l1 + 36
	b3 = -1
	X = d
T:
	b4 = 0
	*I(p.Add(a, v(u(k))+12)) = b4
	e1 = Fn65928(m, k+16, X, c-X, b2, k+12)
	a = m.M
	b5 = *I(p.Add(a, v(u(k))+12))
	if b5 == b4 {
		goto U
	}
	aW = b2
	b6 = b5
V:
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	b7 = X + e2
	if u(b7) < u(d+W) {
		goto W
	}
	e3 = *I(p.Add(a, v(u(l1))+24))
	b8 = b7 + (0 - W)
	eD = Fn65812(m, b8, W, 0)
	a = m.M
	b9 = base.I32_wrap_i64(eD) & i(j(b3<<(uint(eZ-e0)%32))^j(b3))
	ca = *I(p.Add(a, v(u(V))+8))
	cb = 3
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	cc = e4 + b9
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(e3+b9<<(uint(ca)%32)<<(uint(cb)%32)+cd<<(uint(cb)%32))), 0, 8))) = eD&-4294967296 | base.I64_extend_i32_u(b8-eY)
	ce = -1
	e5 = (cd + 1) & i(j(ce<<(uint(ca)%32))^j(ce))
	*B(p.Add(a, u(cc))) = b(e5)
W:
	cf = b6 + -1
	if cf != 0 {
		aW = aW + 4
		b6 = cf
		goto V
	}
U:
	cg = X + e1
	if u(cg) < u(c) {
		X = cg
		goto T
	}
S:
	m.G0 = k + 32
s:
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = e6
	ch = *I(p.Add(a, v(u(l0))+4))
	e7 = *I(p.Add(a, v(u(l3))+48))
	if e7 != 0 {
		goto X
	}
	ci = c - ch
Y:
	*I(p.Add(a, v(u(l0))+24)) = ci
	cj = 1
	e8 = *I(p.Add(a, v(u(l3))+12))
	ck = e8 + 3
	e9 = *I(p.Add(a, v(u(l3))+8))
	cl = e9 + cj
	if u(cl) < u(ck) {
		goto Z
	}
	aX = cl
aa:
	cm = 31
	if u(aX) < u(cm) {
		goto ab
	}
	cn = cm
ac:
	av = cj << (uint(cn) % 32)
	if u(av) < u(Q) {
		goto ad
	}
	aw = d
ae:
	*I(p.Add(a, v(u(l0))+28)) = aw - ch
	if u(Q) < u(av) {
		goto af
	}
	co = av
ag:
	if u(co) < 9 {
		goto ah
	}
	cp = *I(p.Add(a, v(u(l0))+4))
	if u(c-cp) < 2097152001 {
		goto ai
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = cq
	fa = *I(p.Add(a, v(u(l0))+20))
	aY = 1
	*I(p.Add(a, v(u(l0))+20)) = fa + aY
	fb = *I(p.Add(a, v(u(l3))+4))
	cr = aY << (uint(fb) % 32)
	fc = *I(p.Add(a, v(u(l3))+8))
	cs = *I(p.Add(a, v(u(l3))+28))
	Y = aY << (uint(fc-base.B2i32(5 < u(cs))) % 32)
	if u(Y) < u(cr) {
		goto aj
	}
	ct = Y
ak:
	cu = aw - cp
	cv = i(j(Y)+j(i(-1))) & cu
	cw = 2
	if u(cw) < u(Y) {
		goto al
	}
	cx = cw
am:
	if u(cv) < 2 {
		goto an
	}
	cy = 0
ao:
	cz = ct + cv + cy
	*I(p.Add(a, v(u(l0))+4)) = aw - cz
	fd = *I(p.Add(a, v(u(l0))+8))
	f = cu - cz
	*I(p.Add(a, v(u(l0))+8)) = fd + f
	cA = 2
	cB = *I(p.Add(a, v(u(l0))+16))
	z = f + cA
	if u(cB) < u(z) {
		goto ap
	}
	cC = cB - f
aq:
	*I(p.Add(a, v(u(l0))+16)) = cC
	cD = *I(p.Add(a, v(u(l0))+12))
	if u(cD) < u(z) {
		goto ar
	}
	cE = cD - f
as:
	*I(p.Add(a, v(u(l0))+12)) = cE
	fe = *I(p.Add(a, v(u(l3))+12))
	cF = i(1) << (uint(fe) % 32)
	cG = 16
	ff = base.I32_div_s(cF, cG)
	if cF < cG {
		ax = cs
		goto at
	}
	fg = *I(p.Add(a, v(u(l0))+92))
	aZ = fg
	cH = 0
au:
	a0 = 0
av:
	cI = aZ + a0
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	if u(cJ) < u(z) {
		goto aw
	}
	cK = cJ - f
ax:
	*I(p.Add(a, u(cI))) = cK
	cL = a0 + 4
	if cL != 64 {
		a0 = cL
		goto av
	}
	cM = cH + 1
	if cM != ff {
		aZ = aZ + 64
		cH = cM
		goto au
	}
	fh = *I(p.Add(a, v(u(l3))+28))
	ax = fh
at:
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if fi != 0 {
		goto u
	}
	if ax == 1 {
		goto b
	}
	if 2 < u(ax+-3) {
		goto u
	}
	fj = *I(p.Add(a, v(u(l3))+140))
	if fj == 1 {
		goto b
	}
u:
	fk = *I(p.Add(a, v(u(l3))+8))
	a1 = i(1) << (uint(fk) % 32)
	cN = base.I32_div_s(a1, i(16))
	cO = *I(p.Add(a, v(u(l0))+100))
	if ax != 6 {
		goto ay
	}
	if a1 < 16 {
		goto b
	}
	a2 = cO
	cP = 0
az:
	a3 = 0
aA:
	cQ = a2 + a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	if u(a4) < u(z) {
		goto aB
	}
	cR = a4 - f
aC:
	if a4 == 1 {
		goto aD
	}
	cS = cR
aE:
	*I(p.Add(a, u(cQ))) = cS
	cT = a3 + 4
	if cT != 64 {
		a3 = cT
		goto aA
	}
	cU = cP + 1
	if cU != cN {
		a2 = a2 + 64
		cP = cU
		goto az
	}
b:
	c1 = *I(p.Add(a, v(u(l0))+32))
	if c1 == 0 {
		goto v
	}
	c2 = i(1) << (uint(c1) % 32)
	c3 = 16
	fl = base.I32_div_s(c2, c3)
	if c2 < c3 {
		goto v
	}
	fm = *I(p.Add(a, v(u(l0))+96))
	a7 = fm
	c4 = 0
aF:
	a8 = 0
aG:
	c5 = a7 + a8
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if u(c6) < u(z) {
		goto aH
	}
	c7 = c6 - f
aI:
	*I(p.Add(a, u(c5))) = c7
	c8 = a8 + 4
	if c8 != 64 {
		a8 = c8
		goto aG
	}
	c9 = c4 + 1
	if c9 != fl {
		a7 = a7 + 64
		c4 = c9
		goto aF
	}
v:
	da = *I(p.Add(a, v(u(l2))+12))
	if u(da) <= u(cq) {
		goto aJ
	}
	*I(p.Add(a, v(u(l2))+16)) = da
aJ:
	a9 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = a9
	*I(p.Add(a, v(u(l0))+24)) = a9
	db = *I(p.Add(a, v(u(l0))+28))
	dc = db - f
	if u(db) < u(dc) {
		goto aK
	}
	dd = dc
aL:
	*I(p.Add(a, v(u(l0))+28)) = dd
ai:
	fn = *I(p.Add(a, v(u(l3))+28))
	switch fn + -1 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2, 3, 4:
		goto aO
	case 5, 6, 7, 8:
		goto aP
	default:
	}
a:
	f1 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+28)) = c - f1
ah:
	return
y:
	bQ = -16777214
	goto z
A:
	as = 16777214
	goto B
C:
	d = c + bQ
	goto D
E:
	Q = l5
	goto F
G:
	if bS == 0 {
		goto s
	}
	goto n
H:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = aQ
	at = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = at
	t = bT - at
	*I(p.Add(a, v(u(l0))+12)) = t
	*I(p.Add(a, v(u(l0))+4)) = d - t
	if 7 < u(t-aQ) {
		R = t
		aR = aQ
		S = at
		goto q
	}
	*I(p.Add(a, v(u(l0))+16)) = t
	R = t
	aR = t
	S = at
	goto q
I:
	bV = bU
	goto J
K:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = aS
	au = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+8)) = au
	w = bW - au
	*I(p.Add(a, v(u(l1))+12)) = w
	*I(p.Add(a, v(u(l1))+4)) = d - w
	if 7 < u(w-aS) {
		T = w
		aT = aS
		U = au
		goto t
	}
	*I(p.Add(a, v(u(l1))+16)) = w
	T = w
	aT = w
	U = au
	goto t
L:
	bY = bX
	goto M
O:
	aV = W
	goto P
Q:
	b1 = aV - aU
	goto R
X:
	ci = 0
	goto Y
Z:
	aX = ck
	goto aa
ab:
	cn = aX
	goto ac
ad:
	aw = c - av
	goto ae
af:
	co = Q
	goto ag
aj:
	ct = cr
	goto ak
al:
	cx = Y
	goto am
an:
	cy = cx
	goto ao
ap:
	cC = cA
	goto aq
ar:
	cE = 2
	goto as
aw:
	cK = 0
	goto ax
ay:
	if a1 < 16 {
		goto b
	}
	a5 = cO
	cV = 0
aQ:
	a6 = 0
aR:
	cW = a5 + a6
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	if u(cX) < u(z) {
		goto aS
	}
	cY = cX - f
aT:
	*I(p.Add(a, u(cW))) = cY
	cZ = a6 + 4
	if cZ != 64 {
		a6 = cZ
		goto aR
	}
	c0 = cV + 1
	if c0 != cN {
		a5 = a5 + 64
		cV = c0
		goto aQ
	}
	goto b
aB:
	cR = 0
	goto aC
aD:
	cS = 1
	goto aE
aS:
	cY = 0
	goto aT
aH:
	c7 = 0
	goto aI
aK:
	dd = a9
	goto aL
aP:
	ez = *I(p.Add(a, v(u(l0))+28))
	eA = *I(p.Add(a, v(u(l0))+4))
	aK = c + -8 - eA
	if u(aK) <= u(ez) {
		goto aU
	}
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	bN = ez
aV:
	f0 = Fn65935(m, l0, eA+bN, c, aK, fZ, 0)
	a = m.M
	eB = f0 + bN
	if u(eB) < u(aK) {
		bN = eB
		goto aV
	}
aU:
	*I(p.Add(a, v(u(l0))+28)) = aK
	goto a
aO:
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if fB == 0 {
		goto aW
	}
	bp = *I(p.Add(a, v(u(l0))+4))
	g = c + -8 - bp
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	bq = ag + -2
	dG = i(3) << (uint(bq) % 32)
	H = *I(p.Add(a, v(u(l0))+28))
	if u(dG) < u(g) {
		goto aX
	}
	o = H
aY:
	br = 1
	fC = *I(p.Add(a, v(u(l0))+188))
	dH = br << (uint(fC) % 32)
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	bs = i(j(br<<(uint(fD)%32)) + j(i(-3)))
	ah = br << (uint(bq) % 32)
	dI = ah << 2
	h = *I(p.Add(a, v(u(l0))+92))
	fE = *I(p.Add(a, v(u(l0))+100))
	if u(g) <= u(H) {
		goto aZ
	}
	dJ = 2
	aN = base.I64_extend_i32_u(66 - ag)
	ai = H
	bt = h + (H<<(uint(dJ)%32) + dI - o<<(uint(dJ)%32))
a0:
	aj = bp + ai
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	switch fF + -5 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	case 3:
		goto a4
	default:
	}
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	K = i(u(fG*-1640531535) >> (uint(34-ag) % 32))
d:
	if u(ai) < u(o) {
		goto a5
	}
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(h+K<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = fH
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+K<<2)), 0, 4))) = ai
	dK = ai + 1
	if u(dK) < u(g) {
		ai = dK
		bt = bt + 4
		goto a0
	}
aZ:
	if u(dH) < u(g-H) {
		goto a6
	}
	bu = H
a7:
	dL = h + dI
	dM = 1
	if u(dM) < u(bs) {
		goto a8
	}
	bv = dM
a9:
	dN = 255
	if u(bv) < u(dN) {
		goto ba
	}
	bw = dN
bb:
	dO = 0
	bx = dO
	e = dO
bc:
	dP = h + bx<<2
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 4)))
	if u(o) <= u(dQ) {
		goto bd
	}
	N = 0
	O = e
c:
	*I(p.Add(a, u(dP))) = N
	d3 = bx + 1
	if d3 != ah {
		bx = d3
		e = O
		goto bc
	}
	d4 = -4
	aG = i(j(i(16)<<(uint(bq)%32))+j(h)) + -16
	bD = ah<<4 + h + d4
	d5 = ah
	bE = ah<<2 + h + d4
be:
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4))) = fJ
	d6 = -16
	d7 = d5 + -1
	if d7 != 0 {
		aG = aG + d6
		bD = bD + d6
		d5 = d7
		bE = bE + -4
		goto be
	}
	d8 = *I(p.Add(a, v(u(l0))+28))
	if u(g) <= u(d8) {
		goto bf
	}
	aO = base.I64_extend_i32_u(66 - ag)
	aH = d8
bg:
	ak = bp + aH
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	switch fK + -5 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	default:
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = i(u(fL*-1640531535) >> (uint(34-ag) % 32))
e:
	d9 = 4
	bF = h + al<<(uint(d9)%32)
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	*I(p.Add(a, u(bF))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(bF+d9)), 0, 8))) = gt
	ea = aH + 1
	if u(ea) < u(g) {
		aH = ea
		goto bg
	}
bf:
	*I(p.Add(a, v(u(l0))+28)) = g
	goto a
aN:
	aB = c + -8
	aC = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, v(u(l0))+28))
	bl = aC + bk
	dv = bl + 2
	dw = *I(p.Add(a, v(u(l0))+100))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	aD = *I(p.Add(a, v(u(l0))+92))
	if l7 != 1 {
		goto bl
	}
	if u(aB) < u(dv) {
		goto o
	}
	dy = *I(p.Add(a, v(u(l0))+188))
	dz = 56
	fv = *I(p.Add(a, v(u(l0))+192))
	aL = base.I64_extend_i32_u(dz - dy)
	ad = bl
	bm = bk << 8
bm:
	bn = bm
	ae = 0
bn:
	D = ad + ae
	switch dx + -5 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	case 3:
		goto br
	default:
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	E = i(u(fw*-1640531535) >> (uint(24-dy) % 32))
	aq = gi
f:
	bo = base.I32_wrap_i64(j(v(aq*-3523014627327384477) >> (uint(base.I64_extend_i32_u(dz-fv)) % 64)))
	if ae != 0 {
		goto bs
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dw+i(u(E)>>6)&67108860)), 0, 4))) = E&255 | (ad-aC)<<8
	dB = i(u(bo) >> 8)
bt:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+dB<<2)), 0, 4))) = bn + bo&255
bu:
	if l6 == 0 {
		goto bv
	}
	if u(ae) < 2 {
		bn = bn + 256
		ae = ae + 1
		goto bn
	}
bv:
	if u(ad+5) <= u(aB) {
		ad = ad + 3
		bm = bm + 768
		goto bm
	}
o:
	goto a
aM:
	ay = c + -6
	ba = *I(p.Add(a, v(u(l0))+4))
	fo = *I(p.Add(a, v(u(l0))+28))
	bb = ba + fo
	az = bb + 3
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	aA = *I(p.Add(a, v(u(l0))+92))
	if l7 != 1 {
		goto bw
	}
	if u(ay) <= u(az) {
		goto p
	}
	df = *I(p.Add(a, v(u(l0))+192))
	dg = 24 - df
	r = base.I64_extend_i32_u(56 - df)
	dh = de + -5
	bd = az
	be = bb
	bc = bd
	l = be
bx:
	switch dh {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	default:
	}
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = i(u(fp*-1640531535) >> (uint(dg) % 32))
g:
	di = l - ba
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(A)>>6)&67108860)), 0, 4))) = A&255 | di<<8
	if l6 == 0 {
		goto bC
	}
	bf = 1
	dj = 0
bD:
	Z = l + bf
	switch dh {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	default:
	}
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	C = i(u(fq*-1640531535) >> (uint(dg) % 32))
h:
	dk = aA + i(u(C)>>6)&67108860
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 4)))
	if fr != 0 {
		goto bI
	}
	*I(p.Add(a, u(dk))) = C&255 | (bf+di)<<8
bI:
	dl = 1
	if dj&dl == 0 {
		bf = 2
		dj = dl
		goto bD
	}
bC:
	dm = bc + 3
	if u(dm) < u(ay) {
		bd = dm
		be = bc
		bc = bd
		l = be
		goto bx
	}
p:
	goto a
bw:
	if u(ay) <= u(az) {
		goto p
	}
	dn = *I(p.Add(a, v(u(l0))+192))
	do = 32 - dn
	s = base.I64_extend_i32_u(64 - dn)
	dp = de + -5
	bh = az
	bi = bb
	bg = bh
	n = bi
bJ:
	switch dp {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	case 3:
		goto bN
	default:
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aa = i(u(fs*-1640531535) >> (uint(do) % 32))
i:
	dq = n - ba
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+aa<<2)), 0, 4))) = dq
	if l6 == 0 {
		goto bO
	}
	dr = 0
	bj = 1
bP:
	ab = n + bj
	switch dp {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		goto bS
	case 3:
		goto bT
	default:
	}
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = i(u(ft*-1640531535) >> (uint(do) % 32))
j:
	ds = aA + ac<<2
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4)))
	if fu != 0 {
		goto bU
	}
	*I(p.Add(a, u(ds))) = bj + dq
bU:
	dt = 1
	if dr&dt == 0 {
		dr = dt
		bj = 2
		goto bP
	}
bO:
	du = bg + 3
	if u(du) < u(ay) {
		bh = du
		bi = bg
		bg = bh
		n = bi
		goto bJ
	}
	goto p
bB:
	f5 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	A = base.I32_wrap_i64(j(v(f5*-3523014627327384477) >> (uint(r) % 64)))
	goto g
bA:
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	A = base.I32_wrap_i64(j(v(f4*-3523014627193167104) >> (uint(r) % 64)))
	goto g
bz:
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	A = base.I32_wrap_i64(j(v(f3*-3523014627193847808) >> (uint(r) % 64)))
	goto g
by:
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	A = base.I32_wrap_i64(j(v(f2*-3523014627271114752) >> (uint(r) % 64)))
	goto g
bH:
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	C = base.I32_wrap_i64(j(v(f9*-3523014627327384477) >> (uint(r) % 64)))
	goto h
bG:
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	C = base.I32_wrap_i64(j(v(f8*-3523014627193167104) >> (uint(r) % 64)))
	goto h
bF:
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	C = base.I32_wrap_i64(j(v(f7*-3523014627193847808) >> (uint(r) % 64)))
	goto h
bE:
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	C = base.I32_wrap_i64(j(v(f6*-3523014627271114752) >> (uint(r) % 64)))
	goto h
bN:
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aa = base.I32_wrap_i64(j(v(gd*-3523014627327384477) >> (uint(s) % 64)))
	goto i
bM:
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aa = base.I32_wrap_i64(j(v(gc*-3523014627193167104) >> (uint(s) % 64)))
	goto i
bL:
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aa = base.I32_wrap_i64(j(v(gb*-3523014627193847808) >> (uint(s) % 64)))
	goto i
bK:
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aa = base.I32_wrap_i64(j(v(ga*-3523014627271114752) >> (uint(s) % 64)))
	goto i
bT:
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = base.I32_wrap_i64(j(v(gh*-3523014627327384477) >> (uint(s) % 64)))
	goto j
bS:
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = base.I32_wrap_i64(j(v(gg*-3523014627193167104) >> (uint(s) % 64)))
	goto j
bR:
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = base.I32_wrap_i64(j(v(gf*-3523014627193847808) >> (uint(s) % 64)))
	goto j
bQ:
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = base.I32_wrap_i64(j(v(ge*-3523014627271114752) >> (uint(s) % 64)))
	goto j
bl:
	if u(aB) < u(dv) {
		goto o
	}
	dC = *I(p.Add(a, v(u(l0))+188))
	dD = 64
	fy = *I(p.Add(a, v(u(l0))+192))
	aM = base.I64_extend_i32_u(dD - dC)
	aE = bl
	aF = bk
bV:
	F = 0
bW:
	G = aC + aF + F
	switch dx + -5 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2:
		goto bZ
	case 3:
		goto b0
	default:
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	af = i(u(fz*-1640531535) >> (uint(32-dC) % 32))
	ar = gj
k:
	dE = base.I32_wrap_i64(j(v(ar*-3523014627327384477) >> (uint(base.I64_extend_i32_u(dD-fy)) % 64)))
	if F != 0 {
		goto b1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dw+af<<2)), 0, 4))) = aE - aC
b2:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+dE<<2)), 0, 4))) = aF + F
b3:
	if l6 == 0 {
		goto b4
	}
	if u(F) < 2 {
		F = F + 1
		goto bW
	}
b4:
	dF = 3
	if u(aE+5) <= u(aB) {
		aE = aE + dF
		aF = aF + dF
		goto bV
	}
	goto o
br:
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	E = base.I32_wrap_i64(j(v(eH*-3523014627327384477) >> (uint(aL) % 64)))
	aq = eH
	goto f
bq:
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	E = base.I32_wrap_i64(j(v(eG*-3523014627193167104) >> (uint(aL) % 64)))
	aq = eG
	goto f
bp:
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	E = base.I32_wrap_i64(j(v(eF*-3523014627193847808) >> (uint(aL) % 64)))
	aq = eF
	goto f
bo:
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	E = base.I32_wrap_i64(j(v(eE*-3523014627271114752) >> (uint(aL) % 64)))
	aq = eE
	goto f
bs:
	dA = i(u(bo) >> 8)
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(aD+dA<<2)), 0, 4)))
	if fx != 0 {
		goto bu
	}
	dB = dA
	goto bt
b0:
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	af = base.I32_wrap_i64(j(v(eL*-3523014627327384477) >> (uint(aM) % 64)))
	ar = eL
	goto k
bZ:
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	af = base.I32_wrap_i64(j(v(eK*-3523014627193167104) >> (uint(aM) % 64)))
	ar = eK
	goto k
bY:
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	af = base.I32_wrap_i64(j(v(eJ*-3523014627193847808) >> (uint(aM) % 64)))
	ar = eJ
	goto k
bX:
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	af = base.I32_wrap_i64(j(v(eI*-3523014627271114752) >> (uint(aM) % 64)))
	ar = eI
	goto k
b1:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aD+dE<<2)), 0, 4)))
	if fA != 0 {
		goto b3
	}
	goto b2
aW:
	fM = *I(p.Add(a, v(u(l3))+140))
	if fM != 1 {
		goto b5
	}
	fN = *I(p.Add(a, v(u(l3))+12))
	eb = i(1) << (uint(fN) % 32)
	if eb == 0 {
		goto b6
	}
	fO = *I(p.Add(a, v(u(l0))+40))
	base.MemoryFill(m, fO, i(0), eb)
b6:
	ec = *I(p.Add(a, v(u(l0))+28))
	ed = *I(p.Add(a, v(u(l0))+4))
	bG = c + -8 - ed
	if u(bG) <= u(ec) {
		goto b7
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	ef = 4
	if u(ef) < u(ee) {
		goto b8
	}
	bH = ef
b9:
	eg = 6
	if u(bH) < u(eg) {
		goto ca
	}
	bI = eg
cb:
	eh = i(j(i(-1)<<(uint(bI)%32)) ^ j(i(-1)))
	fP = *I(p.Add(a, v(u(l0))+40))
	fQ = *I(p.Add(a, v(u(l0))+92))
	ei = *I(p.Add(a, v(u(l0))+36))
	eM = base.I64_extend_i32_u(56 - ei)
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	ek = 6
	if u(ej) < u(ek) {
		goto cc
	}
	el = ek
cd:
	aI = ec
ce:
	bJ = ed + aI
	bO = *J(p.Add(a, v(u(l0))+80))
	switch el + -5 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	}
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	aJ = i(u(fR*-1640531535^base.I32_wrap_i64(bO)) >> (uint(24-ei) % 32))
w:
	em = i(u(aJ)>>8) << (uint(bI) % 32)
	bK = i(j(fP) + j(em))
	fS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	en = (fS + 63) & eh
	if en != 0 {
		goto ch
	}
	eo = eh
ci:
	bL = eo + en
	*B(p.Add(a, u(bK))) = b(bL)
	*B(p.Add(a, base.MemoryEA(m, v(u(bK+bL)), 0, 1))) = b(aJ)
	ep = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(fQ+em<<(uint(ep)%32)+bL<<(uint(ep)%32))), 0, 4))) = aI
	eq = aI + 1
	if u(eq) < u(bG) {
		aI = eq
		goto ce
	}
b7:
	*I(p.Add(a, v(u(l0))+28)) = bG
	goto a
aX:
	o = g - dG
	goto aY
a4:
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	K = base.I32_wrap_i64(j(v(gn*-3523014627327384477) >> (uint(aN) % 64)))
	goto d
a3:
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	K = base.I32_wrap_i64(j(v(gm*-3523014627193167104) >> (uint(aN) % 64)))
	goto d
a2:
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	K = base.I32_wrap_i64(j(v(gl*-3523014627193847808) >> (uint(aN) % 64)))
	goto d
a1:
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	K = base.I32_wrap_i64(j(v(gk*-3523014627271114752) >> (uint(aN) % 64)))
	goto d
a6:
	bu = g - dH
	goto a7
a8:
	bv = bs
	goto a9
ba:
	bw = bv
	goto bb
bd:
	dR = 0
	by = dQ
	bz = dR
	dS = dR
cj:
	dT = bz + 1
	dU = dS + base.B2i32(u(by) < u(bu))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(dL+(by-o)<<2)), 0, 4)))
	if u(bA) < u(o) {
		goto ck
	}
	if u(bz) < 2 {
		by = bA
		bz = dT
		dS = dU
		goto cj
	}
ck:
	dV = 0
	if dT != 3 {
		N = dV
		O = e
		goto c
	}
	if bs == 0 {
		N = dV
		O = e
		goto c
	}
	L = bA
	dW = bw * 255
	bB = fE + e<<2
	q = 0
	bC = dU
cl:
	if u(bu) <= u(L) {
		dY = bC
		goto cm
	}
	if L == 0 {
		goto x
	}
	dX = bC + 1
	if 3 < u(dX) {
		goto x
	}
	dY = dX
cm:
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4))) = L
	if u(o) <= u(L) {
		goto cn
	}
	dZ = 1
	N = e<<8 + q + dZ
	O = e + q + dZ
	goto c
x:
	if q != 0 {
		goto co
	}
	d2 = 0
cp:
	N = d2
	O = e + q
	goto c
cq:
	N = e<<8 - d0
	O = e + q + 1
	goto c
cn:
	d0 = dW + -256
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(dL+(L-o)<<2)), 0, 4)))
	d1 = q + 1
	if bw != d1 {
		L = fI
		dW = d0
		bB = bB + 4
		q = d1
		bC = dY
		goto cl
	}
	goto cq
co:
	d2 = e<<8 + q
	goto cp
bk:
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	al = base.I32_wrap_i64(j(v(gs*-3523014627327384477) >> (uint(aO) % 64)))
	goto e
bj:
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	al = base.I32_wrap_i64(j(v(gr*-3523014627193167104) >> (uint(aO) % 64)))
	goto e
bi:
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	al = base.I32_wrap_i64(j(v(gq*-3523014627193847808) >> (uint(aO) % 64)))
	goto e
bh:
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	al = base.I32_wrap_i64(j(v(gp*-3523014627271114752) >> (uint(aO) % 64)))
	goto e
b5:
	P = c + -8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	er = *I(p.Add(a, v(u(l0))+92))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	et = *I(p.Add(a, v(u(l0))+28))
	eu = *I(p.Add(a, v(u(l0))+4))
	bM = P - eu
	if u(bM) <= u(et) {
		goto cr
	}
	ev = -1
	fT = *I(p.Add(a, v(u(l0))+188))
	fU = *I(p.Add(a, v(u(l0))+100))
	aP = base.I64_extend_i32_u(64 - x)
	am = et
cs:
	an = eu + am
	switch es + -5 {
	case 0:
		goto ct
	case 1:
		goto cu
	case 2:
		goto cv
	case 3:
		goto cw
	default:
	}
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = i(u(fV*-1640531535) >> (uint(32-x) % 32))
l:
	ew = 2
	ex = er + ao<<(uint(ew)%32)
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fU+am&i(j(ev<<(uint(fT)%32))^j(ev))<<(uint(ew)%32))), 0, 4))) = fW
	*I(p.Add(a, u(ex))) = am
	ey = am + 1
	if u(ey) < u(bM) {
		am = ey
		goto cs
	}
cr:
	*I(p.Add(a, v(u(l0))+28)) = bM
	switch es + -5 {
	case 0:
		goto cx
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	default:
	}
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ap = i(u(fX*-1640531535) >> (uint(32-x) % 32))
m:
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(er+ap<<2)), 0, 4)))
	goto a
b8:
	bH = ee
	goto b9
ca:
	bI = bH
	goto cb
cc:
	el = ej
	goto cd
cg:
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	aJ = base.I32_wrap_i64(j(v(gv*-3523014627193847808^bO) >> (uint(eM) % 64)))
	goto w
cf:
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	aJ = base.I32_wrap_i64(j(v(gu*-3523014627271114752^bO) >> (uint(eM) % 64)))
	goto w
ch:
	eo = 0
	goto ci
cw:
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = base.I32_wrap_i64(j(v(gz*-3523014627327384477) >> (uint(aP) % 64)))
	goto l
cv:
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = base.I32_wrap_i64(j(v(gy*-3523014627193167104) >> (uint(aP) % 64)))
	goto l
cu:
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = base.I32_wrap_i64(j(v(gx*-3523014627193847808) >> (uint(aP) % 64)))
	goto l
ct:
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = base.I32_wrap_i64(j(v(gw*-3523014627271114752) >> (uint(aP) % 64)))
	goto l
cA:
	gD = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ap = base.I32_wrap_i64(j(v(gD*-3523014627327384477) >> (uint(base.I64_extend_i32_u(64-x)) % 64)))
	goto m
cz:
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ap = base.I32_wrap_i64(j(v(gC*-3523014627193167104) >> (uint(base.I64_extend_i32_u(64-x)) % 64)))
	goto m
cy:
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ap = base.I32_wrap_i64(j(v(gB*-3523014627193847808) >> (uint(base.I64_extend_i32_u(64-x)) % 64)))
	goto m
cx:
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ap = base.I32_wrap_i64(j(v(gA*-3523014627271114752) >> (uint(base.I64_extend_i32_u(64-x)) % 64)))
	goto m
}
func Fn66508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, C, aY, n, o, D, E, F, q, G, H, I, J, K, r i
	var c, aZ, L, a0, N, a1, O, a2, P, a3, Q, a4, R, a5, S, a6 i
	var T, a7, U, a8, V, a9, W, ba, X, bb, Y, bc, Z, bd, aa, be i
	var s, ab, ac, ad, g, h, t, d, w, ae, af, ag, bf, x, ah, ai i
	var j, aj, bg, ak, al, am, an, ao, b, ap, aq, ar, bh, as, bi, at i
	var bj, au, bk, av, bl, aw, bm, ax, bn, ay, bo, az, bp, aA, bq, aB i
	var br, aC, bs, aD, bt, aE, bu, aF, bv, aG, aH, bw, k, y, aI, l i
	var aJ, aK, aL, aM, z, aN, aO, aP, bx, A, aQ, aR, aS, aT, aU, by i
	var bz, aV, aW, aX i
	e = l0 & 65535
	f = i(u(l0) >> 16)
	C = 1
	if l2 != C {
		goto b
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	n = e + aY
	if 65520 < u(n) {
		goto c
	}
	o = n
d:
	D = o + f
	E = D << 16
	if 65520 < u(D) {
		goto e
	}
	F = E
f:
	return F | o
b:
	if l1 == 0 {
		aX = C
		goto g
	}
	if u(l2) < 16 {
		goto h
	}
	if u(l2) < 5552 {
		al = l1
		am = l2
		an = e
		ao = f
		goto a
	}
	q = l1
	G = l2
	H = e
	I = f
i:
	J = H
	K = I
	r = 0
j:
	c = q + r
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	L = J + aZ
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	N = L + a0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	O = N + a1
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	P = O + a2
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	Q = P + a3
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	R = Q + a4
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	S = R + a5
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))))
	T = S + a6
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	U = T + a7
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+9)), 0, 1))))
	V = U + a8
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+10)), 0, 1))))
	W = V + a9
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	X = W + ba
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	Y = X + bb
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 1))))
	Z = Y + bc
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	aa = Z + bd
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+15)), 0, 1))))
	s = aa + be
	ab = L + K + N + O + P + Q + R + S + T + U + V + W + X + Y + Z + aa + s
	ac = r + 16
	if ac != 5552 {
		J = s
		K = ab
		r = ac
		goto j
	}
	ad = 65521
	g = base.I32_rem_u_s(ab, ad)
	h = base.I32_rem_u_s(s, ad)
	t = q + 5552
	d = G + -5552
	if 5551 < u(d) {
		q = t
		G = d
		H = h
		I = g
		goto i
	}
	if d == 0 {
		aV = h
		aW = g
		goto k
	}
	if 15 < u(d) {
		al = t
		am = d
		an = h
		ao = g
		goto a
	}
	aJ = t
	aK = d
	aL = h
	aM = g
l:
	z = aJ
	aN = aK
	aO = aL
	aP = aM
m:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	A = aO + bx
	aQ = A + aP
	aR = aN + -1
	if aR != 0 {
		z = z + 1
		aN = aR
		aO = A
		aP = aQ
		goto m
	}
	aS = A
	aT = aQ
n:
	aU = 65521
	by = base.I32_rem_u_s(aT, aU)
	bz = base.I32_rem_u_s(aS, aU)
	aV = bz
	aW = by
k:
	aX = aW<<16 | aV
g:
	return aX
c:
	o = n + -65521
	goto d
e:
	F = E + 983040
	goto f
a:
	b = al
	ap = am
	aq = an
	ar = ao
o:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	as = aq + bh
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	at = as + bi
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	au = at + bj
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	av = au + bk
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	aw = av + bl
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	ax = aw + bm
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+6)), 0, 1))))
	ay = ax + bn
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+7)), 0, 1))))
	az = ay + bo
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 1))))
	aA = az + bp
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+9)), 0, 1))))
	aB = aA + bq
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+10)), 0, 1))))
	aC = aB + br
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
	aD = aC + bs
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 1))))
	aE = aD + bt
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+13)), 0, 1))))
	aF = aE + bu
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 1))))
	aG = aF + bv
	aH = 15
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+aH)), 0, 1))))
	k = aG + bw
	y = as + ar + at + au + av + aw + ax + ay + az + aA + aB + aC + aD + aE + aF + aG + k
	aI = b + 16
	l = ap + -16
	if u(aH) < u(l) {
		b = aI
		ap = l
		aq = k
		ar = y
		goto o
	}
	if l == 0 {
		aS = k
		aT = y
		goto n
	}
	aJ = aI
	aK = l
	aL = k
	aM = y
	goto l
h:
	if l2 == 0 {
		j = e
		aj = f
		goto p
	}
	w = l1
	ae = l2
	af = e
	ag = f
q:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	x = af + bf
	ah = x + ag
	ai = ae + -1
	if ai != 0 {
		w = w + 1
		ae = ai
		af = x
		ag = ah
		goto q
	}
	j = x
	aj = ah
p:
	bg = base.I32_rem_u_s(aj, i(65521))
	if 65520 < u(j) {
		goto r
	}
	ak = j
s:
	return bg<<16 | ak
r:
	ak = j + -65521
	goto s
}
