package p166

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p165"
	"sync/atomic"
	p "unsafe"
)

func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ar, e, as, at, au, j, D, av, E, F, k, aw, G, ax, H, J i
	var K, L, b, N, O, ay, az, l, aA, P, Q, aB, f, g, R, h i
	var S, T, U, n, o, q, V, W, X, Y, Z, r, aC, aD, d, aE i
	var aa, aF, aG, ab, aH, ac, aI, aJ, s, aK, ad, ae, af, aL, t, w i
	var x, ag, ah, ai, aj, ak, y, al, aM, aN, aO, aP, z, aQ, am, aR i
	var an, aS, A, ao, aT, aU, ap, aV, aW, aX, aY, aq, aZ, a0, a1, C i
	var a2, c i
	ar = m.G0
	e = ar - 16
	m.G0 = e
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 908, 4)))
	if as != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 522350, 1687, 261780)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = 0
	D = 110
	Fn863(m, l0, D, D, j, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = j
b:
	m.G0 = e + 16
	return c
j:
	E = e + 12
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(F) < 2 {
		H = 0
		goto k
	}
	k = *I(p.Add(a, u(l1)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	G = aw << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = G
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = F + -2
	*I(p.Add(a, u(l1))) = k + 2
	*I(p.Add(a, u(E))) = G | ax
	H = 1
k:
	if H == 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l1))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if J != K {
		goto c
	}
	if J == 0 {
		goto c
	}
	L = *I(p.Add(a, u(l1)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	N = K + -1
	*I(p.Add(a, v(u(l1))+4)) = N
	O = L + 1
	*I(p.Add(a, u(l1))) = O
	if N == b {
		goto l
	}
c:
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 522350, 1699, 261780)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 50, 110, l, l)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		c = l
		goto b
	}
a:
	return 0
l:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2184, 4)))
	if Q < P {
		goto m
	}
	aB = *I(p.Add(a, v(u(l0))+2180))
	f = Q
	g = aB
d:
	if f == 0 {
		goto e
	}
	R = f + -1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u(R) < u(h) {
		goto e
	}
	S = R - h
	T = g + 1
	U = T + h
	if h != b {
		f = S
		g = U
		goto d
	}
	n = 0
	if b == n {
		r = n
		goto f
	}
	o = O
	q = T
	V = b
n:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if W != X {
		goto o
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		o = o + Y
		q = q + Y
		V = Z
		goto n
	}
	r = n
f:
	if r != 0 {
		f = S
		g = U
		goto d
	}
	aC = *I(p.Add(a, v(u(l0))+892))
	Fn3734(m, aC, 522350, 1724)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = Fn3730(m, b, 522350, 1725)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+892)) = d
	if d != 0 {
		goto p
	}
	aa = 0
	*I(p.Add(a, v(u(l0))+896)) = aa
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 522350, 1728, 261780)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 0
	Fn863(m, l0, 80, 786691, ab, ab)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aa
	goto b
g:
	c = 1
	goto b
e:
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 522350, 1720, 261780)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	C = 0
	Fn863(m, l0, 50, 110, C, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = C
	goto b
m:
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 522350, 1705, 261780)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aq = 0
	Fn863(m, l0, 80, 786691, aq, aq)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = P
	goto b
o:
	r = W - X
	goto f
p:
	ac = *I(p.Add(a, v(u(l1))+4))
	if u(b) <= u(ac) {
		goto q
	}
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 522350, 1732, 261780)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 50, 110, s, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = s
	goto b
q:
	ad = *I(p.Add(a, u(l1)))
	if b == 0 {
		goto r
	}
	base.MemoryCopy(m, d, ad, b)
r:
	*I(p.Add(a, v(u(l1))+4)) = ac - b
	*I(p.Add(a, u(l1))) = ad + b
	*I(p.Add(a, v(u(l0))+896)) = b
	ae = *I(p.Add(a, v(u(l0))+1880))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 752, 4)))
	if af == 0 {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 756, 4)))
	if aL != b {
		goto t
	}
	t = 0
	if b == t {
		y = t
		goto h
	}
	w = af
	x = d
	ag = b
u:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ah != ai {
		goto v
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		w = w + aj
		x = x + aj
		ag = ak
		goto u
	}
	y = t
h:
	if y == 0 {
		goto w
	}
t:
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = al
	aM = *I(p.Add(a, v(u(l0))+936))
	if aM == al {
		goto i
	}
	goto g
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = 0
	am = 1
	aR = *I(p.Add(a, v(u(l0))+936))
	if aR != 0 {
		c = am
		goto b
	}
	an = Fn3750(m, d, b, 522350, 1753)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 752, 4))) = an
	if an != 0 {
		goto x
	}
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 756, 4))) = ao
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 522350, 1756, 261780)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ap = 0
	Fn863(m, l0, 80, 786691, ap, ap)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = ao
	goto b
i:
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 522350, 1750, 261780)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 80, 786691, z, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = z
	goto b
w:
	aN = *I(p.Add(a, v(u(l0))+936))
	if aN != 0 {
		goto g
	}
	goto i
v:
	y = ah - ai
	goto h
x:
	aW = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 756, 4))) = aW
	c = am
	goto b
}
func Fn3107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var O, b, r, P, Q, R, S, T, s, U, g, V, W, X, t, Y i
	var Z, c, aa, ab, w, ac, x, ad, ae, y, af, D, ag, ah, E, F i
	var ai, aj, z, ak, A, G, al, H, am, d, an, ao, e, h, ap, k i
	var l, aq, B, f, ar, K, as, at, au, av, L, aw, ax, ay, az, aA i
	var n, o, q, aB, aC, C i
	var aD, aE, aF, aG, aH, aI, N, aJ, aK j
	O = m.G0
	b = O - 256
	m.G0 = b
	r = Fn2817(m, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if Q != 16 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if R != 0 {
		goto g
	}
d:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 522263, 46, 38035)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 6, 114, s, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = s
e:
	m.G0 = b + 256
	return C
a:
	return 0
g:
	g = Fn1098(m, 9493424, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 522263, 52, 38035)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 114, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = t
	goto e
h:
	if l4 != 0 {
		goto i
	}
	c = 0
j:
	if u(c) < 17 {
		goto k
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 522263, 58, 38035)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 194, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = w
b:
	o = n
	q = 0
c:
	Fn2927(m, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn3104(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = o
	goto e
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if u(x) < 65 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 522263, 63, 38035)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 6, 130, y, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = y
	goto b
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	c = Z
	goto j
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if D != 0 {
		goto m
	}
	E = 1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = E
	F = *I(p.Add(a, u(g)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	z = 0
	if l1 == z {
		A = z
		goto f
	}
	if l2 != -1 {
		A = l2
		goto f
	}
	ak = Fn9478(m, l1)
	a = m.M
	A = ak
f:
	G = Fn2821(m, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if G < 1 {
		n = z
		goto b
	}
	H = Fn2934(m, l7, 1071636, l8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = Fn2926(m, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2939(m, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
	n = 0
	goto b
m:
	ag = Fn1024(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = ag
	goto n
o:
	*I(p.Add(a, v(u(b))+16)) = -1
	*I(p.Add(a, v(u(b))+12)) = A
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = 5
	*I(p.Add(a, u(b))) = 116464
	e = b + 192
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = ai
	*I(p.Add(a, v(u(e))+8)) = aj
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 84770
	h = b + 208
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = ap
	k = b + 200
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	*J(p.Add(a, v(u(b))+20)) = aE
	l = b + 192
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l))+8)) = b + 108
	*I(p.Add(a, v(u(l))+4)) = 1
	*I(p.Add(a, u(l))) = 227442
	aq = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aq
	aF = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = aF
	aG = *J(p.Add(a, v(u(b))+192))
	*J(p.Add(a, v(u(b))+40)) = aG
	B = 0
	f = b + 192
	if r == B {
		K = B
		goto p
	}
	ar = Fn9478(m, r)
	a = m.M
	K = ar
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = K
	*I(p.Add(a, v(u(f))+8)) = r
	*I(p.Add(a, v(u(f))+4)) = 4
	*I(p.Add(a, u(f))) = 66308
	as = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = as
	aH = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = aH
	aI = *J(p.Add(a, v(u(b))+192))
	*J(p.Add(a, v(u(b))+60)) = aI
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 8))) = N
	at = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = at
	aJ = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = aJ
	aK = *J(p.Add(a, v(u(b))+192))
	*J(p.Add(a, v(u(b))+80)) = aK
	au = Fn2931(m, d, b+192, G, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 1 {
		o = B
		q = d
		goto c
	}
	if x == 0 {
		goto q
	}
	base.MemoryCopy(m, b+128, b+192, x)
q:
	if c == 0 {
		goto r
	}
	base.MemoryCopy(m, b+112, b+192-c+16, c)
r:
	L = 0
	aw = Fn2723(m, l0, l4, L, b+128, b+112, l6)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		o = L
		q = d
		goto c
	}
	Fn3737(m, b+192, 64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn3737(m, b+128, 64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn3737(m, b+112, 16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 1
	q = d
	goto c
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var K, L, N, n, o, h, q, Q, ak, al, R, r, s, t, am, S i
	var an, ao, T, U, w, F, c, G, ap, j, V, aq, ar, W, X, as i
	var d, Y, at, au, Z, O, P, x, k, y, z, aa, ab, av, aw, A i
	var C, D, ax, ac, ad, ay, az, ae, E, e, H, J, aA, l, af, aB i
	var ag, ah, aC, f, ai, aj, aD, aE, g i
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 <= K {
		goto e
	}
	g = -1
a:
	*I(p.Add(a, u(l5))) = g
	return
e:
	if l6 == 0 {
		goto f
	}
	L = l0
	N = l1
	n = l2
	o = l1
	h = K
	q = l0
g:
	if h == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	Q = l4 + h
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	R = ak ^ al
	*B(p.Add(a, u(Q))) = b(R)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(R)
	r = 1
	L = L + r
	N = N + r
	n = n + -1
	o = o + r
	h = (h + r) & 15
	q = q + r
	goto g
h:
	g = c + d
	goto a
f:
	O = l0
	P = l1
	x = l2
	k = K
	y = l1
	z = l0
i:
	if k == 0 {
		goto d
	}
	if x == 0 {
		goto d
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ab = l4 + k
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	aw = aa ^ av
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aw)
	*B(p.Add(a, u(ab))) = b(aa)
	A = 1
	O = O + A
	P = P + A
	x = x + -1
	k = (k + A) & 15
	y = y + A
	z = z + A
	goto i
c:
	if (N|l4|L)&3 == 0 {
		goto j
	}
	s = 0
	t = h
k:
	if n == s {
		g = t
		goto a
	}
	if t != 0 {
		goto l
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
l:
	S = l4 + t
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+s)), 0, 1))))
	T = an ^ ao
	*B(p.Add(a, u(S))) = b(T)
	*B(p.Add(a, base.MemoryEA(m, v(u(o+s)), 0, 1))) = b(T)
	U = 1
	s = s + U
	t = (t + U) & 15
	goto k
j:
	w = n
	F = o
	c = h
	G = q
m:
	if u(w) < 16 {
		goto n
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	j = c
o:
	if 15 < u(j) {
		goto p
	}
	V = l4 + j
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G+j)), 0, 4)))
	W = aq ^ ar
	*I(p.Add(a, u(V))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(F+j)), 0, 4))) = W
	j = j + 4
	goto o
b:
	return
n:
	if w == 0 {
		g = c
		goto a
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = 0
q:
	if w == d {
		goto h
	}
	Y = l4 + c + d
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+c+d)), 0, 1))))
	Z = at ^ au
	*B(p.Add(a, u(Y))) = b(Z)
	*B(p.Add(a, base.MemoryEA(m, v(u(F+c+d)), 0, 1))) = b(Z)
	d = d + 1
	goto q
p:
	X = 16
	w = w + -16
	F = F + X
	c = 0
	G = G + X
	goto m
d:
	if (P|l4|O)&3 == 0 {
		goto r
	}
	C = 0
	D = k
s:
	if x == C {
		g = D
		goto a
	}
	if D != 0 {
		goto t
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
t:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+C)), 0, 1))))
	ad = l4 + D
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	az = ac ^ ay
	*B(p.Add(a, base.MemoryEA(m, v(u(y+C)), 0, 1))) = b(az)
	*B(p.Add(a, u(ad))) = b(ac)
	ae = 1
	C = C + ae
	D = (D + ae) & 15
	goto s
r:
	E = x
	e = k
	H = y
	J = z
u:
	if u(E) < 16 {
		goto v
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	l = e
w:
	if 15 < u(l) {
		goto x
	}
	af = l4 + l
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(J+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+l)), 0, 4))) = aB ^ ag
	*I(p.Add(a, u(af))) = ag
	l = l + 4
	goto w
v:
	if E == 0 {
		g = e
		goto a
	}
	m.T0[l7].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	f = 0
y:
	if E == f {
		goto z
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+e+f)), 0, 1))))
	aj = l4 + e + f
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	aE = ai ^ aD
	*B(p.Add(a, base.MemoryEA(m, v(u(H+e+f)), 0, 1))) = b(aE)
	*B(p.Add(a, u(aj))) = b(ai)
	f = f + 1
	goto y
x:
	ah = 16
	E = E + -16
	e = 0
	H = H + ah
	J = J + ah
	goto u
z:
	g = e + f
	goto a
}
func Fn5460(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, B, O, P, Q, c, R, C, g, S, T, D, U, E, V i
	var W, X, Y, Z, F, e, aa, G, d, ab, r, H, ac, h, s, ad i
	var ae, af, l, f, ag, ah, ai, t, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, w, aw, ax, ay, az, aA, aB, x, aC, n, o i
	var aD, k, aE, aF, aG, K, aH, aI, L, aJ, y, q, aK, aL, aM, aN i
	var aO, j, aP, z, aQ, aR, aS, aT, aU, A i
	_ = aT
	N = m.G0
	b = N - 16
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if B != 0 {
		A = B
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	P = Fn9564(m, O)
	a = m.M
	if P == 0 {
		goto m
	}
	A = 0
g:
	m.G0 = b + 16
	return A
m:
	Q = *I(p.Add(a, v(u(l0))+156))
	if Q != 0 {
		goto d
	}
	c = Fn3730(m, 20, 529769, 94)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*J(p.Add(a, v(u(c))+8)) = -1
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(l0))+156)) = c
	C = 0
	g = Fn5375(m, l0, 401, b+12, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if T == -1 {
		goto h
	}
	j = C
b:
	aP = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aP | 2048
	z = j
i:
	Fn5196(m, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn1151(m, z)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	aS = *I(p.Add(a, v(u(l0))+204))
	aT = Fn9562(m, aS)
	a = m.M
	aU = *I(p.Add(a, v(u(l0))+156))
	A = aU
	goto g
a:
	return 0
c:
	j = 0
	goto b
h:
	F = 0
	e = Fn5375(m, l0, 89, b+12, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e != 0 {
		goto o
	}
	if G != -1 {
		goto c
	}
p:
	Fn5196(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D != 0 {
		goto q
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if U == 0 {
		goto c
	}
q:
	E = 0
	V = Fn5461(m, c+12, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		j = E
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Y = Fn5461(m, c+16, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		j = E
		goto b
	}
	goto h
o:
	d = *I(p.Add(a, v(u(l0))+156))
	if e != 0 {
		goto r
	}
	r = -1
s:
	if 1 <= r {
		goto t
	}
	n = F
	o = 0
e:
	Fn5456(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = o
j:
	Fn4796(m, e, 1430)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 < k {
		goto u
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn4796(m, aF, 1642)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, v(u(b))+12)) = k
	goto p
t:
	H = Fn4783(m, 1643)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = H
	if H == 0 {
		goto v
	}
	h = 0
w:
	if r == h {
		goto x
	}
	s = 0
	if e == s {
		l = s
		goto f
	}
	if h < 0 {
		l = s
		goto f
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ad <= h {
		l = 0
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+h<<2)), 0, 4)))
	l = af
f:
	f = Fn5457(m, l, 0, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if f != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 529769, 45, 376600)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 34, 524299, t, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = t
	goto j
r:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = ab
	goto s
v:
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 529769, 38, 376600)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 34, 524303, x, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = x
	goto j
k:
	h = h + 1
	goto w
l:
	az = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = az | 2048
	n = f
	o = -1
	goto e
x:
	ax = *I(p.Add(a, v(u(d))+4))
	Fn4800(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	o = 1
	goto e
y:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	al = Fn4149(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 746 {
		goto z
	}
	an = *I(p.Add(a, u(d)))
	if an != 0 {
		goto l
	}
	*I(p.Add(a, u(d))) = f
	goto k
z:
	ao = *I(p.Add(a, v(u(d))+4))
	ap = Fn4789(m, ao, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if -1 < ap {
		goto l
	}
	ar = *I(p.Add(a, v(u(d))+4))
	as = Fn4792(m, ar, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 529769, 61, 376600)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 34, 524303, w, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = f
	o = w
	goto e
u:
	*I(p.Add(a, v(u(b))+12)) = k
	K = Fn5375(m, l0, 747, b+12, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if K != 0 {
		goto A
	}
	aI = *I(p.Add(a, v(u(b))+12))
	if aI != -1 {
		goto c
	}
B:
	y = 0
	q = Fn5375(m, l0, 748, b+12, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if q != 0 {
		goto C
	}
	aL = *I(p.Add(a, v(u(b))+12))
	if aL != -1 {
		j = y
		goto b
	}
	z = y
	goto i
A:
	L = Fn5458(m, l0, K)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = L
	if L < 1 {
		goto c
	}
	goto B
C:
	aM = Fn5461(m, c+8, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		z = q
		goto i
	}
	j = q
	goto b
}
func Fn8813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, e, E, F, G, f, g, aC, aD, K, L, aE, h, N, aF, aG i
	var aH, O, P, Q, R, S, k, l, aI, T, U, V, W, aJ, c, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, X, n, Y, Z, aa, ab, o i
	var q, aU, ac, ad, ae, af, aV, aW, ag, r, ah, ai, aj, s, t, aX i
	var aY, ak, al, am, aZ, a0, a1, a2, an, w, ao, ap, aq, x, y, a3 i
	var a4, ar, as, a5, d, a6, a7, a8, a9, ba, bb, bc, at, z, au, av i
	var aw, ax, A, C, bd, ay, az, aA, aB, be, bf i
	var bg j
	_ = aZ
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(e+1) <= u(E) {
		K = D
		L = e
		goto d
	}
	F = E << 1
	G = e + 993
	if u(G) < u(F) {
		goto e
	}
	f = G
f:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, D, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(l1))+4))
	K = g
	L = aD
d:
	aE = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 1))) = b(aE)
	h = *I(p.Add(a, v(u(l1))+4))
	N = h + 1
	*I(p.Add(a, v(u(l1))+4)) = N
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if aF != 0 {
		goto g
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aG == 0 {
		goto h
	}
g:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = aH + 1
	O = *I(p.Add(a, u(l1)))
	P = h + 2
	Q = *I(p.Add(a, v(u(l1))+8))
	if u(P) <= u(Q) {
		U = O
		V = N
		W = P
		goto i
	}
	R = Q << 1
	S = h + 994
	if u(S) < u(R) {
		goto j
	}
	k = S
k:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, O, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	U = l
	V = T
	W = T + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = W
	aJ = 123
	*B(p.Add(a, base.MemoryEA(m, v(u(U+V)), 0, 1))) = b(aJ)
h:
	c = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	m.T0[aL].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if aN&192 == 64 {
		goto l
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	m.T0[aP].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	aR = i(*B(p.Add(a, v(u(l0))+12)))
	if aR != 0 {
		goto m
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aS == 0 {
		goto c
	}
m:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = aT + -1
	X = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	Y = n + 1
	Z = *I(p.Add(a, v(u(l1))+8))
	if u(Y) <= u(Z) {
		ad = X
		ae = n
		af = Y
		goto n
	}
	aa = Z << 1
	ab = n + 993
	if u(ab) < u(aa) {
		goto o
	}
	o = ab
p:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, X, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(l1))+4))
	ad = q
	ae = ac
	af = ac + 1
n:
	*I(p.Add(a, v(u(l1))+4)) = af
	aV = 125
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+ae)), 0, 1))) = b(aV)
	aW = i(*B(p.Add(a, v(u(l0))+12)))
	if aW != 1 {
		goto q
	}
	ag = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, v(u(l1))+4))
	ah = *I(p.Add(a, v(u(l1))+8))
	if u(r+9) <= u(ah) {
		ak = ag
		al = r
		goto r
	}
	ai = ah << 1
	aj = r + 1001
	if u(aj) < u(ai) {
		goto s
	}
	s = aj
t:
	*I(p.Add(a, v(u(l1))+8)) = s
	t = Fn9061(m, ag, s)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = t
	if t == 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(l1))+4))
	ak = t
	al = aY
r:
	am = ak + al
	aZ = 0
	bg = *J(p.Add(a, base.MemoryEA(m, 0, 70873, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = bg
	a0 = i(*B(p.Add(a, base.MemoryEA(m, 0, 70881, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(am+8)), 0, 1))) = b(a0)
	a1 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = a1 + 9
q:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if a2 == 0 {
		goto c
	}
	an = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, v(u(l1))+4))
	ao = *I(p.Add(a, v(u(l1))+8))
	if u(w+4) <= u(ao) {
		ar = an
		as = w
		goto u
	}
	ap = ao << 1
	aq = w + 996
	if u(aq) < u(ap) {
		goto v
	}
	x = aq
w:
	*I(p.Add(a, v(u(l1))+8)) = x
	y = Fn9061(m, an, x)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = y
	if y == 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(l1))+4))
	ar = y
	as = a4
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 4))) = 540945696
	a5 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = a5 + 4
	d = *I(p.Add(a, v(u(l0))+16))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 16, 4)))
	m.T0[a7].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if a9&192 == 64 {
		goto c
	}
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	m.T0[bb].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	at = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, v(u(l1))+4))
	au = z + 1
	av = *I(p.Add(a, v(u(l1))+8))
	if u(au) <= u(av) {
		az = at
		aA = z
		aB = au
		goto x
	}
	aw = av << 1
	ax = z + 993
	if u(ax) < u(aw) {
		goto y
	}
	A = ax
z:
	*I(p.Add(a, v(u(l1))+8)) = A
	C = Fn9061(m, at, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = C
	if C == 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(l1))+4))
	az = C
	aA = ay
	aB = ay + 1
x:
	*I(p.Add(a, v(u(l1))+4)) = aB
	be = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(az+aA)), 0, 1))) = b(be)
	return
b:
	Fn9185(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = F
	goto f
a:
	return
j:
	k = R
	goto k
o:
	o = aa
	goto p
s:
	s = ai
	goto t
v:
	x = ap
	goto w
y:
	A = aw
	goto z
}
func Fn9324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ad, c, ae, N, af, O, ag, q, ah, P, ai, k, r, aj, ak, al i
	var f, am, an, ao, Q, ap, aq, s, R, l, t, S, T, ar, U, g i
	var as, at, au, av, e, w, x, y, z, A, C, n, aw, D, ax, V i
	var ay, az, aA, aB, aC, aD, aE, W, E, X, Y, aF, F, aG, G, aH i
	var H, aI, K, aJ, Z, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, d i
	var aU, aV, aa, o, ab, aW, aX, L, aY, ac i
	var h j
	_, _ = am, aU
	ad = m.G0
	c = ad - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	ae = 1
	N = c + 76
	af = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(af+376)), 0, 4)))
	if N == 0 {
		goto j
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ag
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 36, 1))) = b(ae)
	q = Fn9385(m, 441293, 441148)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
f:
	P = Fn9327(m, q, l2, l3, l4, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if P != 0 {
		f = P
		goto c
	}
	k = 0
	r = *I(p.Add(a, u(l5)))
	if r == k {
		f = k
		goto c
	}
	if l0 == 0 {
		goto l
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = Fn9471(m, l0, aj)
	a = m.M
	if ak != 0 {
		goto f
	}
	f = k
c:
	am = Fn9373(m, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, u(l5)))
	if ao != 0 {
		o = f
		goto d
	}
	switch f + -44 {
	case 0, 10:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto m
	default:
	}
	if f == 0 {
		goto g
	}
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if 2 < u(Q) {
		goto n
	}
	ap = m.G1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 36, 1))) = b(Q)
n:
	L = f
o:
	aY = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aY+28)), 0, 4))) = L
	ac = L
p:
	m.G0 = c + 80
	return ac
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if 2 < u(ab) {
		goto q
	}
	aW = m.G1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 1))) = b(ab)
q:
	if o == 0 {
		ac = 0
		goto p
	}
	L = o
	goto o
h:
	o = aa
	goto d
a:
	aU = Fn9373(m, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aa = d
	goto h
r:
	aS = m.G1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 4)))
	d = aT
	goto a
k:
	aQ = m.G1
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+28)), 0, 4)))
	o = aR
	goto d
b:
	return 0
s:
	f = k
	goto c
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if al != l1 {
		goto f
	}
	goto s
g:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = s
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	*J(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, v(u(c))+23)) = s
	*J(p.Add(a, v(u(c))+16)) = h
	if l0 != 0 {
		U = l0
		goto t
	}
	R = c + 26
	l = l1
u:
	t = R + -1
	S = 10
	T = base.I32_div_u_s(l, S)
	ar = l - T*S | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ar)
	if 9 < u(l) {
		R = t
		l = T
		goto u
	}
	U = t
t:
	*I(p.Add(a, v(u(c))+12)) = 0
	g = Fn9329(m, base.B2i32(l0 == s), U, c+32, 36, c+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if g == 0 {
		at = m.G1
		au = *I(p.Add(a, base.MemoryEA(m, v(u(at+28)), 0, 4)))
		aa = au
		goto h
	}
	av = *I(p.Add(a, v(u(c))+36))
	if av == 0 {
		d = 0
		goto a
	}
	e = 29
	w = *I(p.Add(a, v(u(c))+40))
	if w == 0 {
		d = e
		goto a
	}
	x = *I(p.Add(a, v(u(c))+44))
	if x == 0 {
		d = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if y == 0 {
		d = e
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if z == 0 {
		d = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if A == 0 {
		d = e
		goto a
	}
	if !(u(x|w|y|z|A) <= 536870910) {
		d = 48
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = x + w + y + z + A
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(aw) < u(n) {
		goto v
	}
	if C != 0 {
		V = C
		goto w
	}
v:
	D = Fn9061(m, C, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if D == 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = n
	*I(p.Add(a, u(l3))) = D
	V = D
w:
	ay = Fn9393(m, V, n, 1, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto x
	}
	aA = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+28)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if -1 < aC {
		goto y
	}
	aD = *I(p.Add(a, u(g)))
	E = aD
i:
	if i(u(E)>>5)&1 != 0 {
		goto z
	}
	X = 29
A:
	d = X
	goto a
x:
	Y = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = Y
	aF = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = aF
	F = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = F
	aG = *I(p.Add(a, v(u(c))+40))
	G = F + aG
	*I(p.Add(a, v(u(l2))+4)) = G
	aH = *I(p.Add(a, v(u(c))+44))
	H = G + aH
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = H
	aI = *I(p.Add(a, v(u(c))+56))
	K = H + aI
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = K
	aJ = *I(p.Add(a, v(u(c))+60))
	Z = K + aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = Z
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-1)), 0, 1))))
	if aK != 0 {
		d = e
		goto a
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+-1)), 0, 1))))
	if aL != 0 {
		d = e
		goto a
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+-1)), 0, 1))))
	if aM != 0 {
		d = e
		goto a
	}
	aN = *I(p.Add(a, v(u(c))+64))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+aN+-1)), 0, 1))))
	if aO != 0 {
		d = e
		goto a
	}
	if l0 == 0 {
		goto B
	}
	aP = Fn9471(m, l0, F)
	a = m.M
	if aP == 0 {
		goto e
	}
	d = e
	goto a
y:
	aE = Fn9369(m, g)
	a = m.M
	W = *I(p.Add(a, u(g)))
	if aE == 0 {
		E = W
		goto i
	}
	Fn9370(m, g)
	a = m.M
	E = W
	goto i
z:
	X = aB
	goto A
e:
	*I(p.Add(a, u(l5))) = l2
	d = f
	goto a
B:
	if l1 != Y {
		d = e
		goto a
	}
	goto e
	goto e
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var av, c, l, x, Z, aw, g, ax, ay, aa, az, ab, aA, aB, aC, aD i
	var y, ac, J, ad, K, L, n, z, ae, af, ag, d, h, A, e, o i
	var k, ah, aE, f, aF, aG, aH, ai, aI, aJ, aK, aL, B, aj, ak, al i
	var N, q, O, C, P, am, Q, an, R, S, T, r, s, t, U, V i
	var D, ao, E, ap, aq, b, aM, aN, w, ar, W, as, X, Y, F, at i
	var aO, au, G, H, aP i
	_ = aM
	av = m.G0
	c = av - 496
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	x = *I(p.Add(a, u(l3)))
	if x != 1 {
		goto l
	}
	if l == 0 {
		goto e
	}
l:
	Z = l6 + l4<<2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	g = l0 - aw
	ax = m.T0[l2].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 1 {
		goto e
	}
	aa = 0 - l1
	if l5 != 0 {
		goto f
	}
	if l4 < 2 {
		goto f
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-8)), 0, 4)))
	ab = l0 + aa
	aA = m.T0[l2].(func(*base.Module, i, i) i)(m, ab, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if -1 < aA {
		goto b
	}
	aC = m.T0[l2].(func(*base.Module, i, i) i)(m, ab-az, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if -1 < aC {
		goto b
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	y = base.I32_ctz(x + -1)
	if y == 0 {
		goto m
	}
	if 31 < u(y) {
		J = 32
		goto g
	}
	K = y
	L = x
	n = y
	z = l
h:
	ae = K + l4
	af = i(u(z) >> (uint(n) % 32))
	ag = i(j(z<<(uint(32-n)%32)) | j(i(u(L)>>(uint(n)%32))))
	if ag != 1 {
		goto n
	}
	if af == 0 {
		goto o
	}
n:
	d = ae
	h = af
	A = c | 8
	e = g
	o = ag
	k = 2
i:
	ah = l6 + d<<2
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	f = e - aE
	aF = m.T0[l2].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 1 <= aF {
		goto p
	}
	r = d
	s = e
	t = k
c:
	if u(t) < 2 {
		G = r
		H = s
		goto d
	}
	U = r
	V = s
	D = t
q:
	ao = c + D<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = c + 240
	if l1 == 0 {
		G = U
		H = V
		goto d
	}
	E = l1
r:
	ap = *I(p.Add(a, u(c)))
	aq = 256
	if u(E) < u(aq) {
		goto s
	}
	b = aq
t:
	aM = base.B2i32(b == 0)
	if b == 0 {
		goto u
	}
	aN = *I(p.Add(a, u(ao)))
	base.MemoryCopy(m, aN, ap, b)
u:
	w = c
	ar = D & -2
	W = ap
v:
	as = w + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if b == 0 {
		goto w
	}
	base.MemoryCopy(m, W, X, b)
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = W + b
	Y = w + 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if b == 0 {
		goto x
	}
	base.MemoryCopy(m, X, F, b)
x:
	*I(p.Add(a, u(as))) = X + b
	at = ar + -2
	if at != 0 {
		w = Y
		ar = at
		W = F
		goto v
	}
	if D&1 == 0 {
		goto y
	}
	if b == 0 {
		goto z
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4)))
	base.MemoryCopy(m, F, aO, b)
z:
	*I(p.Add(a, u(Y))) = F + b
y:
	au = E - b
	if au != 0 {
		E = au
		goto r
	}
	G = U
	H = V
d:
	Fn9452(m, H, l1, l2, G, l6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
A:
	m.G0 = c + 496
	return
B:
	ad = 0
	K = ad
	L = x
	n = ad
	z = l
	goto h
b:
	G = l4
	H = l0
	goto d
e:
	if l5 != 0 {
		goto A
	}
	goto b
a:
	return
g:
	K = J
	L = l
	n = J + -32
	z = 0
	goto h
m:
	ac = base.I32_ctz(l)
	if ac == 0 {
		goto B
	}
	J = ac + 32
	goto g
o:
	U = ae
	V = g
	D = 2
	goto q
C:
	r = R
	s = f
	t = Q
	goto c
p:
	if d < 2 {
		goto j
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-8)), 0, 4)))
	ai = e + aa
	aI = m.T0[l2].(func(*base.Module, i, i) i)(m, ai, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= -1 {
		goto D
	}
	r = d
	s = e
	t = k
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = f
	B = base.I32_ctz(o + -1)
	if B != 0 {
		goto E
	}
	aj = base.I32_ctz(h)
	if aj == 0 {
		goto F
	}
	N = aj + 32
G:
	q = N + -32
	O = h
	C = 0
	P = N
k:
	am = 1
	Q = k + am
	an = A + 4
	R = P + d
	S = i(u(C) >> (uint(q) % 32))
	T = i(j(i(u(O)>>(uint(q)%32))) | j(C<<(uint(32-q)%32)))
	if T != am {
		d = R
		h = S
		A = an
		e = f
		o = T
		k = Q
		goto i
	}
	if S != 0 {
		d = R
		h = S
		A = an
		e = f
		o = T
		k = Q
		goto i
	}
	goto C
D:
	aK = m.T0[l2].(func(*base.Module, i, i) i)(m, ai-aH, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= -1 {
		goto j
	}
	r = d
	s = e
	t = k
	goto c
E:
	al = 32
	if u(al) <= u(B) {
		N = al
		goto G
	}
	q = B
	O = o
	C = h
	P = B
	goto k
F:
	ak = 0
	q = ak
	O = o
	C = h
	P = ak
	goto k
s:
	b = E
	goto t
}
func Fn9675(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	_, _, _ = e, g, h
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17697828, 4)))
	e = Fn9288(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, k[0]))
	h = *I(p.Add(a, k[1]))
	m.G0 = b + 48
	return
}
func Fn9843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, c, V, W, s, X, Y, Z, aa, t, ab, ac, w, x, h, y i
	var z, ad, k, ae, A, C, D, af, E, ag, ah, ai, aj, ak, g, F i
	var G, al, am, an, l, ao, K, ap, aq, n, ar, as, at, au, av, aw i
	var L, ax, ay, az, N, aA, aB, aC, aD, aE, O, aF, aG, o, aH, aI i
	var P, aJ, aK, e, aL, aM, aN, aO, aP, d, Q, aQ, aR, aS, aT, aU i
	var q, aV, aW, aX, aY, aZ, R, a0, a1, a2, a3, r, a4, a5, S, f i
	var a6, a7, a8, a9, T, ba, bb, bc, bd, be j
	U = m.G0
	c = U - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	s = l0 + 224
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 664, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 1
	ab = Fn13022(m, s, Z, V, W, 7, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+128))
	if w != 0 {
		goto f
	}
	G = 0
g:
	al = *I(p.Add(a, v(u(l0))+116))
	am = Fn12049(m, G, al, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+116))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 88, 4))) = K
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 88, 4))) = K
	aq = *I(p.Add(a, v(u(l0))+128))
	if u(aq) < 3 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4))) = 0
	ar = *I(p.Add(a, u(n)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 188, 4)))
	a6 = m.T0[as].(func(*base.Module, i) j)(m, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if a6&-2305843009213693953 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 924724
	Fn52178(m, 1210, 0, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	f = 1
d:
	m.G0 = c + 48
	return f
b:
	f = 0
	goto d
i:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 8)))
	be = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(r))+104)) = bd & (be ^ -1)
	goto b
j:
	S = *I(p.Add(a, v(u(d))+24))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 104, 8)))
	bc = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(S))+104)) = bb & (bc ^ -1)
	goto b
k:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	if aY != 0 {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	R = *I(p.Add(a, u(q)))
	a0 = *I(p.Add(a, v(u(q))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	a2 = Fn65627(m, aZ, R, R+a0, a1, 37, c+44)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(d))+24))
	if a2 == 0 {
		goto i
	}
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))))
	Fn28207(m, r, d, a4, c+16)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto b
	}
a:
	return 0
f:
	x = 0
	h = x
	y = x
	z = w
l:
	ad = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ad+h)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))))
	if ae != 243 {
		g = z
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 4
	A = 0
	*I(p.Add(a, v(u(c))+24)) = A
	*B(p.Add(a, v(u(c))+20)) = b(A)
	*I(p.Add(a, v(u(c))+16)) = 15
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = C
	D = 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if af&4096 != 0 {
		goto n
	}
	E = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = E
	ag = *I(p.Add(a, u(k)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 56, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i) i)(m, k, l1, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		f = D
		goto d
	}
	ak = *I(p.Add(a, v(u(l0))+128))
	g = ak
m:
	F = y + 1
	if u(F) < u(g) {
		h = h + 4
		y = F
		z = g
		goto l
	}
	G = g
	goto g
n:
	E = D
	goto o
c:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 289, 1))) = b(N)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1022, 1))))
	if aB&2 != 0 {
		goto b
	}
	aC = Fn9844(m, l0, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		f = N
		goto d
	}
	aE = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 280, 4)))
	o = m.T0[aG].(func(*base.Module, i) i)(m, O)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 280, 4)))
	e = m.T0[aK].(func(*base.Module, i) i)(m, P)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 116, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 1 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Q == 0 {
		goto b
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 8)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	T = a8 & a9
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = T
	if T == 0 {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 188, 4)))
	ba = m.T0[aR].(func(*base.Module, i) j)(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ba != 0 {
		goto j
	}
	aT = *I(p.Add(a, u(e)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 144, 4)))
	q = m.T0[aU].(func(*base.Module, i, i) i)(m, e, l0+256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 72, 4)))
	if aX != 3 {
		goto k
	}
	goto e
h:
	av = *I(p.Add(a, v(u(l0))+128))
	if u(av) < 3 {
		goto c
	}
	aw = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 188, 4)))
	a7 = m.T0[ay].(func(*base.Module, i) j)(m, L)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if a7 != 0 {
		f = 0
		goto d
	}
	goto c
	goto c
}
func Fn12303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, X, Y, o, Z, q, aa, r, s, t, ab, w, x, ac, y, ad i
	var z, ae, A, af, C, D, E, ag, ah, ai, F, aj, G, ak, H, al i
	var K, am, L, an, N, ao, O, ap, f, aq, P, ar, g, as, Q, R i
	var at, h, d, c, k, l, e i
	var au, S, av, T, aw, V, ax, W, ay, az, aA, aB, aC, aD, aE j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto g
	case 1, 2, 3, 8, 9:
		goto l
	case 4, 5:
		goto m
	case 6, 15:
		goto h
	case 7, 12, 17, 18:
		goto n
	case 10, 14:
		goto o
	case 11, 19:
		goto p
	case 13:
		goto q
	case 16:
		goto r
	default:
	}
	switch n + -245 {
	case 0:
		goto s
	case 1:
		goto g
	case 2, 3, 8, 9:
		goto h
	case 4, 5, 6, 7:
		goto t
	case 10:
		goto u
	default:
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	c = X
a:
	k = 2
	*I(p.Add(a, v(u(l0))+48)) = k
	switch c {
	case 0:
		goto i
	case 1, 2, 3, 8, 9, 13, 16:
		l = k
		goto j
	case 4, 5:
		goto v
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto k
	default:
	}
	switch c + -244 {
	case 0:
		l = k
		goto j
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	case 2:
		goto i
	default:
	}
	l = -1
j:
	e = l
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = e
	return 0
d:
	*B(p.Add(a, v(u(l0))+98)) = b(d)
	c = d
	goto a
c:
	d = 15
	goto d
f:
	d = 250
	goto d
b:
	d = 251
	goto d
p:
	as = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(as)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = Q
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aE
	R = 15
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 4)))
	h = at * R
	*I(p.Add(a, v(u(l0))+80)) = h
	if u(h) <= 65535 {
		d = R
		goto d
	}
	if u(h) <= 16777215 {
		goto f
	}
	goto b
o:
	aq = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(aq)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = P
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aD
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	g = ar * 10
	*I(p.Add(a, v(u(l0))+80)) = g
	if u(g) <= 65535 {
		goto c
	}
	if u(g) <= 16777215 {
		goto f
	}
	goto b
n:
	ao = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ao)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = O
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aC
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 88, 4)))
	f = ap * 26
	*I(p.Add(a, v(u(l0))+80)) = f
	if u(f) <= 65535 {
		goto c
	}
	if 16777215 < u(f) {
		goto b
	}
	goto f
t:
	am = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(am)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = L
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aB
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 88, 4)))
	N = an << 24
	*I(p.Add(a, v(u(l0))+80)) = N
	if N == 0 {
		goto c
	}
	goto b
s:
	ak = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ak)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = H
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aA
	al = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 88, 4)))
	K = al << 24
	*I(p.Add(a, v(u(l0))+80)) = K
	if K == 0 {
		goto c
	}
	goto b
u:
	ai = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ai)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = F
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = az
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	G = aj << 24
	*I(p.Add(a, v(u(l0))+80)) = G
	if G != 0 {
		goto b
	}
	goto c
h:
	af = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(af)
	C = 15
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = D
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = ay
	E = 65535
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 88, 4)))
	ah = base.I32_rem_u_s(E, ag)
	*I(p.Add(a, v(u(l0))+80)) = ah ^ E
	c = C
	goto a
m:
	ae = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ae)
	A = 5
	*B(p.Add(a, v(u(l0))+98)) = b(A)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	c = A
	goto a
g:
	ac = 30
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ac)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	y = 246
	*B(p.Add(a, v(u(l0))+98)) = b(y)
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	ax = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	W = base.I64_extend_i32_u(ad^67) * ax
	if base.I32_wrap_i64(j(v(W)>>32)) != 0 {
		goto w
	}
	z = base.I32_wrap_i64(W)
x:
	*I(p.Add(a, v(u(l0))+80)) = z
	c = y
	goto a
q:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ab)
	*I(p.Add(a, v(u(l0))+52)) = 1
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	w = 8
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	aw = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	V = aw * 21
	if base.I32_wrap_i64(j(v(V)>>32)) != 0 {
		goto y
	}
	x = base.I32_wrap_i64(V)
z:
	*I(p.Add(a, v(u(l0))+80)) = x
	c = w
	goto a
r:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(aa)
	r = 1
	*I(p.Add(a, v(u(l0))+52)) = r
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	s = 8
	*B(p.Add(a, v(u(l0))+98)) = b(s)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(r)
	av = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	T = av * 21
	if base.I32_wrap_i64(j(v(T)>>32)) != 0 {
		goto A
	}
	t = base.I32_wrap_i64(T)
B:
	*I(p.Add(a, v(u(l0))+80)) = t
	c = s
	goto a
l:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(Y)
	*I(p.Add(a, v(u(l0))+52)) = 1
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	o = 8
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(Z)
	au = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	S = au * 21
	if base.I32_wrap_i64(j(v(S)>>32)) != 0 {
		goto C
	}
	q = base.I32_wrap_i64(S)
D:
	*I(p.Add(a, v(u(l0))+80)) = q
	c = o
	goto a
C:
	q = -1
	goto D
A:
	t = -1
	goto B
y:
	x = -1
	goto z
w:
	z = -1
	goto x
k:
	e = 0
	goto e
v:
	e = 1
	goto e
i:
	e = 4
	goto e
}
func Fn12394(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, N, c, O, q, P, Q, d, R, r, S, s, T, U, e, V i
	var W, X, Y, Z, aa, ab, h, ac, ad, t, ae, w, af, ag, l, ah i
	var ai, aj, ak, al, x, am, an, ao, ap, aq, ar, n, as, y, at, au i
	var av, aw, ax, z, ay, az, aA, aB, aC, A, aD, C, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, D, aN, aO, aP, E, aQ, aR, aS, F, aT, aU i
	var G, aV, aW, H, aX, aY, K, aZ i
	var L, a0, a1, a2, f, g j
	_, _, _, _, _, _ = X, Z, aj, al, aw, aB
	o = 0
	N = m.G0
	c = N - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(o)
	*I(p.Add(a, v(u(c))+88)) = o
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 4)))
	d = m.T0[Q].(func(*base.Module, i, i) i)(m, q, c+76)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	r = 0
	*B(p.Add(a, v(u(c))+72)) = b(r)
	*I(p.Add(a, v(u(c))+68)) = r
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*J(p.Add(a, v(u(c))+56)) = 0
	S = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	e = m.T0[U].(func(*base.Module, i, i) i)(m, s, c+56)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if d == 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
g:
	W = 1
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	g = 0
d:
	aW = i(*B(p.Add(a, v(u(c))+72)))
	if aW != 1 {
		goto i
	}
	H = 0
	*I(p.Add(a, v(u(c))+68)) = H
	*B(p.Add(a, v(u(c))+72)) = b(H)
	aX = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aX)
	a = m.M
i:
	aY = i(*B(p.Add(a, v(u(c))+92)))
	if aY != 1 {
		goto j
	}
	K = 0
	*I(p.Add(a, v(u(c))+88)) = K
	*B(p.Add(a, v(u(c))+92)) = b(K)
	aZ = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aZ)
	a = m.M
j:
	m.G0 = c + 96
	return g
c:
	aU = i(*B(p.Add(a, v(u(c))+52)))
	if aU != 1 {
		g = f
		goto d
	}
	G = 0
	*I(p.Add(a, v(u(c))+48)) = G
	*B(p.Add(a, v(u(c))+52)) = b(G)
	aV = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, aV)
	a = m.M
	g = f
	goto d
f:
	f = base.I64_extend_i32_u(base.B2i32(aJ&2055 != 0))
	goto c
e:
	aR = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if aS != 1 {
		goto k
	}
	F = 0
	*I(p.Add(a, v(u(c))+88)) = F
	*B(p.Add(a, v(u(c))+92)) = b(F)
	aT = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aT)
	a = m.M
k:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return 0
b:
	aO = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if aP != 1 {
		goto l
	}
	E = 0
	*I(p.Add(a, v(u(c))+68)) = E
	*B(p.Add(a, v(u(c))+72)) = b(E)
	aQ = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aQ)
	a = m.M
	*J(p.Add(a, v(u(c))+56)) = 0
l:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto e
h:
	X = Fn11009(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn11009(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	ac = Fn12385(m, h, d, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		g = 0
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+52)) = b(t)
	*I(p.Add(a, v(u(c))+48)) = t
	*I(p.Add(a, v(u(c))+44)) = 15060140
	*J(p.Add(a, v(u(c))+36)) = 0
	ae = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 144, 4)))
	l = m.T0[ag].(func(*base.Module, i, i) i)(m, w, c+36)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if l != 0 {
		goto m
	}
	ai = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	f = 0
	goto c
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if aM != 1 {
		goto n
	}
	D = 0
	*I(p.Add(a, v(u(c))+48)) = D
	*B(p.Add(a, v(u(c))+52)) = b(D)
	aN = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, aN)
	a = m.M
	*J(p.Add(a, v(u(c))+36)) = 0
n:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto b
m:
	aj = Fn11009(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	am = *I(p.Add(a, k[2]))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, x, am, an)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		f = 1
		goto c
	}
	L = 0
	*J(p.Add(a, v(u(c))+13)) = L
	n = 0
	*I(p.Add(a, v(u(c))+32)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	*I(p.Add(a, v(u(c))+24)) = n
	*J(p.Add(a, v(u(c))+8)) = L
	*I(p.Add(a, v(u(c))+16)) = -2147483648
	as = *I(p.Add(a, k[3]))
	if as != 2 {
		goto o
	}
	y = *I(p.Add(a, k[4]))
	at = *I(p.Add(a, u(d)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, y, at)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = *I(p.Add(a, k[4]))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 48, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i) i)(m, z, ay)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
o:
	A = 1
	aD = *I(p.Add(a, u(d)))
	C = 0
	aE = Fn15060(m, h, A, aD, c+16, C, C, A)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		f = 0
		goto c
	}
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aJ = Fn15189(m, h, c+8, aG, aH, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, T, al, am, o, an, x, ao, ap, aq, y, ar, as, at, U, V i
	var f, d, z, au, av, aw, q, ax, A, ay, az, aA, C, aB, aC, aD i
	var W, X, g, c, D, aE, aF, aG, aH, aI, aJ, aK, r, aL, E, aM i
	var aN, aO, F, s, aP, aQ, aR, Y, Z, h, e, G, aS, aa, H, aT i
	var aU, aV, aW, aX, aY, aZ, t, a0, K, a1, a2, a3, L, ab, a4, a5 i
	var N, a6, ac, ad, ae, O, af, a7, a8, a9, w, ba, P, bb, bc, bd i
	var Q, ag, be, bf, ah, R, bg, S, k, bh, bi, bj, bk, bl, l, bm i
	var bn, bo i
	var ai, aj, ak j
	n = m.G0
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if T == 255 {
		goto e
	}
	if T != 245 {
		goto f
	}
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	x = *I(p.Add(a, v(u(o))+4))
	if u(an-x) < 224 {
		goto g
	}
	*I(p.Add(a, v(u(o))+4)) = x + 224
	y = x
h:
	if y == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(l0))+80))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	at = *I(p.Add(a, v(u(l0))+56))
	U = 0
	if as != 0 {
		goto i
	}
	V = U
j:
	f = 0
	d = Fn10646(m, y, U, ar, V, f, f, at, 15060140)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 1))) = b(f)
	*I(p.Add(a, v(u(d))+216)) = f
	z = 15060140
	*I(p.Add(a, v(u(d))+212)) = z
	ai = 0
	*J(p.Add(a, v(u(d))+204)) = ai
	*B(p.Add(a, v(u(d))+200)) = b(f)
	*B(p.Add(a, v(u(d))+196)) = b(f)
	*I(p.Add(a, v(u(d))+192)) = f
	*I(p.Add(a, v(u(d))+188)) = z
	*J(p.Add(a, v(u(d))+180)) = ai
	*B(p.Add(a, v(u(d))+176)) = b(f)
	*I(p.Add(a, v(u(d))+172)) = f
	*I(p.Add(a, v(u(d))+168)) = z
	*I(p.Add(a, v(u(d))+164)) = f
	*J(p.Add(a, v(u(d))+156)) = 4
	*I(p.Add(a, u(d))) = 9774432
	au = *I(p.Add(a, v(u(d))+100))
	*I(p.Add(a, v(u(d))+100)) = au | 16
	*I(p.Add(a, u(d))) = 9774028
	l = d
c:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 336, 4)))
	m.T0[bn].(func(*base.Module, i, i))(m, l, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return l
b:
	return 0
f:
	aF = *I(p.Add(a, v(u(l0))+80))
	aG = *I(p.Add(a, v(u(l0))+44))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 88, 4)))
	aI = base.I32_div_u_s(aF, aH)
	if u(aI) < 513 {
		goto k
	}
	aJ = m.G1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+380)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	E = *I(p.Add(a, v(u(r))+4))
	if u(aL-E) < 224 {
		goto l
	}
	*I(p.Add(a, v(u(r))+4)) = E + 224
	F = E
m:
	if F == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+80))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	aQ = *I(p.Add(a, v(u(l0))+56))
	aR = *I(p.Add(a, v(u(l0))+44))
	Y = 0
	if aP != 0 {
		goto n
	}
	Z = Y
o:
	h = 0
	e = Fn10646(m, F, Y, s, Z, h, h, aQ, aR)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 1))) = b(h)
	*I(p.Add(a, v(u(e))+216)) = h
	G = 15060140
	*I(p.Add(a, v(u(e))+212)) = G
	ak = 0
	*J(p.Add(a, v(u(e))+204)) = ak
	*B(p.Add(a, v(u(e))+200)) = b(h)
	*B(p.Add(a, v(u(e))+196)) = b(h)
	*I(p.Add(a, v(u(e))+192)) = h
	*I(p.Add(a, v(u(e))+188)) = G
	*J(p.Add(a, v(u(e))+180)) = ak
	*B(p.Add(a, v(u(e))+176)) = b(h)
	*I(p.Add(a, v(u(e))+172)) = h
	*I(p.Add(a, v(u(e))+168)) = G
	*I(p.Add(a, v(u(e))+164)) = h
	*J(p.Add(a, v(u(e))+156)) = 4
	*I(p.Add(a, u(e))) = 9774432
	aS = *I(p.Add(a, v(u(e))+100))
	*I(p.Add(a, v(u(e))+100)) = aS | 16
	if 256 <= u(s) {
		goto p
	}
	H = 1
d:
	*I(p.Add(a, v(u(e))+156)) = H
	l = e
	goto c
e:
	av = m.G1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	A = *I(p.Add(a, v(u(q))+4))
	if u(ax-A) < 240 {
		goto q
	}
	*I(p.Add(a, v(u(q))+4)) = A + 240
	C = A
r:
	if C == 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+80))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	aD = *I(p.Add(a, v(u(l0))+56))
	W = 0
	if aC != 0 {
		goto s
	}
	X = W
t:
	g = 0
	c = Fn10646(m, C, W, aB, X, g, g, aD, 15060140)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(g)
	*I(p.Add(a, v(u(c))+216)) = g
	D = 15060140
	*I(p.Add(a, v(u(c))+212)) = D
	aj = 0
	*J(p.Add(a, v(u(c))+204)) = aj
	*B(p.Add(a, v(u(c))+200)) = b(g)
	*B(p.Add(a, v(u(c))+196)) = b(g)
	*I(p.Add(a, v(u(c))+192)) = g
	*I(p.Add(a, v(u(c))+188)) = D
	*J(p.Add(a, v(u(c))+180)) = aj
	*B(p.Add(a, v(u(c))+176)) = b(g)
	*I(p.Add(a, v(u(c))+172)) = g
	*I(p.Add(a, v(u(c))+168)) = D
	*I(p.Add(a, v(u(c))+164)) = g
	*J(p.Add(a, v(u(c))+156)) = 4
	*I(p.Add(a, u(c))) = 9774432
	aE = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = aE | 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = 0
	*J(p.Add(a, v(u(c))+224)) = 0
	*I(p.Add(a, u(c))) = 9774836
	l = c
	goto c
g:
	ao = Fn52150(m, o, 224)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		y = ao
		goto h
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	V = 14770904
	goto j
q:
	ay = Fn52150(m, q, 240)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		C = ay
		goto r
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	X = 14770904
	goto t
k:
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 116, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 18 {
		goto u
	}
	aX = i(*B(p.Add(a, v(u(l0))+98)))
	if aX&255 == 254 {
		goto v
	}
u:
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	K = *I(p.Add(a, v(u(t))+4))
	if u(a0-K) < 160 {
		goto w
	}
	*I(p.Add(a, v(u(t))+4)) = K + 160
	L = K
x:
	if L == 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+80))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	a5 = *I(p.Add(a, v(u(l0))+56))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l0))+44))
	ac = 0
	if a4 != 0 {
		goto y
	}
	ad = ac
z:
	ae = 0
	O = Fn10646(m, L, ac, ab, ad, ae, ae, a5, a6)
	a = m.M
	if u(ab) < 256 {
		goto A
	}
	af = 2
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 156, 4))) = af
	*I(p.Add(a, u(O))) = 9770204
	if N == 0 {
		goto C
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 404, 4)))
	*I(p.Add(a, v(u(N))+404)) = a7 + 1
C:
	l = O
	goto c
l:
	aM = Fn52150(m, r, 224)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		F = aM
		goto m
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Z = 14770904
	goto o
p:
	if !(65536 <= u(s)) {
		H = 2
		goto d
	}
	if u(s) < 16777216 {
		goto D
	}
	aa = 4
E:
	H = aa
	goto d
D:
	aa = 3
	goto E
v:
	a8 = m.G1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+380)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	P = *I(p.Add(a, v(u(w))+4))
	if u(ba-P) < 160 {
		goto F
	}
	*I(p.Add(a, v(u(w))+4)) = P + 160
	Q = P
G:
	if Q == 0 {
		goto b
	}
	ag = 0
	be = *I(p.Add(a, v(u(l0))+80))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if bf != 0 {
		goto H
	}
	ah = ag
I:
	R = 0
	bg = *I(p.Add(a, v(u(l0))+56))
	S = *I(p.Add(a, v(u(l0))+44))
	k = Fn10623(m, Q, ag, be, ah, R, R, bg)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4))) = S
	*I(p.Add(a, u(k))) = 9767332
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 1))))
	if bh&16 == R {
		goto J
	}
	bi = *I(p.Add(a, v(u(k))+100))
	*I(p.Add(a, v(u(k))+100)) = bi | 128
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 148, 4))) = 2
	bj = *I(p.Add(a, v(u(k))+96))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 88, 4)))
	bl = base.I32_div_u_s(bj, bk)
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 152, 4))) = bl
	*I(p.Add(a, u(k))) = 9775240
	l = k
	goto c
w:
	a1 = Fn52150(m, t, 160)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		L = a1
		goto x
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ad = 14770904
	goto z
A:
	af = 1
	goto B
F:
	bb = Fn52150(m, w, 160)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		Q = bb
		goto G
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ah = 14770904
	goto I
}
func Fn13277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, c, Y, Z, l, aa, ab, ac, ad, ae, h, af, ag, r, ah, ai i
	var aj, n, s, k, ak, al, t, am, e, w, an, ao, x, ap, aq, ar i
	var as, at, au, y, av, aw, z, A, C, D, E, F, ax, G, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, o, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, H i
	var K, d, aU, q, L, N, aV, O, P, aW, aX, Q, R, S, aY, T j
	var f, aZ, a0, V, W, a1, g j
	_, _ = an, ao
	X = m.G0
	c = X - 48
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 168, 4)))
	l = m.T0[Z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 12 < u(l) {
		goto c
	}
	if i(1)<<(uint(l)%32)&6272 == 0 {
		goto c
	}
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 208, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad & 255
	K = *J(p.Add(a, base.MemoryEA(m, v(u((6-h)<<3)), 14720976, 8)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if ag == 11 {
		goto e
	}
	r = 136
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+r)), 0, 4)))
	d = m.T0[ah].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = base.I64_rem_s(d, j(16777216))
	aj = base.I32_rem_s(base.I32_wrap_i64(aU), base.I32_wrap_i64(K))
	q = base.I64_extend_i32_s(aj)
	L = q >> 63
	if (q^L-L)<<1 < base.I64_extend32_s(K) {
		goto g
	}
	switch l + -7 {
	case 0, 5:
		goto h
	default:
	case 4:
		goto i
	}
g:
	g = d - q
b:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if aI != 1 {
		goto j
	}
	aJ = Fn13797(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	H = aJ
k:
	m.G0 = c + 48
	return H
c:
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	g = a1
	goto b
a:
	return 0
e:
	r = 140
	goto f
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 1
	S = 63
	aY = j(v(d) >> (uint(S) % 64))
	*B(p.Add(a, v(u(c))+36)) = b(aY)
	*I(p.Add(a, v(u(c))+4)) = 0
	T = d >> (uint(S) % 64)
	f = d ^ T - T
	*I(p.Add(a, v(u(c))+32)) = base.I32_wrap_i64(f) & 16777215
	z = 31
	*I(p.Add(a, v(u(c))+16)) = base.I32_wrap_i64(j(v(f)>>41)) & z
	A = base.I32_wrap_i64(j(v(f) >> 24))
	C = 63
	*I(p.Add(a, v(u(c))+28)) = A & C
	*I(p.Add(a, v(u(c))+20)) = base.I32_wrap_i64(j(v(f)>>36)) & z
	*I(p.Add(a, v(u(c))+24)) = i(u(A)>>6) & C
	D = base.I32_wrap_i64(j(v(f) >> 46))
	E = 13
	F = base.I32_div_u_s(D, E)
	*I(p.Add(a, v(u(c))+8)) = F
	*I(p.Add(a, v(u(c))+12)) = D - F*E
	ax = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 1432, 8)))
	ay = Fn65691(m, c+8, h, c+4, base.I32_wrap_i64(j(v(aZ&4294967296)>>32)))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn27277(m, G, c+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if ay != 0 {
		g = 0
		goto b
	}
	aB = *I(p.Add(a, v(u(c))+24))
	aC = *I(p.Add(a, v(u(c))+20))
	aD = *I(p.Add(a, v(u(c))+28))
	aE = *I(p.Add(a, v(u(c))+8))
	aF = *I(p.Add(a, v(u(c))+12))
	aG = *I(p.Add(a, v(u(c))+16))
	a0 = j(*U(p.Add(a, v(u(c))+32)))
	V = base.I64_extend_i32_u(aB<<6|aC<<12|aD)<<24 | base.I64_extend_i32_u((aE*13+aF)<<5|aG)<<41 + a0
	aH = i(*B(p.Add(a, v(u(c))+36)))
	if aH != 0 {
		goto l
	}
	W = V
m:
	g = W
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 2
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	N = 63
	aV = j(v(d) >> (uint(N) % 64))
	*B(p.Add(a, v(u(c))+36)) = b(aV)
	O = d >> (uint(N) % 64)
	P = d ^ O - O
	*I(p.Add(a, v(u(c))+32)) = base.I32_wrap_i64(P) & 16777215
	n = base.I32_wrap_i64(j(v(P) >> 24))
	s = 63
	*I(p.Add(a, v(u(c))+28)) = n & s
	*I(p.Add(a, v(u(c))+24)) = i(u(n)>>6) & s
	*I(p.Add(a, v(u(c))+20)) = i(u(n)>>12) & 1023
	k = c + 8
	ak = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+384)), 0, 4)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 1432, 8)))
	t = 0
	am = m.G0
	e = am - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 14721184, 4)))
	if base.I32_wrap_i64(j(v(aW&4294967296)>>32)) == t {
		goto n
	}
	an = Fn65695(m, k, w, e+12)
	a = m.M
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u((6-h)<<3)), 14720976, 4)))
	aq = base.I32_rem_s(x, ap)
	*I(p.Add(a, v(u(k))+24)) = x - aq
	m.G0 = e + 16
	ar = *I(p.Add(a, v(u(c))+28))
	as = *I(p.Add(a, v(u(c))+24))
	at = *I(p.Add(a, v(u(c))+16))
	au = *I(p.Add(a, v(u(c))+12))
	if au != 0 {
		goto p
	}
	y = at * 24
q:
	av = *I(p.Add(a, v(u(c))+20))
	aX = j(*U(p.Add(a, v(u(c))+32)))
	Q = base.I64_extend_i32_s(ar|as<<6|(y+av)<<12)<<24 + aX
	aw = i(*B(p.Add(a, v(u(c))+36)))
	if aw != 0 {
		goto r
	}
	R = Q
s:
	g = R
	goto b
n:
	ao = Fn65693(m, k, w, e+12)
	a = m.M
	goto o
p:
	y = 0
	goto q
r:
	R = 0 - Q
	goto s
l:
	W = 0 - V
	goto m
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if o == 0 {
		goto t
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	aN = aL & (aM ^ -1)
	*B(p.Add(a, u(o))) = b(aN)
d:
	aQ = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 36, 4)))
	aS = m.T0[aR].(func(*base.Module, i, j) i)(m, l1, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	H = aS
	goto k
t:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aO != 1 {
		goto d
	}
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(aP)
	goto d
}
func Fn15174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, au, c, av, aw, f, ax, ay, az, W, aA, aB, aC, aD, d, aE i
	var aF, aG, X, Y, aH, t, aI, Z, aJ, w, g, aK, x, aL, aa, aM i
	var ab, F, G, H, ac, ad, ae, af, ag, K, L, ah, aN, ai, aO, aP i
	var N, l, y, h, z, aQ, n, aj, ak, aR, o, al, A, aS, O, am i
	var C, aT, P, an, Q, D, aU, E, aV, R, aW, aX, T, ao, U, aY i
	var ap, aZ, a0, aq, a1, a2, a3, a4, a5, a6, a7, e, a8, a9, V, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, q, r, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, ar, as, b1, b2, b3, at i
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce j
	_, _, _, _ = aI, aL, bg, bA
	s = l3
	au = m.G0
	c = au - 128
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn9782(m, c+116, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	ay = Fn15171(m, 17823784, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 0 {
		goto p
	}
	W = 1
	ar = W
	as = W
q:
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < b1 {
		goto r
	}
	b2 = *I(p.Add(a, u(f)))
	b3 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
r:
	at = ar & as
s:
	m.G0 = c + 128
	return at
a:
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bS {
		goto t
	}
	bT = *I(p.Add(a, v(u(d))+24))
	bU = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
t:
	bV = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bV {
		goto u
	}
	bW = *I(p.Add(a, v(u(d))+12))
	bX = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
u:
	bY = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bY {
		goto v
	}
	bZ = *I(p.Add(a, u(d)))
	b0 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
v:
	ar = q
	as = r
	goto q
w:
	bD = i(*S(p.Add(a, v(u(e))+47)))
	if -1 < bD {
		goto x
	}
	bE = *I(p.Add(a, v(u(e))+36))
	bF = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
x:
	bG = i(*S(p.Add(a, v(u(e))+35)))
	if -1 < bG {
		goto y
	}
	bH = *I(p.Add(a, v(u(e))+24))
	bI = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
y:
	bJ = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < bJ {
		goto z
	}
	bK = *I(p.Add(a, v(u(e))+12))
	bL = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
z:
	bM = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bM {
		goto A
	}
	bN = *I(p.Add(a, u(e)))
	bO = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
A:
	bP = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bP {
		goto B
	}
	bQ = *I(p.Add(a, v(u(c))+8))
	bR = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
B:
	q = 0
	r = V
	goto a
e:
	bz = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	if bz == 0 {
		goto C
	}
	m.ExcPending = 1
f:
	return 0
c:
	bv = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bw {
		goto D
	}
	bx = *I(p.Add(a, u(f)))
	by = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto e
p:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = Fn15509(m, c+80, aA, aB, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	Fn15124(m, c+24, aF, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if X == Y {
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aI = base.B2i32(t < 0)
	if t < 0 {
		goto E
	}
	Z = f
F:
	aJ = *I(p.Add(a, v(u(f))+4))
	if t < 0 {
		goto G
	}
	w = t
H:
	g = X
I:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 55, 1))))
	aL = base.B2i32(x < 0)
	if x < 0 {
		goto J
	}
	aa = x
K:
	if aa != w {
		goto g
	}
	aM = *I(p.Add(a, v(u(g))+44))
	if x < 0 {
		goto L
	}
	ab = g + 44
M:
	F = 0
	if w == F {
		K = F
		goto h
	}
	G = ab
	H = Z
	ac = w
N:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ad != ae {
		goto O
	}
	af = 1
	ag = ac + -1
	if ag != 0 {
		G = G + af
		H = H + af
		ac = ag
		goto N
	}
	K = F
h:
	if K != 0 {
		goto g
	}
	L = 0
	ah = 1
	if s == L {
		q = ah
		r = L
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 1))))
	if aN == s {
		q = ah
		r = L
		goto a
	}
	b4 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+24)) = b4
	b5 = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = b5
	ai = 1
	aO = Fn15177(m, l4, f, c+24, 0, ai)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		q = ai
		r = 1
		goto a
	}
	N = c + 24
	l = *I(p.Add(a, k[5]))
	y = *I(p.Add(a, v(u(g))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	z = base.I32_popcnt(h)
	if 1 < u(z) {
		goto P
	}
	n = (h + -1) & y
i:
	aj = *I(p.Add(a, u(l)))
	ak = aj + n<<2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	o = aR
Q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if al != g {
		o = al
		goto Q
	}
	if o == l+8 {
		goto R
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(z) {
		goto S
	}
	O = A & (h + -1)
j:
	if O == n {
		goto k
	}
R:
	am = *I(p.Add(a, u(g)))
	if am == 0 {
		goto T
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if 1 < u(z) {
		goto U
	}
	P = C & (h + -1)
l:
	if P == n {
		goto k
	}
T:
	*I(p.Add(a, u(ak))) = 0
k:
	an = 0
	Q = *I(p.Add(a, u(g)))
	if Q == an {
		R = an
		goto m
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if 1 < u(z) {
		goto V
	}
	E = D & (h + -1)
n:
	if E == n {
		R = Q
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+E<<2)), 0, 4))) = o
	aV = *I(p.Add(a, u(g)))
	R = aV
m:
	*I(p.Add(a, u(o))) = R
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 1))) = b(aW)
	*I(p.Add(a, v(u(N))+4)) = l
	*I(p.Add(a, u(N))) = g
	*I(p.Add(a, u(g))) = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(l))+12)) = aX + -1
	T = c + 24
	ao = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = ao
	if U == ao {
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 1))))
	if aY != 1 {
		goto W
	}
	Fn15499(m, U+8)
	a = m.M
W:
	Fn9018(m, U, 60)
	a = m.M
d:
	b6 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+24)) = b6
	b7 = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = b7
	aZ = Fn15177(m, l4, f, c+24, s, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	aq = 1
	if aZ != 0 {
		q = aq
		r = aq
		goto a
	}
	a1 = 0
	a2 = *I(p.Add(a, k[5]))
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if a3 < a1 {
		goto X
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = a4
	b8 = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(c))+8)) = b8
Y:
	*B(p.Add(a, v(u(c))+20)) = b(s)
	e = Fn15512(m, c+24, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto o
	}
	b9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 8))) = b9
	a9 = i(*B(p.Add(a, v(u(c))+20)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))) = b(a9)
	V = c + 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4))) = ba
	*I(p.Add(a, u(V))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	Fn15180(m, a2, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto Z
	}
	goto w
b:
	bl = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bm {
		goto aa
	}
	bn = *I(p.Add(a, v(u(d))+24))
	bo = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
aa:
	bp = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bp {
		goto ab
	}
	bq = *I(p.Add(a, v(u(d))+12))
	br = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bq, br&2147483647)
	a = m.M
ab:
	bs = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bs {
		goto ac
	}
	bt = *I(p.Add(a, u(d)))
	bu = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto c
E:
	Z = aH
	goto F
G:
	w = aJ
	goto H
g:
	ap = *I(p.Add(a, u(g)))
	if ap != Y {
		g = ap
		goto I
	}
	goto d
J:
	aa = aK
	goto K
L:
	ab = aM
	goto M
O:
	K = ad - ae
	goto h
P:
	if u(y) < u(h) {
		n = y
		goto i
	}
	aQ = base.I32_rem_u_s(y, h)
	n = aQ
	goto i
S:
	if u(A) < u(h) {
		O = A
		goto j
	}
	aS = base.I32_rem_u_s(A, h)
	O = aS
	goto j
U:
	if u(C) < u(h) {
		P = C
		goto l
	}
	aT = base.I32_rem_u_s(C, h)
	P = aT
	goto l
V:
	if u(D) < u(h) {
		E = D
		goto n
	}
	aU = base.I32_rem_u_s(D, h)
	E = aU
	goto n
X:
	a5 = *I(p.Add(a, u(f)))
	a6 = *I(p.Add(a, v(u(f))+4))
	Fn7948(m, c+8, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto Y
o:
	bh = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bi {
		goto ad
	}
	bj = *I(p.Add(a, v(u(c))+8))
	bk = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto b
Z:
	bc = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < bd {
		goto ae
	}
	be = *I(p.Add(a, v(u(e))+36))
	bf = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, be, bf&2147483647)
	a = m.M
ae:
	bg = Fn15513(m, e)
	a = m.M
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto o
C:
	m.G0 = c
	bA = Fn9042(m, i(ce))
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto f
	}
	at = 1
	goto s
}
func Fn15272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, ax, c, ay, az, aA, aB, aC, aD, d, aE, aF, aG, f, g, R i
	var T, U, V, w, W, X, aH, G, aI, aJ, Y, x, q, Z, h, aK i
	var aL, aM, aa, aN, H, ab, aO, ac, ad, y, ae, e, z, aP, aQ, aR i
	var aS, aT, aU, aV, l, aW, aX, aY, aZ, af, a0, a1, a2, a3, a4, A i
	var a5, a6, a7, a8, a9, K, L, ag, ah, C, ai, ba, aj, r, bb, D i
	var bc, ak, bd, al, be, bf, bg, N, am, E, s, an, n, bh, bi, bj i
	var ao, bk, O, ap, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, aq i
	var F, t, ar, o, bw, bx, by, as, bz, P, at, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, au, av i
	var bP, aw, bQ, bR, bS, bT, bU, bV, bW j
	_, _ = bc, bM
	Q = 0
	ax = m.G0
	c = ax - 80
	m.G0 = c
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	if az == Q {
		av = Q
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn15509(m, c+40, aA, aB, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	aF = *I(p.Add(a, k[5]))
	Fn15124(m, c+8, aF, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == g {
		goto j
	}
	R = 0
	T = -1
	U = f
k:
	V = T + 1
	w = R + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if W != g {
		R = w
		T = V
		U = W
		goto k
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = X
	*J(p.Add(a, v(u(c))+28)) = 0
	*B(p.Add(a, v(u(c))+12)) = b(X)
	*I(p.Add(a, v(u(c))+8)) = c + 28
	if u(V) < 268435455 {
		goto l
	}
	Fn15273(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 80
	return av
g:
	av = au
	goto d
e:
	bL = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	if bL == 0 {
		goto m
	}
	m.ExcPending = 1
h:
	return 0
n:
	au = N
	goto g
a:
	bB = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bC {
		goto o
	}
	bD = *I(p.Add(a, v(u(d))+24))
	bE = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
o:
	bF = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bF {
		goto p
	}
	bG = *I(p.Add(a, v(u(d))+12))
	bH = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
p:
	bI = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bI {
		goto q
	}
	bJ = *I(p.Add(a, u(d)))
	bK = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto e
i:
	e = f
	z = 0
r:
	if e != g {
		goto s
	}
	A = f
t:
	if A == g {
		goto u
	}
	bS = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+8)) = bS
	bT = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+16)) = bT
	a5 = Fn15177(m, l4, A+44, c+8, 0, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto v
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	A = a7
	goto t
w:
	*I(p.Add(a, v(u(c))+28)) = G
	ac = G + w
	*I(p.Add(a, v(u(c))+36)) = ac
	ad = w
	y = G
x:
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(y+5)), 0, 8))) = aw
	ae = ad + -16
	if ae != 0 {
		ad = ae
		y = y + 16
		goto x
	}
	*I(p.Add(a, v(u(c))+32)) = ac
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	*J(p.Add(a, v(u(c))+28)) = 0
	goto i
f:
	aJ = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = c + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if q == 0 {
		goto y
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if q == Z {
		H = q
		ab = x
		goto z
	}
	h = Z + -16
A:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
	if -1 < aK {
		goto B
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
B:
	if h != q {
		h = h + -16
		goto A
	}
	aa = *I(p.Add(a, u(Y)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	H = aN
	ab = aa
z:
	*I(p.Add(a, v(u(x))+4)) = q
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	Fn9018(m, H, aO-H)
	a = m.M
y:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
l:
	G = Fn9012(m, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
	goto w
b:
	bv = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = c + 28
	aq = c + 76
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if t == 0 {
		goto C
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if t == ar {
		P = t
		at = F
		goto D
	}
	o = ar + -16
E:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+11)), 0, 1))))
	if -1 < bw {
		goto F
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn9018(m, bx, by&2147483647)
	a = m.M
F:
	if o != t {
		o = o + -16
		goto E
	}
	as = *I(p.Add(a, u(aq)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	P = bz
	at = as
D:
	*I(p.Add(a, v(u(F))+4)) = t
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn9018(m, P, bA-P)
	a = m.M
C:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
s:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if aP < 0 {
		goto G
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aQ
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = bQ
H:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	*B(p.Add(a, v(u(c))+20)) = b(aU)
	aV = *I(p.Add(a, v(u(c))+28))
	l = aV + z<<4
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aW {
		goto I
	}
	aX = *I(p.Add(a, u(l)))
	aY = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
I:
	bR = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l))) = bR
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = aZ
	af = 0
	*B(p.Add(a, v(u(c))+19)) = b(af)
	*B(p.Add(a, v(u(c))+8)) = b(af)
	a0 = i(*B(p.Add(a, v(u(c))+20)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))) = b(a0)
	a1 = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < a1 {
		goto J
	}
	a2 = *I(p.Add(a, v(u(c))+8))
	a3 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
J:
	a4 = *I(p.Add(a, u(e)))
	e = a4
	z = z + 1
	goto r
G:
	aR = *I(p.Add(a, v(u(e))+44))
	aS = *I(p.Add(a, v(u(e))+48))
	Fn7948(m, c+8, aR, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto H
c:
	*I(p.Add(a, v(u(c))+8)) = c + 28
	am = c + 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if s == 0 {
		goto K
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if s == an {
		O = s
		ap = E
		goto L
	}
	n = an + -16
M:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+11)), 0, 1))))
	if -1 < bh {
		goto N
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
N:
	if n != s {
		n = n + -16
		goto M
	}
	ao = *I(p.Add(a, u(am)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	O = bk
	ap = ao
L:
	*I(p.Add(a, v(u(E))+4)) = s
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	Fn9018(m, O, bl-O)
	a = m.M
K:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bm {
		goto O
	}
	bn = *I(p.Add(a, v(u(d))+24))
	bo = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
O:
	bp = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bp {
		goto P
	}
	bq = *I(p.Add(a, v(u(d))+12))
	br = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bq, br&2147483647)
	a = m.M
P:
	bs = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bs {
		goto Q
	}
	bt = *I(p.Add(a, u(d)))
	bu = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
Q:
	goto n
u:
	a8 = *I(p.Add(a, k[5]))
	a9 = m.G0
	K = a9 - 16
	m.G0 = K
	if f == g {
		goto R
	}
	L = f
S:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ah = K + 4
	Fn15178(m, ah, a8, L)
	a = m.M
	Fn15179(m, ah, 0)
	a = m.M
	if ag != g {
		L = ag
		goto S
	}
R:
	m.G0 = K + 16
	C = z
T:
	ai = base.B2i32(0 < C)
	if C < 1 {
		N = ai
		goto c
	}
	ba = *I(p.Add(a, v(u(c))+28))
	aj = C + -1
	r = ba + aj<<4
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	bc = base.B2i32(D < 0)
	if D < 0 {
		goto U
	}
	ak = r
V:
	*I(p.Add(a, v(u(c))+8)) = ak
	bd = *I(p.Add(a, v(u(r))+4))
	if D < 0 {
		goto W
	}
	al = D
X:
	*I(p.Add(a, v(u(c))+12)) = al
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	bf = Fn15174(m, c+8, l2, l3, be, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf == 0 {
		C = aj
		goto T
	}
	N = ai
	goto c
v:
	N = 1
	goto c
U:
	ak = bb
	goto V
W:
	al = bd
	goto X
m:
	m.G0 = c
	bM = Fn9042(m, i(bW))
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto h
	}
	Fn9043(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto h
	}
	au = 1
	goto g
}
func Fn17595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, c, at, Y, au, w, F, G, Z, av, aa, H, ab, ac, ad, ae i
	var aw, ax, x, af, ag, r, ay, ah, d, s, K, g, e, L, N, h i
	var az, aA, aB, aC, aD, ai, aE, aj, aF, t, q, y, z, A, aG, ak i
	var al, O, C, P, Q, l, f, am, an, aH, ao, aI, aJ, ap, R, aq i
	var aK, k, n, ar, D, aL, T, U i
	var E, V, W, aM, X, o j
	as = m.G0
	c = as - 32
	m.G0 = c
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if at != 0 {
		goto l
	}
	Y = Fn9012(m, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = Y
	*I(p.Add(a, u(l0))) = Y
l:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = w
	if l2 == w {
		ac = w
		goto m
	}
	F = l1
	G = 0
	Z = l2
n:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if av != 47 {
		H = G
		goto o
	}
	aa = G + 1
	*I(p.Add(a, v(u(l0))+16)) = aa
	H = aa
o:
	ab = Z + -1
	if ab != 0 {
		F = F + 1
		G = H
		Z = ab
		goto n
	}
	ac = H
m:
	ad = ac * 24
	ae = ad + l2
	if ae == 0 {
		x = w
		goto p
	}
	aw = Fn9055(m, ae)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	x = aw
p:
	*I(p.Add(a, v(u(l0))+12)) = x
	af = x + ad
	*I(p.Add(a, v(u(l0))+8)) = af
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	r = base.B2i32(ag == 35)
	if l2 == r {
		goto f
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 1))))
	if ay == 47 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 1
	D = r
c:
	aL = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, aL)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	T = D
	U = 20
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+U)), 0, 4))) = T
	m.G0 = c + 32
	return
e:
	return
f:
	if !(u(r) < u(l2)) {
		T = 0
		U = 24
		goto g
	}
	ah = r
	d = x
	s = af
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	K = ah + 1
	if u(l2) <= u(K) {
		goto r
	}
	g = K
	e = s
	L = 1
s:
	N = l1 + g
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if h == 47 {
		l = g
		f = e
		am = L
		goto h
	}
	if ag != 35 {
		y = g
		z = h
		goto d
	}
	if h != 37 {
		goto t
	}
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(az)
	*I(p.Add(a, v(u(c))+24)) = l1 + l2
	*I(p.Add(a, v(u(c))+20)) = N
	*I(p.Add(a, v(u(c))+16)) = N
	*I(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, v(u(c))+8)) = e
	aA = Fn17641(m, c+16, c+4)
	a = m.M
	if aA == 0 {
		goto u
	}
	aB = i(*B(p.Add(a, v(u(c))+28)))
	if aB&1 != 0 {
		goto v
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 3
	D = g
	goto c
w:
	T = 0
	U = ar
	goto g
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = o
	ar = 24
	if u(k) < u(l2) {
		ah = k
		d = d + ar
		s = n + 1
		goto q
	}
	goto w
i:
	D = A
	goto c
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aK)
	k = K
	n = s
	o = -1
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 2
	goto i
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 2
	goto i
h:
	an = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_extend_i32_s(f - an)
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aH)
	E = -1
	if f == an {
		k = l
		n = f
		o = E
		goto a
	}
	if am&1 == 0 {
		k = l
		n = f
		o = E
		goto a
	}
	V = *J(p.Add(a, v(u(d))+8))
	if v(V) < 2 {
		goto z
	}
	ao = *I(p.Add(a, u(d)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if aI != 48 {
		ap = ao
		goto j
	}
	k = l
	n = f
	o = E
	goto a
A:
	l = C
	f = P
	am = Q
	goto h
k:
	if u(C) < u(l2) {
		g = C
		e = P
		L = Q
		goto s
	}
	goto A
d:
	A = y + 1
	if z&255 == 126 {
		goto B
	}
	al = A
	O = z
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(O)
	C = al
	P = e + 1
	Q = base.B2i32(u((O+-48)&255) < 10) & L
	goto k
t:
	t = 0
	if u((h+-48)&255) < 10 {
		q = t
		goto b
	}
	if u((h&-33+-65)&255) < 26 {
		q = t
		goto b
	}
	if u(h+-45) < 2 {
		q = t
		goto b
	}
	if h == 95 {
		q = t
		goto b
	}
	if h == 126 {
		q = t
		goto b
	}
	q = 1
b:
	if q == 0 {
		y = g
		z = h
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 4
	D = g
	goto c
v:
	aC = *I(p.Add(a, v(u(c))+16))
	aD = *I(p.Add(a, v(u(c))+20))
	ai = aC - aD
	aE = *I(p.Add(a, v(u(c))+8))
	aj = aE - e
	if aj == 1 {
		aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		y = g + ai + -1
		z = aF
		goto d
	}
	C = ai + g
	P = e + aj
	Q = 0
	goto k
B:
	if u(l2) <= u(A) {
		goto x
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 1))))
	switch aG + -48 {
	case 0:
		ak = 126
	case 1:
		goto D
	default:
		goto y
	}
E:
	al = y + 2
	O = ak
	goto C
D:
	ak = 47
	goto E
j:
	R = 0
	W = 0
F:
	aM = j(*S(p.Add(a, base.MemoryEA(m, v(u(ap+R)), 0, 1))))
	X = W*10 + aM + -48
	if v(X) < v(W) {
		k = l
		n = f
		o = E
		goto a
	}
	aq = R + 1
	if v(base.I64_extend_i32_u(aq)) < v(V) {
		R = aq
		W = X
		goto F
	}
	k = l
	n = f
	o = X
	goto a
z:
	if base.B2i32(V == 0) != 0 {
		k = l
		n = f
		o = 0
		goto a
	}
	aJ = *I(p.Add(a, u(d)))
	ap = aJ
	goto j
}
func Fn17864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, D, E, F, k, G, J, K, L, N, q, O, P, Q, R i
	var T, r, U, V, W, X, Y, s, Z, aa, ab, ac, ad, t, ae, af i
	var ag, ah, ai, w, aj, ak, al, am, an, x, ao, ap, aq, ar, as, y i
	var at, au, l, g, z, n, j, A, C, d, e, av, aw, ax, o, ay i
	var az, aA i
	if l1 == l2 {
		goto d
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	f = base.I32_extend8_s(c)
	if 109 < c {
		goto f
	}
	if 96 < c {
		goto g
	}
	if c == 34 {
		goto e
	}
	if c == 47 {
		goto e
	}
	if c != 92 {
		goto c
	}
e:
	if l3 == 0 {
		goto h
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < D {
		goto i
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	E = *I(p.Add(a, u(l3)))
	k = E
j:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(G)
	*B(p.Add(a, u(k))) = b(f)
k:
	return l1 + 1
d:
	Fn17824(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if f&-8 != 48 {
		goto d
	}
	l = (f + -48) & 255
	g = l1 + 1
	if g == l2 {
		d = g
		e = l
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if z&248 != 48 {
		d = g
		e = l
		goto b
	}
	n = l<<3 + z + -48
	j = l1 + 2
	if j == l2 {
		d = j
		e = n
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if A&248 != 48 {
		d = j
		e = n
		goto b
	}
	C = 3
	d = l1 + C
	e = n<<(uint(C)%32) + A + -48
b:
	if l3 == 0 {
		goto l
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < av {
		goto m
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aw = *I(p.Add(a, u(l3)))
	o = aw
n:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(ay)
	*B(p.Add(a, u(o))) = b(e)
	return d
o:
	if l3 == 0 {
		goto p
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aq {
		goto q
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ar = *I(p.Add(a, u(l3)))
	y = ar
r:
	at = 11
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(at)
s:
	return l1 + 1
t:
	if l3 == 0 {
		goto u
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < al {
		goto v
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	am = *I(p.Add(a, u(l3)))
	x = am
w:
	ao = 9
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(ao)
x:
	return l1 + 1
y:
	if l3 == 0 {
		goto z
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ag {
		goto A
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ah = *I(p.Add(a, u(l3)))
	w = ah
B:
	aj = 13
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(aj)
C:
	return l1 + 1
D:
	if l3 == 0 {
		goto E
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ab {
		goto F
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ac = *I(p.Add(a, u(l3)))
	t = ac
G:
	ae = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(ae)
H:
	return l1 + 1
I:
	if l3 == 0 {
		goto J
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < W {
		goto K
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	X = *I(p.Add(a, u(l3)))
	s = X
L:
	Z = 12
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(Z)
M:
	return l1 + 1
N:
	if l3 == 0 {
		goto O
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < Q {
		goto P
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	R = *I(p.Add(a, u(l3)))
	r = R
Q:
	U = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(U)
R:
	return l1 + 1
S:
	if l3 == 0 {
		goto T
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < K {
		goto U
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	L = *I(p.Add(a, u(l3)))
	q = L
V:
	O = 7
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(O)
W:
	return l1 + 1
h:
	Fn17829(m, l0, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
i:
	F = 1
	*B(p.Add(a, v(u(l3))+11)) = b(F)
	k = l3
	goto j
f:
	switch c + -110 {
	case 0:
		goto D
	default:
		goto c
	case 4:
		goto y
	case 6:
		goto t
	case 8:
		goto o
	}
g:
	switch c + -97 {
	case 0:
		goto S
	case 1:
		goto N
	default:
		goto c
	case 5:
		goto I
	}
a:
	return 0
T:
	Fn17829(m, l0, 7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto W
U:
	N = 1
	*B(p.Add(a, v(u(l3))+11)) = b(N)
	q = l3
	goto V
O:
	Fn17829(m, l0, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto R
P:
	T = 1
	*B(p.Add(a, v(u(l3))+11)) = b(T)
	r = l3
	goto Q
J:
	Fn17829(m, l0, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto M
K:
	Y = 1
	*B(p.Add(a, v(u(l3))+11)) = b(Y)
	s = l3
	goto L
E:
	Fn17829(m, l0, 10)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto H
F:
	ad = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ad)
	t = l3
	goto G
z:
	Fn17829(m, l0, 13)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto C
A:
	ai = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ai)
	w = l3
	goto B
u:
	Fn17829(m, l0, 9)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto x
v:
	an = 1
	*B(p.Add(a, v(u(l3))+11)) = b(an)
	x = l3
	goto w
p:
	Fn17829(m, l0, 11)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto s
q:
	as = 1
	*B(p.Add(a, v(u(l3))+11)) = b(as)
	y = l3
	goto r
l:
	Fn17829(m, l0, base.I32_extend8_s(e))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return d
m:
	ax = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ax)
	o = l3
	goto n
}
func Fn19174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, c, am, t, an, o, ao, ap, H, aq, ar, f, as, K, y, q i
	var w, k, at, au, L, N, av, aw, ax, l, O, ay, az, aA, z, P i
	var aB, Q, aC, A, C, D, aD, aE, R, aF, g, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, E, aQ, S, F, T, n, aR, aS, U, aT, aU i
	var aV, x, V, r, aW, aX, aY, W, aZ, a0, a1, a2, a3, X, a4, Y i
	var a5, a6, a7, Z, a8, a9, ba, bb, bc, bd, be, s, bf, bg, bh, aa i
	var bi, ab, e, bj, bk, ac, bl, bm, ad, bn, ae, d, af, G, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, ag, h i
	var ah, ai, aj, bx, ak j
	_ = aZ
	al = m.G0
	c = al - 32
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if am == l0 {
		goto h
	}
	h = l0
b:
	m.G0 = c + 32
	return h
h:
	t = 0
	an = m.G1
	o = an + 384
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	H = Fn9693(m, 212, ap, 9685386)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if H == 0 {
		h = t
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn13131(m, H, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = K + 32
	y = c + 12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ah = 32
	ai = base.I64_extend_i32_u(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.I64_extend_i32_u(w)<<(uint(ah)%64) | ai
	k = *I(p.Add(a, v(u(q))+4))
	*J(p.Add(a, u(y))) = base.I64_extend_i32_u(k)<<(uint(ah)%64) | ai
	if k == w {
		goto d
	}
	at = *I(p.Add(a, u(q)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	L = 2
	N = at + au<<(uint(L)%32)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(k)>>6)&67108860)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+k&255<<(uint(L)%32))), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 109, 1))))
	if ax != 1 {
		z = k
		goto c
	}
	l = k + 1
i:
	if w == l {
		goto j
	}
	O = 1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(l)>>6)&67108860)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+l&255<<2)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 109, 1))))
	if aA != O {
		goto k
	}
	l = l + O
	goto i
a:
	return 0
l:
	P = *I(p.Add(a, v(u(c))+16))
	aB = *I(p.Add(a, v(u(c))+28))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	if P == Q {
		goto e
	}
	aC = *I(p.Add(a, v(u(c))+12))
	A = P
	C = 0
	D = aC
m:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	R = 2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aD+aE<<(uint(R)%32)+i(u(A)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aF+A&255<<(uint(R)%32))), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 116, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 2 {
		E = g
		goto f
	}
	aK = *I(p.Add(a, u(g)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 672, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 54 {
		E = g
		goto f
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	E = aP
f:
	if E == l0 {
		goto n
	}
	aQ = *I(p.Add(a, v(u(c))+16))
	S = 1
	F = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, v(u(c))+24))
	n = aQ + S
o:
	if T != n {
		goto p
	}
	x = T
q:
	*I(p.Add(a, v(u(c))+16)) = x
	if x != Q {
		A = x
		C = C + S
		D = F
		goto m
	}
e:
	r = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(c))+12)) = f
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 364, 4)))
	aX = *I(p.Add(a, v(u(r))+40))
	aY = *I(p.Add(a, v(u(r))+36))
	W = (aX - aY) << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aW+W)), 0, 4))) = f
	aZ = Fn9897(m, r+32, c+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+12))
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 109, 1))) = b(a2)
	a3 = *I(p.Add(a, v(u(r))+364))
	X = a3 + W
r:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 112, 4)))
	if Y == 0 {
		s = f
		goto g
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 156, 4)))
	if a5 != 15 {
		s = f
		goto g
	}
	a6 = *I(p.Add(a, u(o)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 12, 4)))
	Z = Fn9693(m, 164, a7, 9685386)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if Z == 0 {
		h = t
		goto b
	}
	a9 = *I(p.Add(a, v(u(l1))+8))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 4)))
	bd = Fn13049(m, Z, a9+256, X, ba, bb, bc, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = bd
g:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bf == 1 {
		goto s
	}
	h = s
	goto b
d:
	goto l
c:
	*I(p.Add(a, v(u(y))+4)) = z
	goto d
k:
	z = l + 0
	goto c
j:
	z = w
	goto c
n:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 364, 4)))
	if V == 0 {
		goto e
	}
	X = V + C<<2
	goto r
t:
	x = n
	goto q
p:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	U = 2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(U)%32)+i(u(n)>>6)&67108860)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+n&255<<(uint(U)%32))), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 109, 1))))
	if aV != 0 {
		n = n + 1
		goto o
	}
	goto t
s:
	bg = *I(p.Add(a, u(o)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 12, 4)))
	aa = Fn9693(m, 128, bh, 9685386)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aa == 0 {
		h = t
		goto b
	}
	ab = 1
	*I(p.Add(a, v(u(c))+16)) = ab
	*I(p.Add(a, v(u(c))+12)) = 1089314
	aj = 0
	e = Fn12990(m, aa)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = aj
	*I(p.Add(a, u(e))) = 9948728
	bj = 8
	*B(p.Add(a, v(u(e))+98)) = b(bj)
	*I(p.Add(a, v(u(e))+80)) = ab
	bk = i(*B(p.Add(a, v(u(e))+107)))
	if bk&1 != 0 {
		goto u
	}
	*I(p.Add(a, v(u(e))+80)) = 2
u:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8)))
	ac = 1
	*B(p.Add(a, v(u(e))+103)) = b(ac)
	*B(p.Add(a, v(u(e))+64)) = b(ac)
	*J(p.Add(a, v(u(e))+56)) = bx
	*I(p.Add(a, u(e))) = 10115432
	bl = *I(p.Add(a, u(o)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	ad = Fn9693(m, 168, bm, 9685386)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ad == 0 {
		h = t
		goto b
	}
	ae = 0
	d = Fn12990(m, ad)
	a = m.M
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = ak
	*B(p.Add(a, v(u(d))+111)) = b(ae)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = ak
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(af)
	G = 1
	*I(p.Add(a, v(u(d))+136)) = G
	*B(p.Add(a, v(u(d))+132)) = b(G)
	*I(p.Add(a, v(u(d))+128)) = 2
	*I(p.Add(a, v(u(d))+112)) = ae
	*I(p.Add(a, v(u(d))+124)) = e
	*I(p.Add(a, v(u(d))+120)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = G
	*I(p.Add(a, u(d))) = 9832664
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	bo = i(*B(p.Add(a, v(u(e))+111)))
	bp = af | bo
	*B(p.Add(a, v(u(d))+111)) = b(bp)
	bq = 0
	*B(p.Add(a, v(u(d))+132)) = b(bq)
	br = 9754724
	*I(p.Add(a, u(d))) = br
	*I(p.Add(a, v(u(c))+12)) = d
	bs = *I(p.Add(a, u(o)))
	bt = *I(p.Add(a, base.MemoryEA(m, 9754724, 44, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i) i)(m, d, bs, c+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(c))+12))
	if bu != 0 {
		goto v
	}
	ag = bw
w:
	h = ag
	goto b
v:
	ag = 0
	goto w
}
func Fn20756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, c, l, n, o, d, e, ah, ai, G, aj, ak, al, K, q, r i
	var L, N, am, an, O, ao, s, P, ap, aq, Q, R, S, T, f, ar i
	var t, as, at, w, au, av, x, aw, ax, ay, az, U, aA, V, y, aB i
	var W, X, Y, Z, aC, aD, g, aE, z, aF, aG, A, aH, C, aI, aJ i
	var aK, aL, k, aM, aa, ab, D, aN, E, aO, ac, aP, ad, aQ, ae, aR i
	var aS, af, aT, aU, aV, aW i
	var aX, aY, F j
	ag = m.G0
	c = ag - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	n = *I(p.Add(a, v(u(l1))+36))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, v(u(l0))+36))
	if u(o-d) < u(l-n) {
		goto f
	}
	if l == n {
		goto c
	}
	e = n
g:
	ah = *I(p.Add(a, v(u(l1))+32))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	G = 2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah+ai<<(uint(G)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+e&255<<(uint(G)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ak
	Fn20757(m, l0+32, c+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = e + 1
	if l != K {
		e = K
		goto g
	}
c:
	m.G0 = c + 16
	return
f:
	q = l1 + 32
	if o == d {
		goto h
	}
	r = d ^ -1 + o
	L = 0
	N = d
i:
	am = *I(p.Add(a, v(u(l0))+32))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	O = N + r
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+an<<2+i(u(O)>>6)&67108860)), 0, 4)))
	s = *I(p.Add(a, v(u(l1))+32))
	P = *I(p.Add(a, v(u(l1))+36))
	if P != 0 {
		aa = P
		ab = s
		goto j
	}
	if s != 0 {
		goto k
	}
	ap = Fn20758(m, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l1))+36))
	if Q != 0 {
		k = Q
		goto d
	}
	R = 1
	*I(p.Add(a, v(u(l1))+40)) = R
	k = R
d:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = k
	ab = aM
j:
	D = aa + -1
	*I(p.Add(a, v(u(l1))+36)) = D
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	E = 2
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ab+aN<<(uint(E)%32)+i(u(D)>>6)&67108860)), 0, 4)))
	ac = 255
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ao+O&ac<<(uint(E)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+D&ac<<(uint(E)%32))), 0, 4))) = aP
b:
	ad = L + 1
	aQ = *I(p.Add(a, v(u(l0))+40))
	ae = *I(p.Add(a, v(u(l0))+36))
	if u(ad) < u(aQ-ae) {
		r = r + -1
		L = ad
		N = ae
		goto i
	}
h:
	if l0 == l1 {
		goto c
	}
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 2))) = h(aR)
	aS = *I(p.Add(a, v(u(l0))+44))
	af = i(u(aS) >> 1)
	*I(p.Add(a, v(u(l0))+40)) = af
	*I(p.Add(a, v(u(l0))+36)) = af
	aT = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l0))+44)) = aT
	aX = *J(p.Add(a, v(u(l1))+48))
	*J(p.Add(a, v(u(l0))+48)) = aX
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = aU
	aV = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+40)) = aV
	aY = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+32)) = aY
	aW = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 2))) = h(aW)
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = F
	goto c
a:
	return
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if S == 0 {
		goto l
	}
	T = S + -1
	*I(p.Add(a, v(u(l1))+52)) = T
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	t = *I(p.Add(a, v(u(f))+4))
	if u(ar-t) < 1024 {
		goto m
	}
	*I(p.Add(a, v(u(f))+4)) = t + 1024
	w = t
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(s+T<<2)), 0, 4))) = w
	if w != 0 {
		goto o
	}
	au = *I(p.Add(a, v(u(l1))+52))
	*I(p.Add(a, v(u(l1))+52)) = au + 1
	goto b
l:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	az = i(*B(p.Add(a, v(u(l1))+57)))
	U = i(1) << (uint(az) % 32)
	aA = *I(p.Add(a, v(u(l1))+48))
	V = i(j(U) + j(aA))
	y = Fn20704(m, ay, V)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	W = i(j(U) + j(i(-1)))
	X = y + W<<2
	Y = *I(p.Add(a, v(u(l1))+44))
	if u(Y) < 256 {
		goto e
	}
	Z = i(u(Y)>>6) & 67108860
	if Z == 0 {
		goto e
	}
	aC = *I(p.Add(a, v(u(l1))+32))
	aD = *I(p.Add(a, v(u(l1))+52))
	base.MemoryCopy(m, X+4, aC+aD<<2, Z)
e:
	g = *I(p.Add(a, v(u(l1))+60))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	z = *I(p.Add(a, v(u(g))+4))
	if u(aE-z) < 1024 {
		goto p
	}
	*I(p.Add(a, v(u(g))+4)) = z + 1024
	A = z
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = A
	if A == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+52)) = W
	*I(p.Add(a, v(u(l1))+48)) = V
	*I(p.Add(a, v(u(l1))+32)) = y
	aH = *I(p.Add(a, v(u(l1))+40))
	C = 256
	*I(p.Add(a, v(u(l1))+40)) = aH + C
	aI = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l1))+44)) = aI + C
	aJ = i(*B(p.Add(a, v(u(l1))+57)))
	aK = aJ + 1
	*B(p.Add(a, v(u(l1))+57)) = b(aK)
	aL = *I(p.Add(a, v(u(l1))+36))
	k = aL + C
	goto d
m:
	as = Fn52150(m, f, 1024)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = as
	goto n
o:
	av = *I(p.Add(a, v(u(l1))+40))
	x = 256
	*I(p.Add(a, v(u(l1))+40)) = av + x
	aw = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l1))+44)) = aw + x
	ax = *I(p.Add(a, v(u(l1))+36))
	k = ax + x
	goto d
p:
	aF = Fn52150(m, g, 1024)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = aF
	goto q
}
func Fn20970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, l, ag, ah, ai, D, c, aj, E, ak, al, F, n, o i
	var am, f, an, ao, G, ap, aq, ar, as, q, at, au, av, aw, H, ax i
	var K, ay, az, L, aA, N, aB, O, aC, aD, aE, aF, aG, aH, aI, r i
	var P, aJ, aK, s, t, Q, aL, w, aM, R, S, T, U, V, aN, W i
	var aO, g, aP, x, aQ, aR, aS, d, aT, y, X, aU, aV, z, A, Y i
	var aW, C, aX, Z, aa, ab, ac, h, aY, ad, aZ, k, a0, a1 i
	var a2, a3, a4, a5 j
	_ = aE
	ae = 0
	af = m.G0
	e = af - 64
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 936, 1))) = b(ae)
	*I(p.Add(a, v(u(l))+4)) = 140
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah == 14814388 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l))+76))
	D = 0
	c = Fn20689(m, e+16, l1, ai, D, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+36))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	F = E
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if n == al {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	f = o + 20
	an = Fn10068(m, am, c, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 116, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, G)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *I(p.Add(a, u(f)))
	if ar != 1 {
		N = q
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 4)))
	if at == 0 {
		goto j
	}
	au = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = au
	Fn52178(m, 1232, 0, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if y == X {
		goto k
	}
	aU = *I(p.Add(a, v(u(c))+16))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	z = y
	A = y * 40
l:
	Y = base.I32_div_u_s(z, i(25))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU+aV<<2+Y<<2)), 0, 4)))
	C = aW + (A - Y*1000)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 4)))
	Z = 1
	aa = i(u(aX) >> (uint(Z) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4))) = aa
	ab = z + Z
	if X != ab {
		z = ab
		A = A + 40
		goto l
	}
k:
	ac = *I(p.Add(a, u(c)))
	h = 0
	*I(p.Add(a, u(c))) = h
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ad = i(u(aY) >> 1)
	*I(p.Add(a, v(u(c))+24)) = ad
	*I(p.Add(a, v(u(c))+20)) = ad
	if ac == h {
		k = h
		goto e
	}
	Fn20692(m, c, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
	k = h
e:
	a0 = *I(p.Add(a, v(u(l1))+1024))
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 936, 1))) = b(a1)
	m.G0 = e + 64
	return k
m:
	*I(p.Add(a, u(f))) = 0
	goto d
b:
	g = *I(p.Add(a, v(u(l1))+12))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	x = *I(p.Add(a, v(u(g))+4))
	if u(aP-x) < 48 {
		goto n
	}
	*I(p.Add(a, v(u(g))+4)) = x + 48
	d = x
o:
	if d != 0 {
		goto p
	}
	k = 0
	goto e
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if r == P {
		goto q
	}
	aJ = *I(p.Add(a, v(u(c))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	s = r
	t = r * 40
r:
	Q = base.I32_div_u_s(s, i(25))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aK<<2+Q<<2)), 0, 4)))
	w = aL + (t - Q*1000)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 4)))
	R = 1
	S = i(u(aM) >> (uint(R) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = S
	T = s + R
	if P != T {
		s = T
		t = t + 40
		goto r
	}
q:
	U = *I(p.Add(a, u(c)))
	V = 0
	*I(p.Add(a, u(c))) = V
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	W = i(u(aN) >> 1)
	*I(p.Add(a, v(u(c))+24)) = W
	*I(p.Add(a, v(u(c))+20)) = W
	if U == V {
		goto b
	}
	Fn20692(m, c, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	goto b
c:
	aG = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 936, 1))) = b(aI)
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
f:
	return 0
a:
	aD = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aE = Fn20728(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto c
s:
	O = 0
	Fn52178(m, 1204, O, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
g:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 111, 1))))
	if aB&7 == 0 {
		F = n
		goto h
	}
	goto s
j:
	aw = *I(p.Add(a, v(u(l1))+12))
	H = Fn9693(m, 128, aw, 9685386)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 140, 4)))
	ay = Fn9478(m, K)
	a = m.M
	az = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	L = Fn11994(m, H, K, ay, az, 4, 3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = L
	N = L
	goto g
n:
	aQ = Fn52150(m, g, 48)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		d = aQ
		goto o
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 281474976710656
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	*I(p.Add(a, u(d))) = 10737552
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8)))
	a5 = *J(p.Add(a, v(u(l0))+20))
	aT = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = aT
	*J(p.Add(a, v(u(d))+24)) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = a4
	k = d
	goto e
}
func Fn22146(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, h, as, at, G, au, av, aw, H, J, r, K, L, ax, ay, N i
	var O, c, P, az, Q, aA, aB, aC, j, aD, s, t, aE, aF, k, R i
	var S, T, w, e, l, aG, aH, aI, aJ, U, aK, V, aL, aM, W, aN i
	var x, X, aO, Y, Z, y, aP, aQ, aa, aR, aS, aT, ab, ac, z, ad i
	var ae, aU, aV, af, ag, d, ah, aW, ai, aX, aY, aZ, n, a0, A, C i
	var a1, a2, o, D, aj, ak, f, E, q, a3, a4, a5, a6, al, a7, am i
	var a8, a9, an, ba, F, ao, bb, ap, aq, b, bc, g i
	ar = m.G0
	h = ar - 16
	m.G0 = h
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if as != 2 {
		goto e
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 302, 1))))
	if at&1 != 0 {
		goto d
	}
e:
	G = 0
	au = *I(p.Add(a, v(u(l0))+68))
	av = Fn26184(m, au, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+68))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if J == 0 {
		c = G
		goto f
	}
	r = H + 4
	K = 0
	L = J
g:
	ax = Fn26183(m, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = K + ax
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if O != 0 {
		r = r + 4
		K = N
		L = O
		goto g
	}
	c = N << 2
f:
	P = Fn28304(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if P == 0 {
		b = c
		goto b
	}
	*I(p.Add(a, v(u(l0))+104)) = P
	Q = Fn28304(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if Q == 0 {
		b = c
		goto b
	}
	*I(p.Add(a, v(u(l0))+112)) = Q
	aB = m.G1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+380)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	s = *I(p.Add(a, v(u(j))+4))
	t = (c + 11) & -8
	if u(aD-s) < u(t) {
		goto h
	}
	*I(p.Add(a, v(u(j))+4)) = s + t
	k = s
i:
	if k != 0 {
		goto j
	}
	b = c + 4
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = b
	Fn52178(m, 1037, 1024, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = h + 16
	return g
d:
	y = 0
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if aP == y {
		g = y
		goto c
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 303, 1))))
	if aQ&1 != 0 {
		g = y
		goto c
	}
	aa = 0
	aR = *I(p.Add(a, v(u(l0))+72))
	aS = Fn26184(m, aR, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		g = aa
		goto c
	}
	ab = *I(p.Add(a, v(u(l0))+72))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac != 0 {
		goto k
	}
	d = 0
l:
	ah = Fn28304(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ah == 0 {
		b = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+108)) = ah
	ai = Fn28304(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ai == 0 {
		b = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = ai
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	A = *I(p.Add(a, v(u(n))+4))
	C = (d + 11) & -8
	if u(a0-A) < u(C) {
		goto m
	}
	*I(p.Add(a, v(u(n))+4)) = A + C
	o = A
n:
	if o != 0 {
		goto o
	}
	b = d + 4
	goto b
a:
	return 0
h:
	aE = Fn52150(m, j, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = aE
	goto i
j:
	*I(p.Add(a, v(u(l0))+76)) = k
	R = 0
	S = *I(p.Add(a, v(u(l0))+68))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if T == R {
		Y = k
		Z = R
		goto p
	}
	w = S + 4
	e = T
	l = 0
q:
	aG = Fn26183(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		x = l
		goto r
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 108, 4)))
	U = m.T0[aJ].(func(*base.Module, i) i)(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = Fn28304(m, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if V == 0 {
		b = U
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+76))
	W = l << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+W)), 0, 4))) = e
	aN = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+W)), 0, 4))) = V
	x = l + 1
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if X != 0 {
		w = w + 4
		e = X
		l = x
		goto q
	}
	aO = *I(p.Add(a, v(u(l0))+76))
	Y = aO
	Z = x
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+Z<<2)), 0, 4))) = 0
	goto d
k:
	z = ab + 4
	ad = 0
	ae = ac
s:
	aU = Fn26183(m, ae)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = ad + aU
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ag != 0 {
		z = z + 4
		ad = af
		ae = ag
		goto s
	}
	d = af << 2
	goto l
m:
	a1 = Fn52150(m, n, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = a1
	goto n
o:
	*I(p.Add(a, v(u(l0))+80)) = o
	D = 0
	aj = *I(p.Add(a, v(u(l0))+72))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ak == D {
		ap = o
		aq = D
		goto t
	}
	f = ak
	E = aj + 4
	q = 0
u:
	a3 = Fn26183(m, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		F = q
		goto v
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 108, 4)))
	al = m.T0[a6].(func(*base.Module, i) i)(m, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	am = Fn28304(m, al)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if am == 0 {
		b = al
		goto b
	}
	a9 = *I(p.Add(a, v(u(l0))+80))
	an = q << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+an)), 0, 4))) = f
	ba = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba+an)), 0, 4))) = am
	F = q + 1
v:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ao != 0 {
		f = ao
		E = E + 4
		q = F
		goto u
	}
	bb = *I(p.Add(a, v(u(l0))+80))
	ap = bb
	aq = F
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+aq<<2)), 0, 4))) = 0
	g = D
	goto c
}
func Fn23424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, U, V, aO, W, aP, k, B, X, C, D, s, Y, Z, aQ, aa i
	var aR, ab, aS, ac, f, t, l, E, g, F, b, c, h, ad, w, ae i
	var x, G, y, af, ag, aT, ah, aU, aV, H, aW, j, ai, aX, aY, aj i
	var aZ, ak, a0, al, a1, am, a2, an, a3, ao, a4, ap, a5, aq, a6, ar i
	var a7, as, a8, at, a9, au, ba, n, z, J, K, o, L, av, aw, ax i
	var N, O, P, q, Q, R, S, ay, az, aA, bb, A, aB, aC, aD, aE i
	var bc, aF, aG, aH, aI, aJ, r, aK, bd, be, T, aL, aM, bf, aN, bg i
	var d i
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto a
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
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 132, 4)))
	o = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	if u(K) < u(L) {
		goto n
	}
	if u(K) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(l0))+4)) = n
	if u(L) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = n
b:
	av = l0 + 12
	if av == l1 {
		d = e
		goto a
	}
	aw = 8
	N = l0 + aw
	P = aw
	Q = av
	S = 0
	ax = N
	O = P
	q = Q
	R = S
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 132, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	if u(bb) <= u(az) {
		aH = R
		goto g
	}
	A = O
	aB = aA
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A+4)), 0, 4))) = aB
	if A != 0 {
		goto q
	}
	aF = l0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = ay
	aG = R + 1
	if aG != 8 {
		aH = aG
		goto g
	}
	return base.B2i32(q+4 == l1)
a:
	return d
c:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 132, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	if u(be) <= u(bd) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aK
	*I(p.Add(a, u(ac))) = r
	T = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 132, 4)))
	aM = *I(p.Add(a, v(u(l0))+4))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 132, 4)))
	if u(bf) <= u(aL) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aM
	*I(p.Add(a, v(u(l0))+4)) = T
	aN = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 132, 4)))
	if u(bg) <= u(aL) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aN
	*I(p.Add(a, u(l0))) = T
	return 1
h:
	r = f
	goto c
m:
	b = l0 + 4
	c = l0 + 8
	h = l0 + 12
	ad = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	if u(G) < u(af) {
		goto s
	}
	if u(ae) < u(G) {
		goto t
	}
	j = w
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 132, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 132, 4)))
	if u(aY) <= u(aX) {
		goto f
	}
	*I(p.Add(a, u(c))) = ai
	*I(p.Add(a, u(h))) = j
	aj = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	ak = *I(p.Add(a, u(b)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	if u(a0) <= u(aZ) {
		goto f
	}
	*I(p.Add(a, u(b))) = aj
	*I(p.Add(a, u(c))) = ak
	al = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 132, 4)))
	am = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 132, 4)))
	if u(a2) <= u(a1) {
		goto f
	}
	*I(p.Add(a, u(l0))) = al
	*I(p.Add(a, u(b))) = am
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 132, 4)))
	ao = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 132, 4)))
	if u(a4) <= u(a3) {
		goto e
	}
	*I(p.Add(a, u(h))) = an
	*I(p.Add(a, u(ad))) = ao
	ap = *I(p.Add(a, u(h)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 132, 4)))
	aq = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 132, 4)))
	if u(a6) <= u(a5) {
		goto e
	}
	*I(p.Add(a, u(c))) = ap
	*I(p.Add(a, u(h))) = aq
	ar = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 132, 4)))
	as = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 132, 4)))
	if u(a8) <= u(a7) {
		goto e
	}
	*I(p.Add(a, u(b))) = ar
	*I(p.Add(a, u(c))) = as
	at = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 132, 4)))
	au = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 132, 4)))
	if u(ba) <= u(a9) {
		goto e
	}
	*I(p.Add(a, u(l0))) = at
	*I(p.Add(a, u(b))) = au
e:
	return 1
l:
	ac = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	g = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	if u(E) < u(F) {
		goto u
	}
	if u(E) <= u(t) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = f
	if u(F) <= u(t) {
		r = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	r = l
	goto c
k:
	k = l1 + -4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 132, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	s = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	if u(D) < u(Y) {
		goto v
	}
	if u(D) <= u(X) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, u(k))) = C
	Z = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 132, 4)))
	aa = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 132, 4)))
	if u(aR) <= u(aQ) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aa
	*I(p.Add(a, u(l0))) = Z
	return 1
j:
	U = l1 + -4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 132, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 132, 4)))
	if u(aP) <= u(aO) {
		d = e
		goto a
	}
	*I(p.Add(a, u(l0))) = V
	*I(p.Add(a, u(U))) = W
	return 1
v:
	if !(u(D) <= u(X)) {
		*I(p.Add(a, u(l0))) = B
		*I(p.Add(a, u(k))) = s
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = C
	ab = *I(p.Add(a, u(k)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 132, 4)))
	if u(Y) <= u(aS) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(k))) = s
	return 1
u:
	if u(E) <= u(t) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, u(l0))) = f
x:
	r = g
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = l
	if u(F) <= u(t) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = f
	goto x
s:
	if u(G) <= u(ae) {
		goto y
	}
	*I(p.Add(a, u(l0))) = w
z:
	*I(p.Add(a, u(c))) = y
	j = y
	goto d
t:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, u(c))) = x
	ag = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	ah = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 132, 4)))
	if u(aU) <= u(aT) {
		j = x
		goto d
	}
	*I(p.Add(a, u(l0))) = ag
	*I(p.Add(a, u(b))) = ah
	aV = *I(p.Add(a, u(c)))
	j = aV
	goto d
y:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(b))) = y
	H = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 132, 4)))
	if u(af) <= u(aW) {
		j = H
		goto d
	}
	*I(p.Add(a, u(b))) = H
	goto z
n:
	if !(u(K) <= u(z)) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = n
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = J
	if u(L) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = n
	goto b
A:
	d = 1
	goto a
g:
	aI = 4
	aJ = q + aI
	if aJ != l1 {
		N = q
		P = O + aI
		Q = aJ
		S = aH
		ax = N
		O = P
		q = Q
		R = S
		goto o
	}
	goto A
i:
	aF = aD + 4
	goto r
q:
	aC = A + -4
	aD = aC + l0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 132, 4)))
	if u(az) < u(bc) {
		A = aC
		aB = aE
		goto p
	}
	goto i
	goto i
}
func Fn24450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, e, x, g, R, l, S, T, U, c, V, W, X, Y, n, o i
	var Z, y, z, h, aa, ab, A, ac, B, ad, q, C, D, ae, af, ag i
	var ah, ai, aj, ak, al, E, am, an, ao, ap, F, G, aq, r, H, ar i
	var as, at, K, d, L, f, au, N, av, s, aw, t, O, w, b, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, P i
	var k i
	var a3 j
	_, _ = X, an
	Q = m.G0
	e = Q - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(x) < 2 {
		s = x
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(R-l) < 16 {
		goto g
	}
	*I(p.Add(a, v(u(g))+4)) = l + 16
	c = l
h:
	if c == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	V = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(c))) = V
i:
	W = *I(p.Add(a, v(u(l2))+8))
	X = Fn24453(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l2))+8))
	if n < 1 {
		F = n
		goto j
	}
	o = n
k:
	Z = *I(p.Add(a, v(u(l2))+4))
	y = o + -1
	z = y << 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Z+z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 56, 4)))
	A = m.T0[ab].(func(*base.Module, i) i)(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 9 < u(A) {
		goto l
	}
	if i(1)<<(uint(A)%32)&515 != 0 {
		goto e
	}
l:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if B == 0 {
		goto e
	}
	ad = *I(p.Add(a, v(u(c))+4))
	q = ad
	C = B << 2
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, u(h)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 56, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ag == ak {
		goto n
	}
	E = C + -4
	if E != 0 {
		q = q + 4
		C = E
		goto m
	}
e:
	am = *I(p.Add(a, v(u(l2))+4))
	an = Fn24382(m, c, am+z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
n:
	if 1 < u(o) {
		o = y
		goto k
	}
	ap = *I(p.Add(a, v(u(l2))+8))
	F = ap
j:
	if F == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l2))+8)) = 0
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if G == 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(c))+4))
	r = aq
	H = G << 2
p:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = ar
	as = Fn24382(m, l2, e+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l2))+8))
	if K == 1 {
		goto c
	}
	d = *I(p.Add(a, v(u(l2))+4))
	L = K << 2
	f = L + -4
	if f != 4 {
		goto q
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = base.I64_rotl(a3, j(32))
c:
	N = H + -4
	if N != 0 {
		r = r + 4
		H = N
		goto p
	}
	av = *I(p.Add(a, v(u(l2))+8))
	s = av
f:
	if s == 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(l2))+4))
	t = aw
	O = s << 2
r:
	w = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ax = Fn21322(m, b, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		k = w
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, b, l0+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(b)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 24, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, b, l0+56)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(b)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 28, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, b, l0+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	m.T0[aJ].(func(*base.Module, i, i))(m, b, l0+72)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(b)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 36, 4)))
	m.T0[aM].(func(*base.Module, i, i))(m, b, l0+84)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(b)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 4)))
	m.T0[aP].(func(*base.Module, i, i))(m, b, l0+76)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, u(b)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 44, 4)))
	m.T0[aS].(func(*base.Module, i, i))(m, b, l0+88)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, u(b)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 48, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i, i) i)(m, b, l1, l0+36, l0+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		k = w
		goto d
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aZ = *I(p.Add(a, u(b)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 52, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i) i)(m, b, aY)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		k = w
		goto d
	}
	P = O + -4
	if P != 0 {
		t = t + 4
		O = P
		goto r
	}
b:
	k = 0
d:
	m.G0 = e + 16
	return k
g:
	S = Fn52150(m, g, 16)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		c = S
		goto h
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4)))
	if f == 0 {
		goto s
	}
	base.MemoryCopy(m, d+L-f, d, f)
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = au
	goto c
}
func Fn25712(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var ao, c, ap, aq, ar, as, at, au, av, aw, h, F, k, G, H, o i
	var q, ax, r, s, K, t, g, L, N, w, ay, az, x, aA, O, P i
	var aB, aC, Q, y, z, R, S, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, A, T, l, U, aP, V, W, C, X, aQ, Y, n, aR i
	var Z, aS, aT, aa, ab, D, ac, aU, aV, ad, aW, aX, aY, aZ, a0, a1 i
	var E, a2, ae, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, af, bh, bi, e, bj, bk, bl, bm, bn, bo, ag, bp, bq, f, br i
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, d i
	var ah, bN, ai, aj, bO, ak, al, am, an, bP, bQ j
	_, _, _, _ = aY, a5, be, bm
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 116, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 12 {
		goto f
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 672, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	F = h + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if av == 14 {
		goto g
	}
	if k == 0 {
		goto b
	}
	G = h
	H = F
	o = k
h:
	q = Fn25712(m, l0, o, l2, c+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if r == 0 {
		d = q
		goto c
	}
	if r == o {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = r
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if K != 0 {
		G = s
		H = s + 4
		o = K
		goto h
	}
b:
	*I(p.Add(a, u(l3))) = l1
j:
	d = 0
c:
	m.G0 = c + 16
	return d
k:
	bM = i(*B(p.Add(a, v(u(c))+3)))
	if bM != 0 {
		d = 0
		goto c
	}
	goto b
d:
	d = 1
	goto c
f:
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 116, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 2 {
		goto b
	}
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 672, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 43 {
		goto l
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if aO != 1 {
		an = l2
		goto m
	}
	A = *I(p.Add(a, v(u(l1))+168))
	if A != 0 {
		goto n
	}
	am = 0
o:
	an = am | l2
m:
	aW = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 668, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(l1))+116))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	E = Fn25712(m, l0, a1, an, c+4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if E != 0 {
		d = E
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ae == 0 {
		d = E
		goto c
	}
	a3 = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 668, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		a7 = *I(p.Add(a, v(u(l1))+116))
		*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4))) = ae
		goto b
	}
a:
	return 0
g:
	t = l1 + 164
	if k == 0 {
		goto p
	}
	g = t
	L = h
	N = F
	w = k
q:
	ay = Fn25712(m, l0, w, l2, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x != 0 {
		goto r
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	O = aA + -1
	*I(p.Add(a, v(u(l1))+172)) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O == 0 {
		Q = t
		goto s
	}
	aC = *I(p.Add(a, v(u(l1))+168))
	if aC != P {
		goto t
	}
	Q = g
s:
	*I(p.Add(a, v(u(l1))+168)) = Q
t:
	*I(p.Add(a, u(g))) = aB
	y = g
u:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if R != 0 {
		g = y
		L = z
		N = z + 4
		w = R
		goto q
	}
p:
	S = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	switch aD {
	case 0:
		d = S
		goto c
	case 1:
		goto v
	default:
		goto b
	}
r:
	if x == w {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = x
w:
	y = L
	goto u
v:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	*I(p.Add(a, u(l3))) = aF
	d = S
	goto c
l:
	a8 = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 672, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 1 {
		goto b
	}
	bc = *I(p.Add(a, u(l1)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 668, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 280, 4)))
	e = m.T0[bi].(func(*base.Module, i) i)(m, af)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, u(l1)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 668, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l1))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 280, 4)))
	f = m.T0[bq].(func(*base.Module, i) i)(m, ag)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(bs)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 116, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, e)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 1 {
		goto e
	}
	bx = *I(p.Add(a, u(e)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 188, 4)))
	bP = m.T0[by].(func(*base.Module, i) j)(m, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if bP&l2 != 0 {
		goto e
	}
	bA = Fn25729(m, l0, e, f, c+3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto d
	}
	bC = i(*B(p.Add(a, v(u(c))+3)))
	if bC != 0 {
		goto j
	}
e:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 116, 4)))
	bF = m.T0[bE].(func(*base.Module, i) i)(m, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 1 {
		goto b
	}
	bH = *I(p.Add(a, u(f)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 188, 4)))
	bQ = m.T0[bI].(func(*base.Module, i) j)(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bQ&l2 != 0 {
		goto b
	}
	bK = Fn25729(m, l0, f, e, c+3)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto k
	}
	goto d
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if T == 0 {
		goto x
	}
	l = *I(p.Add(a, v(u(l1))+172))
	U = T + l*88
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	if V < l {
		goto y
	}
	W = V
z:
	C = U + 4
	X = W - l + 1
	ah = 0
A:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 8)))
	ai = bN | ah
	Y = X + -1
	if Y != 0 {
		C = C + 88
		X = Y
		ah = ai
		goto A
	}
	al = ai
B:
	am = al
	goto o
x:
	n = *I(p.Add(a, v(u(l1))+172))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	Z = aR + n<<2
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	if aa < n {
		goto C
	}
	ab = aa
D:
	D = Z
	ac = ab - n + 1
	aj = 0
E:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 48, 8)))
	ak = bO | aj
	ad = ac + -1
	if ad != 0 {
		D = D + 4
		ac = ad
		aj = ak
		goto E
	}
	al = ak
	goto B
y:
	W = l
	goto z
C:
	ab = n
	goto D
}
func Fn26054(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, b, x, ao, Q, ap, aq, ar, as, at, R, au, k, y, z, A i
	var B, av, C, c, S, f, h, T, U, V, W, aw, X, ax, ay, az i
	var aA, aB, aC, aD, Y, aE, aF, aG, aH, aI, aJ, aK, aL, aM, Z, aN i
	var aa, aO, aP, l, ab, s, aQ, ac, q, aR, t, aS, ad, aT, aU, aV i
	var ae, aW, aX, r, E, F, G, af, ag, aY, aZ, a0, a1, a2, a3, ah i
	var w i
	var a4, a5, a6, a7, g, e, n, o, ai, aj, H, ak, K, L, al, N j
	var am, O, P, a8, a9 j
	var ba, bb, bc, bd, be, bf, bg, bh d
	_, _, _ = as, aK, a2
	an = m.G0
	b = an - 64
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if x == 0 {
		goto f
	}
	ao = *I(p.Add(a, v(u(l0))+24))
	Q = 40
	base.MemoryCopy(m, b+24, ao+x*Q+-40, Q)
	*I(p.Add(a, v(u(l0))+28)) = x + -1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	Fn25976(m, ap, aq<<1, a4, a5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn26055(m, l0+4, b+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = 3
b:
	m.G0 = b + 64
	return w
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if R != au {
		goto g
	}
	w = 0
	goto b
a:
	return 0
g:
	k = l0 + 48
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	B = Fn26076(m, k, z, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+36))
	if B != 0 {
		goto h
	}
	c = A
i:
	S = C + c<<4
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = a7
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	if B != 0 {
		goto j
	}
	f = z
k:
	*I(p.Add(a, v(u(b))+24)) = f
	h = *I(p.Add(a, v(u(l0))+44))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	U = 5
	V = T + c<<(uint(U)%32)
	g = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	e = *J(p.Add(a, u(V)))
	*J(p.Add(a, v(u(b))+48)) = e
	*J(p.Add(a, v(u(b))+40)) = g
	*J(p.Add(a, v(u(b))+32)) = e
	W = T + f<<(uint(U)%32)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	o = *J(p.Add(a, u(W)))
	ai = e & o
	if ai == o {
		goto c
	}
	if ai == e {
		goto c
	}
	aj = e & n
	if aj == n {
		goto c
	}
	if aj != e {
		goto l
	}
c:
	H = n | o
	if g&H != 0 {
		goto m
	}
	aw = *I(p.Add(a, u(l0)))
	X = C + f<<4
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 304, 4)))
	bc = Fn26053(m, aw, o, n, ba, bb, h, ax+f*56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+36))
	*D(p.Add(a, base.MemoryEA(m, v(u(az+c<<4)), 0, 8))) = bc
	ak = e | H
	*J(p.Add(a, v(u(b))+48)) = ak
	O = ak
	P = g
e:
	aK = Fn26080(m, k, f, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+44))
	Z = c << 1
	Fn25976(m, aM, Z, O, P)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+44))
	aO = Fn26056(m, aa, k)
	a = m.M
	if aO != 0 {
		goto n
	}
	aP = m.G0
	l = aP - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = f
	ab = l0 + 88
	s = Fn26079(m, ab, l)
	a = m.M
	if s == 0 {
		goto d
	}
	aQ = *I(p.Add(a, u(l)))
	ac = s
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if q == 0 {
		goto p
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if aR == aQ {
		ac = q
		goto o
	}
p:
	if s == q {
		goto d
	}
	t = s
q:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if aS != c {
		goto r
	}
	Fn26083(m, l+4, ab, t)
	a = m.M
d:
	m.G0 = l + 16
	aT = *I(p.Add(a, v(u(l0))+44))
	Fn25976(m, aT, Z, e, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+36))
	ae = aV + c<<4
	a8 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+8)), 0, 8))) = a9
	aW = Fn26080(m, k, c, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto s
	}
	r = l0 + 124
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	G = *I(p.Add(a, u(r)))
	af = (F-G)>>2 + -1
	if E != af {
		goto t
	}
	*I(p.Add(a, v(u(r))+4)) = F + -4
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4))) = -1
s:
	aY = Fn26054(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	w = aY
	goto b
h:
	c = z
	goto i
j:
	f = A
	goto k
l:
	L = n | o
	if e&L != 0 {
		goto v
	}
	aD = *I(p.Add(a, u(l0)))
	Y = C + f<<4
	be = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 304, 4)))
	bg = Fn26053(m, aD, o, n, be, bf, h, aE+f*56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+36))
	*D(p.Add(a, base.MemoryEA(m, v(u(aG+c<<4)), 8, 8))) = bg
	al = g | L
	*J(p.Add(a, v(u(b))+56)) = al
	am = al
w:
	O = e
	P = am
	goto e
m:
	K = H&(g^-1) | e
	*J(p.Add(a, v(u(b))+48)) = K
	aA = *I(p.Add(a, u(l0)))
	bd = Fn26045(m, aA, K, h, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l0))+36))
	*D(p.Add(a, base.MemoryEA(m, v(u(aC+c<<4)), 0, 8))) = bd
	O = K
	P = g
	goto e
v:
	N = g | L&(e^-1)
	*J(p.Add(a, v(u(b))+56)) = N
	aH = *I(p.Add(a, u(l0)))
	bh = Fn26045(m, aH, N, h, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(l0))+36))
	*D(p.Add(a, base.MemoryEA(m, v(u(aJ+c<<4)), 8, 8))) = bh
	am = N
	goto w
n:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 308, 4)))
	Fn26044(m, l0, c, 0, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn26055(m, l0+4, b+24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if B != 0 {
		goto x
	}
	ah = 1
y:
	w = ah
	goto b
r:
	ad = *I(p.Add(a, u(t)))
	if ad != q {
		t = ad
		goto q
	}
	goto d
t:
	*I(p.Add(a, v(u(r))+4)) = F + -4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G+af<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(G+0)), 0, 4))) = ag
	Fn26052(m, r, E)
	a = m.M
	goto u
x:
	ah = 2
	goto y
}
func Fn26517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, c, R, q, S, k, T, r, U, V, W, f, X, Y, Z, x i
	var aa, ab, l, ac, ad, ae, af, ag, n, ah, s, ai, aj, ak, g, y i
	var al, am, an, z, A, C, ao, ap, aq, d, ar, D, as, at, o, au i
	var av, aw, E, ax, F, ay, G, t, w, az, H, K, L, aA, e, aB i
	var aC, aD, aE, N, aF, aG, O, aH, aI, aJ, aK, aL, aM, P, aN, h i
	var aO, aP, aQ j
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = c + 4
	R = m.G1
	q = R + 380
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	r = *I(p.Add(a, v(u(k))+4))
	if u(T-r) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(k))+4)) = r + 8
	f = r
e:
	if f != 0 {
		goto f
	}
	X = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 0
g:
	if l3 < 1 {
		goto c
	}
	x = l3
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 272, 4)))
	l = m.T0[ab].(func(*base.Module, i, i) i)(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
	h = 0
b:
	m.G0 = c + 16
	return h
d:
	U = Fn52150(m, k, 8)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		f = U
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l2
	Y = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f
	Z = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = Z + 1
	goto g
c:
	A = 0
	C = Fn9798(m, 224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if C == 0 {
		h = A
		goto b
	}
	ap = *I(p.Add(a, v(u(c))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	d = Fn19151(m, C, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10007556
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4))) = 2147483647
	D = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(d))+212)) = D
	as = *I(p.Add(a, u(q)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	o = Fn11998(m, at, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto j
	}
	*I(p.Add(a, v(u(d))+116)) = o
	F = *I(p.Add(a, v(u(c))+4))
	ay = *I(p.Add(a, v(u(c))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if F == G {
		goto k
	}
	t = o
	w = F
l:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = az
	H = *I(p.Add(a, u(w)))
	if H != G {
		t = t + 4
		w = H
		goto l
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 8)))
	*J(p.Add(a, v(u(d))+56)) = aP
	L = 64
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 1))) = b(aA)
	e = *I(p.Add(a, u(o)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 192, 4)))
	*I(p.Add(a, v(u(d))+192)) = aB
	aC = *I(p.Add(a, v(u(e))+188))
	*I(p.Add(a, v(u(d))+188)) = aC
	aD = i(*B(p.Add(a, v(u(e))+109)))
	*B(p.Add(a, v(u(d))+109)) = b(aD)
	aE = i(*B(p.Add(a, v(u(e))+105)))
	*B(p.Add(a, v(u(d))+105)) = b(aE)
	N = i(*B(p.Add(a, v(u(e))+170)))
	*B(p.Add(a, v(u(d))+170)) = b(N)
	aF = N ^ 1
	*B(p.Add(a, v(u(d))+198)) = b(aF)
	aG = i(*B(p.Add(a, v(u(e))+98)))
	*B(p.Add(a, v(u(d))+98)) = b(aG)
	aQ = *J(p.Add(a, v(u(e))+44))
	*J(p.Add(a, v(u(d))+44)) = aQ
	O = 52
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 4))) = aH
	aI = *I(p.Add(a, v(u(e))+80))
	*I(p.Add(a, v(u(d))+80)) = aI
	aJ = i(*B(p.Add(a, v(u(e))+104)))
	*B(p.Add(a, v(u(d))+104)) = b(aJ)
	aK = i(*B(p.Add(a, v(u(e))+107)))
	*B(p.Add(a, v(u(d))+107)) = b(aK)
	*I(p.Add(a, u(c))) = d
	aL = Fn25644(m, l1+200, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		h = A
		goto b
	}
	P = *I(p.Add(a, u(c)))
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 103, 1))) = b(aN)
	h = P
	goto b
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 756, 4)))
	m.T0[ae].(func(*base.Module, i))(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(q)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	s = *I(p.Add(a, v(u(n))+4))
	if u(ah-s) < 8 {
		goto m
	}
	*I(p.Add(a, v(u(n))+4)) = s + 8
	g = s
n:
	if g != 0 {
		goto o
	}
	y = 0
	al = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = y
	h = y
	goto b
m:
	ai = Fn52150(m, n, 8)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		g = ai
		goto n
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	am = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = g
	an = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = an + 1
	z = x + -1
	if z != 0 {
		x = z
		goto h
	}
	goto c
j:
	av = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9948048
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))))
	if aw != 1 {
		goto p
	}
	E = 0
	*I(p.Add(a, v(u(d))+36)) = E
	*B(p.Add(a, v(u(d))+40)) = b(E)
	ax = *I(p.Add(a, v(u(d))+24))
	Fn9058(m, ax)
	a = m.M
	*J(p.Add(a, v(u(d))+24)) = 0
p:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
}
func Fn26611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, U, V, aO, W, aP, k, B, X, C, D, s, Y, Z, aQ, aa i
	var aR, ab, aS, ac, f, t, l, E, g, F, b, c, h, ad, w, ae i
	var x, G, y, af, ag, aT, ah, aU, aV, H, aW, j, ai, aX, aY, aj i
	var aZ, ak, a0, al, a1, am, a2, an, a3, ao, a4, ap, a5, aq, a6, ar i
	var a7, as, a8, at, a9, au, ba, n, z, J, K, o, L, av, aw, ax i
	var N, O, P, q, Q, R, S, ay, az, aA, bb, A, aB, aC, aD, aE i
	var bc, aF, aG, aH, aI, aJ, r, aK, bd, be, T, aL, aM, bf, aN, bg i
	var d i
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto a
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
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 4)))
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 168, 4)))
	o = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	if L < K {
		goto n
	}
	if z <= K {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(l0))+4)) = n
	if z <= L {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = n
b:
	av = l0 + 12
	if av == l1 {
		d = e
		goto a
	}
	aw = 8
	N = l0 + aw
	P = aw
	Q = av
	S = 0
	ax = N
	O = P
	q = Q
	R = S
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 168, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 168, 4)))
	if az <= bb {
		aH = R
		goto g
	}
	A = O
	aB = aA
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A+4)), 0, 4))) = aB
	if A != 0 {
		goto q
	}
	aF = l0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = ay
	aG = R + 1
	if aG != 8 {
		aH = aG
		goto g
	}
	return base.B2i32(q+4 == l1)
a:
	return d
c:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 168, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 168, 4)))
	if bd <= be {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aK
	*I(p.Add(a, u(ac))) = r
	T = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 168, 4)))
	aM = *I(p.Add(a, v(u(l0))+4))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 168, 4)))
	if aL <= bf {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aM
	*I(p.Add(a, v(u(l0))+4)) = T
	aN = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 168, 4)))
	if aL <= bg {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aN
	*I(p.Add(a, u(l0))) = T
	return 1
h:
	r = f
	goto c
m:
	b = l0 + 4
	c = l0 + 8
	h = l0 + 12
	ad = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 168, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 168, 4)))
	if af < G {
		goto s
	}
	if G < ae {
		goto t
	}
	j = w
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 168, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4)))
	if aX <= aY {
		goto f
	}
	*I(p.Add(a, u(c))) = ai
	*I(p.Add(a, u(h))) = j
	aj = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 168, 4)))
	ak = *I(p.Add(a, u(b)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 168, 4)))
	if aZ <= a0 {
		goto f
	}
	*I(p.Add(a, u(b))) = aj
	*I(p.Add(a, u(c))) = ak
	al = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 168, 4)))
	am = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 168, 4)))
	if a1 <= a2 {
		goto f
	}
	*I(p.Add(a, u(l0))) = al
	*I(p.Add(a, u(b))) = am
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 168, 4)))
	ao = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 168, 4)))
	if a3 <= a4 {
		goto e
	}
	*I(p.Add(a, u(h))) = an
	*I(p.Add(a, u(ad))) = ao
	ap = *I(p.Add(a, u(h)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 168, 4)))
	aq = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 168, 4)))
	if a5 <= a6 {
		goto e
	}
	*I(p.Add(a, u(c))) = ap
	*I(p.Add(a, u(h))) = aq
	ar = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 168, 4)))
	as = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 168, 4)))
	if a7 <= a8 {
		goto e
	}
	*I(p.Add(a, u(b))) = ar
	*I(p.Add(a, u(c))) = as
	at = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 168, 4)))
	au = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 168, 4)))
	if a9 <= ba {
		goto e
	}
	*I(p.Add(a, u(l0))) = at
	*I(p.Add(a, u(b))) = au
e:
	return 1
l:
	ac = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 168, 4)))
	g = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	if F < E {
		goto u
	}
	if t <= E {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = f
	if t <= F {
		r = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	r = l
	goto c
k:
	k = l1 + -4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 168, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 168, 4)))
	s = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 168, 4)))
	if Y < D {
		goto v
	}
	if X <= D {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, u(k))) = C
	Z = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 168, 4)))
	aa = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	if aQ <= aR {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aa
	*I(p.Add(a, u(l0))) = Z
	return 1
j:
	U = l1 + -4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 168, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 168, 4)))
	if aO <= aP {
		d = e
		goto a
	}
	*I(p.Add(a, u(l0))) = V
	*I(p.Add(a, u(U))) = W
	return 1
v:
	if !(X <= D) {
		*I(p.Add(a, u(l0))) = B
		*I(p.Add(a, u(k))) = s
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = C
	ab = *I(p.Add(a, u(k)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 168, 4)))
	if aS <= Y {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(k))) = s
	return 1
u:
	if t <= E {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, u(l0))) = f
x:
	r = g
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = l
	if t <= F {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = f
	goto x
s:
	if ae <= G {
		goto y
	}
	*I(p.Add(a, u(l0))) = w
z:
	*I(p.Add(a, u(c))) = y
	j = y
	goto d
t:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, u(c))) = x
	ag = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 168, 4)))
	ah = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 168, 4)))
	if aT <= aU {
		j = x
		goto d
	}
	*I(p.Add(a, u(l0))) = ag
	*I(p.Add(a, u(b))) = ah
	aV = *I(p.Add(a, u(c)))
	j = aV
	goto d
y:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(b))) = y
	H = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 168, 4)))
	if aW <= af {
		j = H
		goto d
	}
	*I(p.Add(a, u(b))) = H
	goto z
n:
	if !(z <= K) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = n
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = J
	if z <= L {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = n
	goto b
A:
	d = 1
	goto a
g:
	aI = 4
	aJ = q + aI
	if aJ != l1 {
		N = q
		P = O + aI
		Q = aJ
		S = aH
		ax = N
		O = P
		q = Q
		R = S
		goto o
	}
	goto A
i:
	aF = aD + 4
	goto r
q:
	aC = A + -4
	aD = aC + l0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 168, 4)))
	if bc < az {
		A = aC
		aB = aE
		goto p
	}
	goto i
	goto i
}
func Fn26889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var dH, t, Q, dI, dJ, dK, dL, bE, c, bF, bG, w, bH, dM, dN, dO i
	var bI, dP, dQ, dR, dS, aq, bJ, R, bK, dT, ar, bL, as, dU, dV, dW i
	var dX, at, bM, S, bN, dY, au, bO, av, dZ, d0, d1, d2, aw, d3, T i
	var bP, V, bQ, d4, ax, bR, ay, d5, d6, d7, d8, az, bS, W, bT, d9 i
	var aA, bU, aB, ea, eb, ec, ed, aC, bV, X, bW, ee, aD, bX, aE, ef i
	var eg, eh, ei, aF, ej, Y, bY, Z, bZ, ek, aG, b0, aH, el, em, en i
	var eo, aI, b1, aa, b2, ep, aJ, b3, aK, eq, er, es, et, l, eu, b4 i
	var b5, aL, aM, b6, b7, aN, aO, b8, aP, aQ, aR, b9, ca, r, o, ab i
	var cb, aS, cc, cd, ce, cf, aT, ac, cg, x, aU, ad, aV, ch, ci, aW i
	var cj, ae, aX, ev, ew, n, ex, ck, cl, aY, aZ, cm, cn, a0, a1, co i
	var a2, a3, a4, cp, cq, s, q, af, cr, a5, cs, ct, cu, cv, a6, ag i
	var cw, y, a7, ah, a8, cx, cy, a9, cz, ai, ba, ey, ez, bb, cA, aj i
	var cB, eA, bc, cC, bd, eB, eC, eD, eE, be, eF, ak, cD, al, cE, eG i
	var bf, cF, bg, eH, eI, eJ, eK, bh, eL, eM, am, eN, bi, an, eO, bj i
	var cG, eP, eQ, eR, bk, cH, ao, cI, eS, bl, cJ, bm, eT, eU, eV, eW i
	var eX, bn, cK, ap, cL, eY, bo, cM, bp, eZ, e0, e1, f, e, g i
	var cN, z, cO, cP, cQ, bq, cR, cS, A, cT, cU, cV, br, cW, cX, bs j
	var C, cY, cZ, c0, bt, c1, c2, E, c3, c4, c5, bu, c6, c7, F, c8 j
	var c9, da, bv, db, dc, bw, G, dd, de, df, bx, dg, dh, K, di, dj j
	var dk, by, dl, dm, L, dn, do, dp, bz, dq, dr, bA, N, ds, dt, du j
	var bB, dv, dw, O, dx, dy, dz, bC, dA, dB, P, dC, dD, dE, bD, dF j
	var dG j
	var e2, e3 d
	dH = m.G0
	t = dH - 16
	m.G0 = t
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l4 == 17 {
		goto k
	}
	c = Q
	bF = l4
	bG = 17820880
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	switch bF + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2, 17:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
		f = l7
		e = l7
		g = w
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	case 20:
		goto C
	case 21:
		goto D
	case 22:
		goto E
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = f - e
	if l6 == 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = g
F:
	m.G0 = t + 16
	return e
k:
	cN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = cN
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 36, 4)))
	*J(p.Add(a, u(t))) = cN
	dJ = Fn22958(m, Q, l0, l1, l3, t)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto f
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 136, 1))))
	if dL != 0 {
		goto G
	}
	bE = 17820880
H:
	c = dJ
	bF = dI
	bG = bE
	goto l
f:
	return 0
G:
	bE = l1 + 1732
	goto H
u:
	eW = *I(p.Add(a, base.MemoryEA(m, 0, 14844548, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(eW+c)), 0, 8)))
	eX = m.G0
	bn = eX - 16
	m.G0 = bn
	if !(-1 < P) {
	}
	cK = Fn65655(m, bn+15, P)
	a = m.M
	ap = l7 + cK
	if cK&1 != 0 {
		goto I
	}
	bo = ap
	dE = P
J:
	if u(bo) <= u(l7) {
		goto K
	}
	cM = bo
	bD = dE
L:
	bp = cM + -2
	dF = 100
	dG = base.I64_div_u_s(bD, dF)
	eZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bD-dG*dF)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 2))) = h(eZ)
	if u(l7) < u(bp) {
		cM = bp
		bD = dG
		goto L
	}
K:
	e0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(e0)
	m.G0 = bn + 16
	e1 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = ap
	e = l7
	g = e1
	goto a
t:
	eQ = *I(p.Add(a, base.MemoryEA(m, 0, 14844548, 4)))
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(eQ+c)), 0, 4))))
	eR = m.G0
	bk = eR - 16
	m.G0 = bk
	if !(-1 < O) {
	}
	cH = Fn65655(m, bk+15, O)
	a = m.M
	ao = l7 + cH
	if cH&1 != 0 {
		goto M
	}
	bl = ao
	dz = O
N:
	if u(bl) <= u(l7) {
		goto O
	}
	cJ = bl
	bC = dz
P:
	bm = cJ + -2
	dA = 100
	dB = base.I64_div_u_s(bC, dA)
	eT = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bC-dB*dA)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 2))) = h(eT)
	if u(l7) < u(bm) {
		cJ = bm
		bC = dB
		goto P
	}
O:
	eU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(eU)
	m.G0 = bk + 16
	eV = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = ao
	e = l7
	g = eV
	goto a
B:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bj != 0 {
		goto Q
	}
	cG = 9359917
	f = cG
	e = cG
	g = w
	goto a
r:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bi != 0 {
		goto R
	}
	an = 9359917
S:
	if l9 == 0 {
		goto T
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 1))) = b(base.B2i32(bi == 0))
T:
	eO = Fn9478(m, an)
	a = m.M
	f = an + eO
	e = an
	g = w
	goto a
q:
	if c != 0 {
		goto U
	}
	am = 9359917
V:
	eN = Fn9478(m, am)
	a = m.M
	f = am + eN
	e = am
	g = w
	goto a
x:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(eK<<2+i(k[6]))), 0, 4)))
	eL = Fn9478(m, bh)
	a = m.M
	eM = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = bh + eL
	e = bh
	g = eM
	goto a
C:
	bA = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	eE = m.G0
	be = eE - 16
	m.G0 = be
	if -1 < bA {
		N = bA
		ak = l7
		goto W
	}
	eF = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(eF)
	N = 0 - bA
	ak = l7 + 1
W:
	cD = Fn65655(m, be+15, N)
	a = m.M
	al = ak + cD
	if cD&1 != 0 {
		goto X
	}
	bf = al
	du = N
Y:
	if u(bf) <= u(ak) {
		goto Z
	}
	cF = bf
	bB = du
aa:
	bg = cF + -2
	dv = 100
	dw = base.I64_div_u_s(bB, dv)
	eH = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bB-dw*dv)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 2))) = h(eH)
	if u(ak) < u(bg) {
		cF = bg
		bB = dw
		goto aa
	}
Z:
	eI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(eI)
	m.G0 = be + 16
	eJ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = al
	e = l7
	g = eJ
	goto a
n:
	L = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	ez = m.G0
	bb = ez - 16
	m.G0 = bb
	if !(-1 < L) {
	}
	cA = Fn65655(m, bb+15, L)
	a = m.M
	aj = l7 + cA
	if cA&1 != 0 {
		goto ab
	}
	bc = aj
	dp = L
ac:
	if u(bc) <= u(l7) {
		goto ad
	}
	cC = bc
	bz = dp
ae:
	bd = cC + -2
	dq = 100
	dr = base.I64_div_u_s(bz, dq)
	eB = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bz-dr*dq)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 2))) = h(eB)
	if u(l7) < u(bd) {
		cC = bd
		bz = dr
		goto ae
	}
ad:
	eC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(eC)
	m.G0 = bb + 16
	eD = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = aj
	e = l7
	g = eD
	goto a
y:
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ew != 0 {
		goto af
	}
	n = 905298
ag:
	if (n^l7)&3 == 0 {
		goto ah
	}
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	y = l7
	a7 = n
	ah = ex
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(ah)
	if ah&255 != 0 {
		goto ai
	}
	ba = y
h:
	ey = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = ba
	e = l7
	g = ey
	goto a
m:
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if et != 0 {
		goto aj
	}
	l = 905298
ak:
	if (l^l7)&3 == 0 {
		goto al
	}
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	x = l7
	aU = l
	ad = eu
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ad)
	if ad&255 != 0 {
		goto am
	}
	aX = x
j:
	ev = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = aX
	e = l7
	g = ev
	goto a
z:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	eo = m.G0
	aI = eo - 16
	m.G0 = aI
	if !(-1 < K) {
	}
	b1 = Fn65655(m, aI+15, K)
	a = m.M
	aa = l7 + b1
	if b1&1 != 0 {
		goto an
	}
	aJ = aa
	dk = K
ao:
	if u(aJ) <= u(l7) {
		goto ap
	}
	b3 = aJ
	by = dk
aq:
	aK = b3 + -2
	dl = 100
	dm = base.I64_div_u_s(by, dl)
	eq = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(by-dm*dl)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 2))) = h(eq)
	if u(l7) < u(aK) {
		b3 = aK
		by = dm
		goto aq
	}
ap:
	er = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(er)
	m.G0 = aI + 16
	es = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = aa
	e = l7
	g = es
	goto a
E:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ei = m.G0
	aF = ei - 16
	m.G0 = aF
	if -1 < bw {
		G = bw
		Y = l7
		goto ar
	}
	ej = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(ej)
	G = 0 - bw
	Y = l7 + 1
ar:
	bY = Fn65655(m, aF+15, G)
	a = m.M
	Z = Y + bY
	if bY&1 != 0 {
		goto as
	}
	aG = Z
	df = G
at:
	if u(aG) <= u(Y) {
		goto au
	}
	b0 = aG
	bx = df
av:
	aH = b0 + -2
	dg = 100
	dh = base.I64_div_u_s(bx, dg)
	el = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bx-dh*dg)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))) = h(el)
	if u(Y) < u(aH) {
		b0 = aH
		bx = dh
		goto av
	}
au:
	em = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(em)
	m.G0 = aF + 16
	en = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = Z
	e = l7
	g = en
	goto a
p:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ed = m.G0
	aC = ed - 16
	m.G0 = aC
	if !(-1 < F) {
	}
	bV = Fn65655(m, aC+15, F)
	a = m.M
	X = l7 + bV
	if bV&1 != 0 {
		goto aw
	}
	aD = X
	da = F
ax:
	if u(aD) <= u(l7) {
		goto ay
	}
	bX = aD
	bv = da
az:
	aE = bX + -2
	db = 100
	dc = base.I64_div_u_s(bv, db)
	ef = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bv-dc*db)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))) = h(ef)
	if u(l7) < u(aE) {
		bX = aE
		bv = dc
		goto az
	}
ay:
	eg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(eg)
	m.G0 = aC + 16
	eh = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = X
	e = l7
	g = eh
	goto a
A:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l5+c)), 0, 8)))
	d8 = m.G0
	az = d8 - 16
	m.G0 = az
	if !(-1 < E) {
	}
	bS = Fn65655(m, az+15, E)
	a = m.M
	W = l7 + bS
	if bS&1 != 0 {
		goto aA
	}
	aA = W
	c5 = E
aB:
	if u(aA) <= u(l7) {
		goto aC
	}
	bU = aA
	bu = c5
aD:
	aB = bU + -2
	c6 = 100
	c7 = base.I64_div_u_s(bu, c6)
	ea = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bu-c7*c6)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))) = h(ea)
	if u(l7) < u(aB) {
		bU = aB
		bu = c7
		goto aD
	}
aC:
	eb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(eb)
	m.G0 = az + 16
	ec = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = W
	e = l7
	g = ec
	goto a
D:
	bs = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	d2 = m.G0
	aw = d2 - 16
	m.G0 = aw
	if -1 < bs {
		C = bs
		T = l7
		goto aE
	}
	d3 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(d3)
	C = 0 - bs
	T = l7 + 1
aE:
	bP = Fn65655(m, aw+15, C)
	a = m.M
	V = T + bP
	if bP&1 != 0 {
		goto aF
	}
	ax = V
	c0 = C
aG:
	if u(ax) <= u(T) {
		goto aH
	}
	bR = ax
	bt = c0
aI:
	ay = bR + -2
	c1 = 100
	c2 = base.I64_div_u_s(bt, c1)
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bt-c2*c1)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))) = h(d5)
	if u(T) < u(ay) {
		bR = ay
		bt = c2
		goto aI
	}
aH:
	d6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(d6)
	m.G0 = aw + 16
	d7 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = V
	e = l7
	g = d7
	goto a
o:
	A = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	dX = m.G0
	at = dX - 16
	m.G0 = at
	if !(-1 < A) {
	}
	bM = Fn65655(m, at+15, A)
	a = m.M
	S = l7 + bM
	if bM&1 != 0 {
		goto aJ
	}
	au = S
	cV = A
aK:
	if u(au) <= u(l7) {
		goto aL
	}
	bO = au
	br = cV
aM:
	av = bO + -2
	cW = 100
	cX = base.I64_div_u_s(br, cW)
	dZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(br-cX*cW)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))) = h(dZ)
	if u(l7) < u(av) {
		bO = av
		br = cX
		goto aM
	}
aL:
	d0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(d0)
	m.G0 = at + 16
	d1 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = S
	e = l7
	g = d1
	goto a
v:
	z = j(*U(p.Add(a, base.MemoryEA(m, v(u(l5+c)), 0, 4))))
	dS = m.G0
	aq = dS - 16
	m.G0 = aq
	if !(-1 < z) {
	}
	bJ = Fn65655(m, aq+15, z)
	a = m.M
	R = l7 + bJ
	if bJ&1 != 0 {
		goto aN
	}
	ar = R
	cQ = z
aO:
	if u(ar) <= u(l7) {
		goto aP
	}
	bL = ar
	bq = cQ
aQ:
	as = bL + -2
	cR = 100
	cS = base.I64_div_u_s(bq, cR)
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bq-cS*cR)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))) = h(dU)
	if u(l7) < u(as) {
		bL = as
		bq = cS
		goto aQ
	}
aP:
	dV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(dV)
	m.G0 = aq + 16
	dW = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = R
	e = l7
	g = dW
	goto a
s:
	e3 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bI = 0
	dP = Fn65636(m, e3, 6, bI, l7, bI)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto f
	}
	dR = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = l7 + dP
	e = l7
	g = dR
	goto a
w:
	e2 = *D(p.Add(a, base.MemoryEA(m, v(u(l5+c)), 0, 8)))
	bH = 0
	dM = Fn65636(m, e2, 6, bH, l7, bH)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto f
	}
	dO = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = l7 + dM
	e = l7
	g = dO
	goto a
aN:
	bK = R + -1
	cO = 10
	cP = base.I64_div_u_s(z, cO)
	dT = base.I32_wrap_i64(z-cP*cO) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))) = b(dT)
	ar = bK
	cQ = cP
	goto aO
aJ:
	bN = S + -1
	cT = 10
	cU = base.I64_div_u_s(A, cT)
	dY = base.I32_wrap_i64(A-cU*cT) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))) = b(dY)
	au = bN
	cV = cU
	goto aK
aF:
	bQ = V + -1
	cY = 10
	cZ = base.I64_div_u_s(C, cY)
	d4 = base.I32_wrap_i64(C-cZ*cY) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))) = b(d4)
	ax = bQ
	c0 = cZ
	goto aG
aA:
	bT = W + -1
	c3 = 10
	c4 = base.I64_div_u_s(E, c3)
	d9 = base.I32_wrap_i64(E-c4*c3) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 1))) = b(d9)
	aA = bT
	c5 = c4
	goto aB
aw:
	bW = X + -1
	c8 = 10
	c9 = base.I64_div_u_s(F, c8)
	ee = base.I32_wrap_i64(F-c9*c8) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))) = b(ee)
	aD = bW
	da = c9
	goto ax
as:
	bZ = Z + -1
	dd = 10
	de = base.I64_div_u_s(G, dd)
	ek = base.I32_wrap_i64(G-de*dd) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 1))) = b(ek)
	aG = bZ
	df = de
	goto at
an:
	b2 = aa + -1
	di = 10
	dj = base.I64_div_u_s(K, di)
	ep = base.I32_wrap_i64(K-dj*di) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 1))) = b(ep)
	aJ = b2
	dk = dj
	goto ao
aj:
	l = 856898
	goto ak
d:
	aX = ae
	goto j
al:
	if l&3 == 0 {
		r = l7
		o = l
		goto b
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(b4)
	if b4 != 0 {
		goto aR
	}
	aX = l7
	goto j
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cb = -2139062144
	if (16843008-ab|ab)&cb != cb {
		x = r
		aU = o
		ad = ab
		goto i
	}
	aS = r
	cc = o
	cd = ab
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = cd
	ce = 4
	cf = aS + ce
	aT = cc + ce
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cg = -2139062144
	if (16843008-ac|ac)&cg == cg {
		aS = cf
		cc = aT
		cd = ac
		goto aS
	}
	x = cf
	aU = aT
	ad = ac
	goto i
aR:
	b5 = 1
	aL = l7 + b5
	aM = l + b5
	if aM&3 == 0 {
		r = aL
		o = aM
		goto b
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(b6)
	if b6 == 0 {
		ae = aL
		goto d
	}
	b7 = 2
	aN = l7 + b7
	aO = l + b7
	if aO&3 == 0 {
		r = aN
		o = aO
		goto b
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))) = b(b8)
	if b8 == 0 {
		ae = aN
		goto d
	}
	aP = 3
	aQ = l7 + aP
	aR = l + aP
	if aR&aP == 0 {
		r = aQ
		o = aR
		goto b
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(b9)
	if b9 == 0 {
		ae = aQ
		goto d
	}
	ca = 4
	r = l7 + ca
	o = l + ca
	goto b
am:
	aV = aU + 1
	ch = x
aT:
	ci = 1
	aW = ch + ci
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(cj)
	if cj != 0 {
		aV = aV + ci
		ch = aW
		goto aT
	}
	ae = aW
	goto d
af:
	n = 856898
	goto ag
e:
	ba = ai
	goto h
ah:
	if n&3 == 0 {
		s = l7
		q = n
		goto c
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(ck)
	if ck != 0 {
		goto aU
	}
	ba = l7
	goto h
c:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cr = -2139062144
	if (16843008-af|af)&cr != cr {
		y = s
		a7 = q
		ah = af
		goto g
	}
	a5 = s
	cs = q
	ct = af
aV:
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = ct
	cu = 4
	cv = a5 + cu
	a6 = cs + cu
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	cw = -2139062144
	if (16843008-ag|ag)&cw == cw {
		a5 = cv
		cs = a6
		ct = ag
		goto aV
	}
	y = cv
	a7 = a6
	ah = ag
	goto g
aU:
	cl = 1
	aY = l7 + cl
	aZ = n + cl
	if aZ&3 == 0 {
		s = aY
		q = aZ
		goto c
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(cm)
	if cm == 0 {
		ai = aY
		goto e
	}
	cn = 2
	a0 = l7 + cn
	a1 = n + cn
	if a1&3 == 0 {
		s = a0
		q = a1
		goto c
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(co)
	if co == 0 {
		ai = a0
		goto e
	}
	a2 = 3
	a3 = l7 + a2
	a4 = n + a2
	if a4&a2 == 0 {
		s = a3
		q = a4
		goto c
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(cp)
	if cp == 0 {
		ai = a3
		goto e
	}
	cq = 4
	s = l7 + cq
	q = n + cq
	goto c
ai:
	a8 = a7 + 1
	cx = y
aW:
	cy = 1
	a9 = cx + cy
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))) = b(cz)
	if cz != 0 {
		a8 = a8 + cy
		cx = a9
		goto aW
	}
	ai = a9
	goto e
ab:
	cB = aj + -1
	dn = 10
	do = base.I64_div_u_s(L, dn)
	eA = base.I32_wrap_i64(L-do*dn) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 1))) = b(eA)
	bc = cB
	dp = do
	goto ac
X:
	cE = al + -1
	ds = 10
	dt = base.I64_div_u_s(N, ds)
	eG = base.I32_wrap_i64(N-dt*ds) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 1))) = b(eG)
	bf = cE
	du = dt
	goto Y
U:
	am = c
	goto V
R:
	an = bi
	goto S
Q:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = bj + eP
	e = bj
	g = w
	goto a
M:
	cI = ao + -1
	dx = 10
	dy = base.I64_div_u_s(O, dx)
	eS = base.I32_wrap_i64(O-dy*dx) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))) = b(eS)
	bl = cI
	dz = dy
	goto N
I:
	cL = ap + -1
	dC = 10
	dD = base.I64_div_u_s(P, dC)
	eY = base.I32_wrap_i64(P-dD*dC) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))) = b(eY)
	bo = cL
	dE = dD
	goto J
}
func Fn30036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, c, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, w i
	var j, az, aA, x, k, aB, aC, y, l, aD, aE, z, n, aF, aG, A i
	var o, C, aH, E, q, F, aI, G, r, H, I, K, L, N, aJ, O i
	var e, aK, P, f, Q, aL, aM, aN, aO, R, S, T, U, V, W, X i
	var Y i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, Z, g, aa, ab, h, ac, aY d
	var aZ, a0, a1, a2, a3, ad, ae, a4, s, a5, t, af, ag, ah, ai, aj d
	var a6, a7, ak d
	al = m.G0
	c = al - 80
	m.G0 = c
	am = base.AtomicLoad32_8u(m, i(0), i(18367528))
	if am&1 != 0 {
		goto c
	}
	an = Fn8947(m, 18367528)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367520, 8))) = 4609753056924675352
	Fn8949(m, 18367528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = base.AtomicLoad32_8u(m, i(0), i(18367544))
	if aq&1 != 0 {
		goto d
	}
	ar = Fn8947(m, 18367544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367536, 8))) = 4609753056924675352
	Fn8949(m, 18367544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = base.AtomicLoad32_8u(m, i(0), i(18367560))
	if au&1 != 0 {
		goto e
	}
	av = Fn8947(m, 18367560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367552, 8))) = 4609753056924675352
	Fn8949(m, 18367560)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = aP
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = aR
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+48)) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = aT
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = aU
	ay = m.G0
	w = 16
	j = ay - w
	m.G0 = j
	az = Fn29441(m, c+56, c+72, j+15)
	a = m.M
	m.G0 = j + w
	if az == 0 {
		goto g
	}
	aA = m.G0
	x = 16
	k = aA - x
	m.G0 = k
	aB = Fn29441(m, c+48, c+64, k+15)
	a = m.M
	m.G0 = k + x
	if aB != 0 {
		goto b
	}
g:
	aC = m.G0
	y = 16
	l = aC - y
	m.G0 = l
	aD = Fn29441(m, c+56, c+40, l+15)
	a = m.M
	m.G0 = l + y
	if aD == 0 {
		goto h
	}
	aE = m.G0
	z = 16
	n = aE - z
	m.G0 = n
	aF = Fn29441(m, c+48, c+32, n+15)
	a = m.M
	m.G0 = n + z
	if aF != 0 {
		goto b
	}
h:
	aV = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(aV)
	aG = m.G0
	A = 16
	o = aG - A
	m.G0 = o
	C = Fn29441(m, 18367520, c+24, o+15)
	a = m.M
	m.G0 = o + A
	aW = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(aW)
	aH = m.G0
	E = 16
	q = aH - E
	m.G0 = q
	F = Fn29441(m, 18367536, c+24, q+15)
	a = m.M
	m.G0 = q + E
	aX = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(aX)
	aI = m.G0
	G = 16
	r = aI - G
	m.G0 = r
	H = Fn29441(m, 18367552, c+24, r+15)
	a = m.M
	m.G0 = r + G
	if F == 0 {
		goto f
	}
	if C == 0 {
		goto i
	}
	Z = *D(p.Add(a, v(u(c))+64))
	g = d(0)
	I = base.F64_gt(Z, g)
	aa = *D(p.Add(a, v(u(c))+48))
	if base.F64_gt(aa, g) != 0 {
		goto j
	}
	K = (base.F64_lt(aa, g) ^ base.F64_lt(Z, g) ^ -1) & (I ^ 1)
k:
	if K != 0 {
		goto b
	}
i:
	if H == 0 {
		goto f
	}
	ab = *D(p.Add(a, v(u(c))+32))
	h = d(0)
	L = base.F64_gt(ab, h)
	ac = *D(p.Add(a, v(u(c))+48))
	if base.F64_gt(ac, h) != 0 {
		goto l
	}
	N = (base.F64_lt(ac, h) ^ base.F64_lt(ab, h) ^ -1) & (L ^ 1)
m:
	if N != 0 {
		goto b
	}
f:
	aJ = m.G0
	O = 16
	e = aJ - O
	m.G0 = e
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(aY, aZ)
	Fn29844(m, e+8)
	a = m.M
	a0 = *D(p.Add(a, v(u(e))+8))
	m.G0 = e + O
	*D(p.Add(a, v(u(c))+24)) = a0
	aK = m.G0
	P = 16
	f = aK - P
	m.G0 = f
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_sub(a1, a2)
	Fn29844(m, f+8)
	a = m.M
	a3 = *D(p.Add(a, v(u(f))+8))
	m.G0 = f + P
	*D(p.Add(a, v(u(c))+16)) = a3
	Q = 0
	*B(p.Add(a, v(u(c))+15)) = b(Q)
	*B(p.Add(a, v(u(c))+14)) = b(Q)
	ad = Fn30110(m, c+48, c+64, c+24, c+15)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ae = Fn30110(m, c+48, c+32, c+16, c+14)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if C|F|H != 0 {
		ag = d(0)
		goto n
	}
	a4 = *D(p.Add(a, v(u(c))+16))
	aN = i(*B(p.Add(a, v(u(c))+14)))
	if aN != 0 {
		goto o
	}
	s = base.F64_abs(a4)
p:
	a5 = *D(p.Add(a, v(u(c))+24))
	aO = i(*B(p.Add(a, v(u(c))+15)))
	if aO != 0 {
		goto q
	}
	t = base.F64_abs(a5)
r:
	if base.F64_lt(s, t) != 0 {
		goto s
	}
	af = t
t:
	ag = af
n:
	ah = base.F64_abs(ae)
	ai = base.F64_abs(ad)
	if base.F64_lt(ah, ai) != 0 {
		goto u
	}
	aj = ai
v:
	if base.F64_ge(ag, aj) == 0 {
		goto w
	}
	a6 = *D(p.Add(a, v(u(c))+24))
	if base.F64_gt(a6, d(0)) != 0 {
		goto x
	}
	R = -1
y:
	a7 = *D(p.Add(a, v(u(c))+16))
	T = R
	ak = a7
z:
	U = -1
	V = 1
	if base.F64_gt(ak, d(0)) != 0 {
		goto A
	}
	W = U
B:
	if T == W {
		goto C
	}
	X = V
D:
	Y = X
E:
	m.G0 = c + 80
	return Y
a:
	return 0
b:
	Y = 0
	goto E
j:
	K = I
	goto k
l:
	N = L
	goto m
o:
	s = d(0)
	goto p
q:
	t = d(0)
	goto r
s:
	af = s
	goto t
w:
	if base.F64_gt(ad, d(0)) != 0 {
		goto F
	}
	S = -1
G:
	T = S
	ak = ae
	goto z
u:
	aj = ah
	goto v
x:
	R = 1
	goto y
F:
	S = 1
	goto G
A:
	W = V
	goto B
C:
	X = U
	goto D
}
func Fn30834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, c, ar, e, E, F, G, as, at, K, f, au, L, l, o, g i
	var w, q, av, aw, ax, ay, az, N, aA, aB, x, aC, O, aD, P, aE i
	var aF, y, Q, aG, aH, R, S, T, aI, z, U, aJ, k, aK, aL, aM i
	var aN, V, n, W, aO, aP, aQ, aR, aS, aT, aU, aV, A, aW, aX, X i
	var Y, Z, aY, aZ, a0, aa, ab, a1, a2, ac, ad, ae, af, ag, ah, a3 i
	var C i
	var r, ai, aj, s, ak, al, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd j
	var be, bf, bg j
	var bh, bi, bj, bk, am, an, bl, bm, ao, ap, t, bn, bo d
	_, _ = aA, aW
	aq = m.G0
	c = aq - 272
	m.G0 = c
	ar = base.I32_div_s(l2-l1, i(-24))
	if l2 == l1 {
		goto a
	}
	e = c + 168
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = r
	*J(p.Add(a, v(u(e))+32)) = r
	E = -1
	*I(p.Add(a, v(u(e))+16)) = E
	ai = -1
	*J(p.Add(a, v(u(e))+8)) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = r
	*J(p.Add(a, v(u(e))+56)) = r
	F = 10841320
	*I(p.Add(a, v(u(e))+24)) = F
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = aj
	*J(p.Add(a, v(u(e))+72)) = ai
	*I(p.Add(a, v(u(e))+48)) = F
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 2))) = h(G)
	*I(p.Add(a, v(u(e))+92)) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(G)
	Fn30813(m, c+192)
	a = m.M
	*J(p.Add(a, u(e))) = aj
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 10841320
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bh
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+152)) = bi
	K = c + 176
	f = c + 192
	au = base.I32_div_s(at-as, i(104))
	L = 1
	l = l1 + -40
	o = L
	g = au
	w = 0
	q = L
f:
	if l+16 != l2 {
		goto g
	}
	av = *I(p.Add(a, v(u(e))+80))
	if av == 0 {
		x = g
		goto h
	}
	aw = i(*B(p.Add(a, v(u(e))+88)))
	if aw != 0 {
		N = g
		goto i
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = *I(p.Add(a, u(l0)))
	az = base.I32_div_s(ax-ay, i(104))
	N = az
i:
	aA = Fn30808(m, l0, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	x = N
h:
	aC = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, u(l0)))
	aD = base.I32_div_s(aC-O, i(104))
	if u(aD) <= u(x) {
		goto a
	}
	P = O + x*104
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 1))))
	if aE != 0 {
		goto a
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 97, 1))) = b(aF)
a:
	m.G0 = c + 272
	return
g:
	*I(p.Add(a, v(u(c))+120)) = 10841320
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, v(u(c))+128)) = bj
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = bk
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+112)) = c + 144
	*J(p.Add(a, v(u(c))+104)) = 0
	y = c + 112
	Q = c + 104
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	aH = *I(p.Add(a, u(y)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	if base.F64_lt(am, an) != 0 {
		goto j
	}
	R = 0
k:
	if base.F64_gt(am, an) != 0 {
		goto l
	}
	S = R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = S
	Fn30814(m, y, Q)
	a = m.M
	T = 0
	aI = *I(p.Add(a, v(u(c))+104))
	if aI != 0 {
		n = T
		goto c
	}
	z = c + 112
	U = 0
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bl
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 8)))
	*D(p.Add(a, u(k))) = bm
	aM = Fn29370(m, k+8, k)
	a = m.M
	if aM == U {
		V = U
		goto n
	}
	aN = Fn30815(m, z)
	a = m.M
	V = aN
n:
	m.G0 = k + 16
	if V == 0 {
		n = T
		goto c
	}
	*J(p.Add(a, v(u(c))+104)) = -420906795107
	n = 1
c:
	W = *I(p.Add(a, v(u(e))+80))
	if W == 0 {
		aa = g
		goto o
	}
	aO = *I(p.Add(a, v(u(c))+104))
	aP = *I(p.Add(a, u(e)))
	if aO != aP {
		goto d
	}
	if u(l6) < u(W) {
		goto d
	}
	aQ = *I(p.Add(a, v(u(c))+108))
	aR = *I(p.Add(a, v(u(e))+4))
	if aQ == aR {
		ae = g
		goto e
	}
d:
	aS = i(*B(p.Add(a, v(u(e))+88)))
	if aS != 0 {
		A = g
		goto p
	}
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = *I(p.Add(a, u(l0)))
	aV = base.I32_div_s(aT-aU, i(104))
	A = aV
p:
	aW = Fn30808(m, l0, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	s = 9221120237041090560
	*J(p.Add(a, v(u(c))+40)) = s
	*J(p.Add(a, v(u(c))+32)) = s
	X = -1
	*I(p.Add(a, v(u(c))+16)) = X
	ak = -1
	*J(p.Add(a, v(u(c))+8)) = ak
	*J(p.Add(a, v(u(c))+64)) = s
	*J(p.Add(a, v(u(c))+56)) = s
	Y = 10841320
	*I(p.Add(a, v(u(c))+24)) = Y
	al = 0
	*J(p.Add(a, v(u(c))+80)) = al
	*J(p.Add(a, v(u(c))+72)) = ak
	*I(p.Add(a, v(u(c))+48)) = Y
	Z = 0
	*H(p.Add(a, v(u(c))+96)) = h(Z)
	*I(p.Add(a, v(u(c))+92)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(Z)
	Fn30813(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = al
	a4 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = bb
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 2))) = h(aY)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aZ
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bc
	a0 = *I(p.Add(a, v(u(e))+80))
	if a0 != 0 {
		ae = A
		goto e
	}
	aa = A
o:
	ab = -1
	*I(p.Add(a, v(u(e))+72)) = o + ab
	*I(p.Add(a, v(u(e))+92)) = w
	*B(p.Add(a, v(u(e))+88)) = b(n)
	*I(p.Add(a, v(u(e))+84)) = ar
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bd
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = a1
	if (n|(q^ab))&1 != 0 {
		ac = q
		goto q
	}
	a2 = 1
	*B(p.Add(a, v(u(e))+96)) = b(a2)
	ac = 0
q:
	be = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(e))) = be
	ad = c + 144
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = ap
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = ap
	*D(p.Add(a, v(u(f))+32)) = ao
	Fn30812(m, f, c+120)
	a = m.M
	ag = aa
	ah = ac
r:
	*I(p.Add(a, v(u(e))+76)) = o
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bf
	a3 = *I(p.Add(a, v(u(e))+80))
	C = 1
	*I(p.Add(a, v(u(e))+80)) = a3 + C
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bg
	l = l + -24
	o = o + C
	g = ag
	w = w + (n ^ C)
	q = ah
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
	af = c + 120
	t = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(t, bn) == 0 {
		goto s
	}
	*D(p.Add(a, v(u(f))+8)) = t
s:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(t, bo) == 0 {
		goto t
	}
	*D(p.Add(a, v(u(f))+32)) = t
t:
	Fn30828(m, f, af)
	a = m.M
	ag = ae
	ah = q
	goto r
}
func Fn32842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, c, am, e, C, E, F, an, ao, G, K, ap, L, l, o, f i
	var t, q, aq, ar, as, at, au, N, av, aw, w, ax, O, ay, P, az i
	var aA, x, Q, aB, g, aC, aD, R, S, T, aE, y, U, aF, k, aG i
	var aH, aI, aJ, V, n, W, aK, aL, aM, aN, aO, aP, aQ, aR, z, aS i
	var aT, X, Y, Z, aU, aV, aW, aa, ab, aX, aY, ac, aZ, ad, a0, ae i
	var af, a1, A i
	var r, ag, ah, s, ai, aj, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb j
	var bc, bd, be j
	var bf, bg, bh, bi, bj, bk, ak, bl, bm d
	_, _ = av, aS
	al = m.G0
	c = al - 272
	m.G0 = c
	am = base.I32_div_s(l2-l1, i(24))
	if l2 == l1 {
		goto b
	}
	e = c + 168
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = r
	*J(p.Add(a, v(u(e))+32)) = r
	C = -1
	*I(p.Add(a, v(u(e))+16)) = C
	ag = -1
	*J(p.Add(a, v(u(e))+8)) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = r
	*J(p.Add(a, v(u(e))+56)) = r
	E = 10841392
	*I(p.Add(a, v(u(e))+24)) = E
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = ah
	*J(p.Add(a, v(u(e))+72)) = ag
	*I(p.Add(a, v(u(e))+48)) = E
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 2))) = h(F)
	*I(p.Add(a, v(u(e))+92)) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(F)
	Fn32850(m, c+192)
	a = m.M
	*J(p.Add(a, u(e))) = ah
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 10841392
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bf
	bg = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+152)) = bg
	G = c + 176
	K = c + 192
	ap = base.I32_div_s(ao-an, i(104))
	L = 1
	l = l1 + 40
	o = L
	f = ap
	t = 0
	q = L
f:
	if l+-16 != l2 {
		goto g
	}
	aq = *I(p.Add(a, v(u(e))+80))
	if aq == 0 {
		w = f
		goto h
	}
	ar = i(*B(p.Add(a, v(u(e))+88)))
	if ar != 0 {
		N = f
		goto i
	}
	as = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, u(l0)))
	au = base.I32_div_s(as-at, i(104))
	N = au
i:
	av = Fn32845(m, l0, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = N
h:
	ax = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, u(l0)))
	ay = base.I32_div_s(ax-O, i(104))
	if u(ay) <= u(w) {
		goto b
	}
	P = O + w*104
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 1))))
	if az != 0 {
		goto b
	}
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 97, 1))) = b(aA)
b:
	m.G0 = c + 272
	return
g:
	*I(p.Add(a, v(u(c))+120)) = 10841392
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = bh
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*D(p.Add(a, v(u(c))+128)) = bi
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+112)) = c + 144
	*J(p.Add(a, v(u(c))+104)) = 0
	x = c + 112
	Q = c + 104
	aB = m.G0
	g = aB - 16
	m.G0 = g
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bj
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 8)))
	*D(p.Add(a, u(g))) = bk
	ak = Fn29860(m, g+8, g)
	a = m.M
	if base.F64_lt(ak, d(0)) != 0 {
		goto j
	}
	R = 0
k:
	if base.F64_gt(ak, d(0)) != 0 {
		goto l
	}
	S = R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = S
	Fn32851(m, x, Q)
	a = m.M
	m.G0 = g + 16
	T = 0
	aE = *I(p.Add(a, v(u(c))+104))
	if aE != 0 {
		n = T
		goto c
	}
	y = c + 112
	U = 0
	aF = m.G0
	k = aF - 16
	m.G0 = k
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bl
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	*D(p.Add(a, u(k))) = bm
	aI = Fn29370(m, k+8, k)
	a = m.M
	if aI == U {
		V = U
		goto n
	}
	aJ = Fn32852(m, y)
	a = m.M
	V = aJ
n:
	m.G0 = k + 16
	if V == 0 {
		n = T
		goto c
	}
	*J(p.Add(a, v(u(c))+104)) = -420906795107
	n = 1
c:
	W = *I(p.Add(a, v(u(e))+80))
	if W == 0 {
		aa = f
		goto o
	}
	aK = *I(p.Add(a, v(u(c))+104))
	aL = *I(p.Add(a, u(e)))
	if aK != aL {
		goto d
	}
	if u(l6) < u(W) {
		goto d
	}
	aM = *I(p.Add(a, v(u(c))+108))
	aN = *I(p.Add(a, v(u(e))+4))
	if aM == aN {
		ad = f
		goto e
	}
d:
	aO = i(*B(p.Add(a, v(u(e))+88)))
	if aO != 0 {
		z = f
		goto p
	}
	aP = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = base.I32_div_s(aP-aQ, i(104))
	z = aR
p:
	aS = Fn32845(m, l0, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 9221120237041090560
	*J(p.Add(a, v(u(c))+40)) = s
	*J(p.Add(a, v(u(c))+32)) = s
	X = -1
	*I(p.Add(a, v(u(c))+16)) = X
	ai = -1
	*J(p.Add(a, v(u(c))+8)) = ai
	*J(p.Add(a, v(u(c))+64)) = s
	*J(p.Add(a, v(u(c))+56)) = s
	Y = 10841392
	*I(p.Add(a, v(u(c))+24)) = Y
	aj = 0
	*J(p.Add(a, v(u(c))+80)) = aj
	*J(p.Add(a, v(u(c))+72)) = ai
	*I(p.Add(a, v(u(c))+48)) = Y
	Z = 0
	*H(p.Add(a, v(u(c))+96)) = h(Z)
	*I(p.Add(a, v(u(c))+92)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(Z)
	Fn32850(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = aj
	a2 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = a3
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = a9
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 2))) = h(aU)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aV
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = ba
	aW = *I(p.Add(a, v(u(e))+80))
	if aW != 0 {
		ad = z
		goto e
	}
	aa = z
o:
	ab = -1
	*I(p.Add(a, v(u(e))+72)) = o + ab
	*I(p.Add(a, v(u(e))+92)) = t
	*B(p.Add(a, v(u(e))+88)) = b(n)
	*I(p.Add(a, v(u(e))+84)) = am
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = bb
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aX
	if (n|(q^ab))&1 != 0 {
		ac = q
		goto q
	}
	aY = 1
	*B(p.Add(a, v(u(e))+96)) = b(aY)
	ac = 0
q:
	bc = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(e))) = bc
	Fn32848(m, K, c+144, c+120, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = aa
	af = ac
r:
	*I(p.Add(a, v(u(e))+76)) = o
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bd
	a1 = *I(p.Add(a, v(u(e))+80))
	A = 1
	*I(p.Add(a, v(u(e))+80)) = a1 + A
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = be
	l = l + 24
	o = o + A
	f = ae
	t = t + (n ^ A)
	q = af
	goto f
a:
	return
j:
	R = -1
	goto k
l:
	S = 1
	goto m
e:
	Fn32849(m, K, c+144, c+120, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = ad
	af = q
	goto r
}
func Fn32889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var am, c, an, e, C, E, F, ao, ap, G, K, aq, L, l, o, f i
	var t, q, ar, as, at, au, av, N, aw, ax, w, ay, O, az, P, aA i
	var aB, Q, x, R, aC, g, aD, aE, S, T, U, aF, y, V, aG, k i
	var aH, aI, aJ, aK, W, n, X, aL, aM, aN, aO, aP, aQ, aR, aS, z i
	var aT, aU, Y, Z, aa, aV, aW, aX, ab, ac, aY, aZ, ad, a0, ae, a1 i
	var af, ag, a2, A i
	var r, ah, ai, s, aj, ak, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, bf j
	var bg, bh, bi, bj, bk, bl, al, bm, bn d
	_, _ = aw, aT
	am = m.G0
	c = am - 272
	m.G0 = c
	an = base.I32_div_s(l2-l1, i(-24))
	if l2 == l1 {
		goto b
	}
	e = c + 168
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = r
	*J(p.Add(a, v(u(e))+32)) = r
	C = -1
	*I(p.Add(a, v(u(e))+16)) = C
	ah = -1
	*J(p.Add(a, v(u(e))+8)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = r
	*J(p.Add(a, v(u(e))+56)) = r
	E = 10841392
	*I(p.Add(a, v(u(e))+24)) = E
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = ai
	*J(p.Add(a, v(u(e))+72)) = ah
	*I(p.Add(a, v(u(e))+48)) = E
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 2))) = h(F)
	*I(p.Add(a, v(u(e))+92)) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(F)
	Fn32850(m, c+192)
	a = m.M
	*J(p.Add(a, u(e))) = ai
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 10841392
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bg
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+152)) = bh
	G = c + 176
	K = c + 192
	aq = base.I32_div_s(ap-ao, i(104))
	L = 1
	l = l1 + -40
	o = L
	f = aq
	t = 0
	q = L
f:
	if l+16 != l2 {
		goto g
	}
	ar = *I(p.Add(a, v(u(e))+80))
	if ar == 0 {
		w = f
		goto h
	}
	as = i(*B(p.Add(a, v(u(e))+88)))
	if as != 0 {
		N = f
		goto i
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, u(l0)))
	av = base.I32_div_s(at-au, i(104))
	N = av
i:
	aw = Fn32845(m, l0, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = N
h:
	ay = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, u(l0)))
	az = base.I32_div_s(ay-O, i(104))
	if u(az) <= u(w) {
		goto b
	}
	P = O + w*104
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 1))))
	if aA != 0 {
		goto b
	}
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 97, 1))) = b(aB)
b:
	m.G0 = c + 272
	return
g:
	*I(p.Add(a, v(u(c))+120)) = 10841392
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, v(u(c))+128)) = bi
	Q = 8
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l+Q)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = bj
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+112)) = c + 144
	*J(p.Add(a, v(u(c))+104)) = 0
	x = c + 112
	R = c + 104
	aC = m.G0
	g = aC - 16
	m.G0 = g
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bk
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	*D(p.Add(a, u(g))) = bl
	al = Fn29860(m, g+Q, g)
	a = m.M
	if base.F64_lt(al, d(0)) != 0 {
		goto j
	}
	S = 0
k:
	if base.F64_gt(al, d(0)) != 0 {
		goto l
	}
	T = S
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = T
	Fn32851(m, x, R)
	a = m.M
	m.G0 = g + 16
	U = 0
	aF = *I(p.Add(a, v(u(c))+104))
	if aF != 0 {
		n = U
		goto c
	}
	y = c + 112
	V = 0
	aG = m.G0
	k = aG - 16
	m.G0 = k
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bm
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 8)))
	*D(p.Add(a, u(k))) = bn
	aJ = Fn29370(m, k+8, k)
	a = m.M
	if aJ == V {
		W = V
		goto n
	}
	aK = Fn32852(m, y)
	a = m.M
	W = aK
n:
	m.G0 = k + 16
	if W == 0 {
		n = U
		goto c
	}
	*J(p.Add(a, v(u(c))+104)) = -420906795107
	n = 1
c:
	X = *I(p.Add(a, v(u(e))+80))
	if X == 0 {
		ab = f
		goto o
	}
	aL = *I(p.Add(a, v(u(c))+104))
	aM = *I(p.Add(a, u(e)))
	if aL != aM {
		goto d
	}
	if u(l6) < u(X) {
		goto d
	}
	aN = *I(p.Add(a, v(u(c))+108))
	aO = *I(p.Add(a, v(u(e))+4))
	if aN == aO {
		ae = f
		goto e
	}
d:
	aP = i(*B(p.Add(a, v(u(e))+88)))
	if aP != 0 {
		z = f
		goto p
	}
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = base.I32_div_s(aQ-aR, i(104))
	z = aS
p:
	aT = Fn32845(m, l0, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	s = 9221120237041090560
	*J(p.Add(a, v(u(c))+40)) = s
	*J(p.Add(a, v(u(c))+32)) = s
	Y = -1
	*I(p.Add(a, v(u(c))+16)) = Y
	aj = -1
	*J(p.Add(a, v(u(c))+8)) = aj
	*J(p.Add(a, v(u(c))+64)) = s
	*J(p.Add(a, v(u(c))+56)) = s
	Z = 10841392
	*I(p.Add(a, v(u(c))+24)) = Z
	ak = 0
	*J(p.Add(a, v(u(c))+80)) = ak
	*J(p.Add(a, v(u(c))+72)) = aj
	*I(p.Add(a, v(u(c))+48)) = Z
	aa = 0
	*H(p.Add(a, v(u(c))+96)) = h(aa)
	*I(p.Add(a, v(u(c))+92)) = Y
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(aa)
	Fn32850(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = ak
	a3 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = a3
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = ba
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 2))) = h(aV)
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aW
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = bb
	aX = *I(p.Add(a, v(u(e))+80))
	if aX != 0 {
		ae = z
		goto e
	}
	ab = z
o:
	ac = -1
	*I(p.Add(a, v(u(e))+72)) = o + ac
	*I(p.Add(a, v(u(e))+92)) = t
	*B(p.Add(a, v(u(e))+88)) = b(n)
	*I(p.Add(a, v(u(e))+84)) = an
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = bc
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aY
	if (n|(q^ac))&1 != 0 {
		ad = q
		goto q
	}
	aZ = 1
	*B(p.Add(a, v(u(e))+96)) = b(aZ)
	ad = 0
q:
	bd = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(e))) = bd
	Fn32848(m, K, c+144, c+120, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = ab
	ag = ad
r:
	*I(p.Add(a, v(u(e))+76)) = o
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = be
	a2 = *I(p.Add(a, v(u(e))+80))
	A = 1
	*I(p.Add(a, v(u(e))+80)) = a2 + A
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bf
	l = l + -24
	o = o + A
	f = af
	t = t + (n ^ A)
	q = ag
	goto f
a:
	return
j:
	S = -1
	goto k
l:
	T = 1
	goto m
e:
	Fn32849(m, K, c+144, c+120, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = ae
	ag = q
	goto r
}
func Fn41127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, c, N, e, f, r, l, aq, A, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, O, aE, aF, P, s, Q, aG, C, R, S i
	var T, aH, U, V, W, X, Y, t, w, E, Z, aa, aI, ab, g, aJ i
	var F, ac, n, x, aK, aL, aM, aN, G, ad, ae, aO, af, ag, K, y i
	var ah, ai, aP, aj, k, aQ, L, ak, o, z, aR, q, aS, al, aT, am i
	var aU, aV, an i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 d
	var ao, a8, a9 j
	_, _ = aT, aU
	ap = m.G0
	c = ap - 272
	m.G0 = c
	N = 24
	e = l1 + N
	f = l2 + N
	r = 1
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(aW, aX) != 0 {
		l = r
		goto b
	}
	aY = *D(p.Add(a, v(u(e))+8))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(aY, aZ) != 0 {
		l = r
		goto b
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	a1 = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(a0, a1) != 0 {
		l = r
		goto b
	}
	a2 = *D(p.Add(a, v(u(e))+16))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(a2, a3) != 0 {
		l = r
		goto b
	}
	l = 0
b:
	if l != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, v(u(l0))+16))
	as = *I(p.Add(a, v(u(l0))+12))
	at = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, u(l0)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if aw != 1 {
		goto d
	}
	ax = *I(p.Add(a, v(u(l1))+80))
	ay = *I(p.Add(a, v(u(l1))+84))
	if u(ax+1) < u(ay) {
		goto a
	}
d:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if az != 1 {
		goto e
	}
	aA = *I(p.Add(a, v(u(l2))+80))
	aB = *I(p.Add(a, v(u(l2))+84))
	if u(aA+1) < u(aB) {
		goto a
	}
e:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	aD = *I(p.Add(a, v(u(l2))+12))
	O = aC + aD*44
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	aF = *I(p.Add(a, v(u(l1))+12))
	P = aE + aF*20
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, v(u(l2))+16))
	if -1 < Q {
		goto f
	}
	C = O + 4
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	S = *I(p.Add(a, v(u(l1))+72))
	T = 24
	aH = *I(p.Add(a, v(u(l1))+76))
	U = aH * T
	V = s + U
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	t = *I(p.Add(a, v(u(C))+4))
	w = S * T
	E = S
h:
	if U != w {
		goto i
	}
	F = V
j:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+264)) = R
	*I(p.Add(a, v(u(c))+260)) = s
	*I(p.Add(a, v(u(c))+256)) = F
	Fn29670(m, c+256, ac)
	a = m.M
	Fn29670(m, c+256, 1)
	a = m.M
	n = F
	x = E
k:
	if n == V {
		goto a
	}
	aK = Fn30875(m, 0-X, n, e, f, A)
	a = m.M
	if aK != 0 {
		goto a
	}
	aL = 0
	*B(p.Add(a, v(u(c))+252)) = b(aL)
	aM = 1
	*B(p.Add(a, v(u(c))+248)) = b(aM)
	*I(p.Add(a, v(u(c))+244)) = R
	*I(p.Add(a, v(u(c))+240)) = s
	aN = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+236)) = aN
	G = 24
	ad = n + G
	*I(p.Add(a, v(u(c))+232)) = ad
	*I(p.Add(a, v(u(c))+228)) = n
	*I(p.Add(a, v(u(c))+224)) = x
	*I(p.Add(a, v(u(c))+220)) = l1
	ae = *I(p.Add(a, v(u(l2))+72))
	aO = *I(p.Add(a, v(u(l2))+76))
	af = aO * G
	ag = t + af
	K = ae
	y = ae * G
l:
	if af != y {
		goto m
	}
	L = ag
n:
	ak = 1
	*B(p.Add(a, v(u(c))+216)) = b(ak)
	*I(p.Add(a, v(u(c))+212)) = Y
	*I(p.Add(a, v(u(c))+208)) = t
	*I(p.Add(a, v(u(c))+204)) = L
	Fn29670(m, c+204, ak)
	a = m.M
	o = L
	z = K
o:
	Fn29670(m, c+204, 1)
	a = m.M
	if o == ag {
		goto c
	}
	aR = Fn30875(m, 0-W, o, f, e, A)
	a = m.M
	if aR != 0 {
		goto c
	}
	q = 0
	*B(p.Add(a, v(u(c))+200)) = b(q)
	*B(p.Add(a, v(u(c))+196)) = b(q)
	*I(p.Add(a, v(u(c))+192)) = Y
	*I(p.Add(a, v(u(c))+188)) = t
	aS = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+184)) = aS
	al = o + 24
	*I(p.Add(a, v(u(c))+180)) = al
	*I(p.Add(a, v(u(c))+176)) = o
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = l2
	ao = 9221120237041090560
	*J(p.Add(a, v(u(c))+16)) = ao
	*J(p.Add(a, v(u(c))+8)) = ao
	*H(p.Add(a, v(u(c))+36)) = h(q)
	*I(p.Add(a, v(u(c))+32)) = -1
	*B(p.Add(a, v(u(c))+28)) = b(q)
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, u(c))) = 10841320
	aT = Fn30876(m, c+40)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+60)) = am
	*I(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, v(u(c))+44)) = av
	*I(p.Add(a, v(u(c))+124)) = am
	*I(p.Add(a, v(u(c))+120)) = z
	*I(p.Add(a, v(u(c))+108)) = at
	a8 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = a8
	a9 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = a9
	aU = Fn41196(m, c+220, c+168, c, ar, A, aq)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto p
	}
	o = al
	z = z + 1
	goto o
a:
	m.G0 = c + 272
	return
f:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	C = aG + Q*24
	goto g
i:
	Z = s + w
	aa = Z + 24
	aI = m.G0
	ab = 32
	g = aI - ab
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 10841320
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = a4
	a5 = *D(p.Add(a, v(u(aa))+8))
	*D(p.Add(a, v(u(g))+16)) = a5
	aJ = Fn30899(m, X, g+8, e, f)
	a = m.M
	m.G0 = g + ab
	if aJ == 0 {
		F = Z
		goto j
	}
	w = w + 24
	E = E + 1
	goto h
m:
	ah = t + y
	ai = ah + 24
	aP = m.G0
	aj = 32
	k = aP - aj
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = 10841320
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = a6
	a7 = *D(p.Add(a, v(u(ai))+8))
	*D(p.Add(a, v(u(k))+16)) = a7
	aQ = Fn30899(m, W, k+8, f, e)
	a = m.M
	m.G0 = k + aj
	if aQ == 0 {
		L = ah
		goto n
	}
	K = K + 1
	y = y + 24
	goto l
c:
	an = 1
	Fn29670(m, c+256, an)
	a = m.M
	n = ad
	x = x + an
	goto k
p:
	return
}
func Fn41370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var G, bg, c, z, q, bh, am, bi, bj, an, bk, bl, bm, ao, ap, aq i
	var bn, ar, as, at, au, bo, A, H, av, aw, e, n, k, h, bp, bq i
	var br, bs, bt, ax, ay, az, bu, bv, aA, aB, aC, bw, aD, aE, bx, aF i
	var aG, aH, aI, C, aJ, by, aK, aL, r, aM, bz, bA, bB, aN, bC, bD i
	var bE, bF, bG, U, aO, bH, aP, aQ, K, bI, f, bJ, aR, aS, aT, V i
	var aU, bK, bL, bM, bN, bO, W, X, Y, bP, s, bQ, bR, bS, bT, L i
	var aV, aW, N, Z, aa, ab, bU, t, bV, bW, bX, bY, O, aX, P, ac i
	var bZ, g, b0, aY, aZ, a0, ad, a1, b1, b2, b3, b4, b5, ae, af, b6 i
	var w, b7, b8, b9, ca, Q, R, a2, a3, S, ag, ah, cb, x, cc, cd i
	var ce, cf, E, T, ai, aj, F, cg, ch, o, ak, ci, cj, ck, cl, a4 i
	var cm, a5, cn, co, a6, a7, a8, a9, ba, y, cp, bb, bc, bd, cq, l i
	var al, cr, cs, ct, cu, be, bf, cv, cw, cx, cy, cz, cA, cB, cC j
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS d
	G = 0
	bg = m.G0
	c = bg - 224
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if z == G {
		l = G
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 96, 1))))
	if bh != 1 {
		goto p
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bi = *I(p.Add(a, v(u(q))+72))
	if am == bi {
		goto q
	}
p:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 97, 1))))
	if bj != 1 {
		l = G
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bk = *I(p.Add(a, v(u(q))+76))
	if an+1 < bk {
		l = G
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = an
	as = l0 + 8
	at = bl
	au = bm
r:
	bo = *I(p.Add(a, v(u(q))+76))
	A = base.B2i32(bo <= ar+1)
	H = as
	av = at
	aw = au
s:
	e = c + 200
	n = l3 + 56
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = al
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 208, 4)))
	h = *I(p.Add(a, v(u(n))+204))
	bp = *I(p.Add(a, v(u(n))+180))
	bq = *I(p.Add(a, v(u(n))+184))
	if bp|bq != 0 {
		goto t
	}
	br = *I(p.Add(a, u(n)))
	if br != 2 {
		goto u
	}
	*I(p.Add(a, u(e))) = 2
	bs = i(*B(p.Add(a, v(u(n))+169)))
	if bs != 0 {
		goto v
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bt = Fn29628(m, h, A)
	a = m.M
	ax = 1
	if k == ax {
		goto w
	}
	ay = ax
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = ay
	*I(p.Add(a, v(u(e))+12)) = bt
	az = l3 + 64
	bu = Fn29296(m, aw, az)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bu)
	bv = Fn29296(m, av, az)
	a = m.M
	aA = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(k != aA))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(h != aA))
	*B(p.Add(a, v(u(e))+10)) = b(bv)
c:
	r = 0
	aM = *I(p.Add(a, u(l0)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 97, 1))))
	if bz != 1 {
		l = r
		goto a
	}
	bA = *I(p.Add(a, v(u(l0))+4))
	bB = *I(p.Add(a, v(u(aM))+76))
	if bA+1 < bB {
		l = r
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 225, 1))))
	if z == 1 {
		goto y
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if bC != 1 {
		l = r
		goto a
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if bD&1 == 0 {
		goto h
	}
	l = r
a:
	m.G0 = c + 224
	return l
q:
	ao = l0 + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 97, 1))))
	if bn != 1 {
		A = 0
		H = ao
		av = ap
		aw = aq
		goto s
	}
	ar = am
	as = ao
	at = ap
	au = aq
	goto r
t:
	C = 1
	*I(p.Add(a, v(u(e))+4)) = C
	aJ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(k == aJ))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(h == aJ))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(k == C))
	by = base.B2i32(h == C)
	*B(p.Add(a, v(u(e))+9)) = b(by)
	if h == C {
		goto z
	}
	aK = C
A:
	if A != 0 {
		goto B
	}
	aL = 1
C:
	*I(p.Add(a, u(e))) = aL
	goto c
u:
	bx = Fn29628(m, h, A)
	a = m.M
	aF = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(k == aF))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(h == aF))
	*I(p.Add(a, u(e))) = bx
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(k == aG))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(h == aG))
	aH = 1
	if k == aH {
		goto D
	}
	aI = aH
E:
	*I(p.Add(a, v(u(e))+4)) = aI
	goto c
v:
	aB = 1
	if k == aB {
		goto F
	}
	aC = aB
G:
	*I(p.Add(a, v(u(e))+4)) = aC
	bw = Fn29628(m, h, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bw
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(h != aD))
	aE = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(h != aE))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(k != aE))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(k != aD))
	goto c
w:
	ay = 3
	goto x
F:
	aC = 3
	goto G
D:
	aI = 3
	goto E
z:
	aK = 3
	goto A
B:
	aL = aK
	goto C
h:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = cr
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = cs
	base.MemoryCopy(m, c+56, l2+24, i(144))
	bG = *I(p.Add(a, u(n)))
	if u(bG) < 2 {
		goto H
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(U)
	if aN&U != 0 {
		goto I
	}
	aO = U
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = aO
	bH = i(*B(p.Add(a, v(u(e))+11)))
	a6 = bH
K:
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = a7
	a8 = base.B2i32(z != 1)
	if z != 1 {
		goto L
	}
	a9 = a7
M:
	ba = l3 + a9
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(ba+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(ba+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = cw
	y = l3 + a8*56
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(y+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = cx
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(y+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(y+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = cz
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(y+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cA
	*I(p.Add(a, v(u(c))+128)) = 2
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	bb = 3
	*I(p.Add(a, v(u(c))+72)) = bb
	if z != 1 {
		goto N
	}
	bc = a6
O:
	if bc&1 != 0 {
		goto P
	}
	bd = 4
Q:
	*I(p.Add(a, v(u(c))+56)) = bd
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 8)))
	*J(p.Add(a, v(u(c))+96)) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 8)))
	*J(p.Add(a, v(u(c))+160)) = cC
	Fn32933(m, l4, c+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto R
	}
	l = a8&aN ^ 1
	goto a
y:
	bE = i(*B(p.Add(a, v(u(e))+9)))
	if bE != 1 {
		l = r
		goto a
	}
	bF = i(*B(p.Add(a, v(u(e))+10)))
	if bF&1 != 0 {
		l = r
		goto a
	}
	goto h
H:
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = cu
	aP = i(*B(p.Add(a, v(u(e))+11)))
	if aP != 1 {
		goto S
	}
	aQ = c + 16
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bI = m.G0
	f = bI - 48
	m.G0 = f
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bJ != 0 {
		goto i
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = aS
	be = 9221120237041090560
	*J(p.Add(a, v(u(f))+16)) = be
	*J(p.Add(a, v(u(f))+8)) = be
	*I(p.Add(a, u(f))) = aS
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = cD
	cE = *D(p.Add(a, v(u(aR))+8))
	*D(p.Add(a, v(u(f))+32)) = cE
	aT = l1 + 16
	V = 0
T:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(aU+-8)), 0, 8)))
	*D(p.Add(a, v(u(f))+16)) = cF
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(aU+-16)), 0, 8)))
	*D(p.Add(a, v(u(f))+8)) = cG
	bK = Fn29296(m, f+24, f)
	a = m.M
	if bK == 0 {
		goto j
	}
	bL = *I(p.Add(a, u(l1)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 84, 4)))
	if u(bM) <= u(V) {
		goto j
	}
	Fn30232(m, aT)
	a = m.M
	V = V + 1
	goto T
I:
	aO = 4
	goto J
k:
	F = c + 8
	if ai != 0 {
		goto l
	}
	if T != aj {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
b:
	cg = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = cg
	ch = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = ch
	*I(p.Add(a, v(u(c))+4)) = 0
	o = c + 32
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if u(ak+-1) < 2 {
		goto U
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if 1 < u(ci+-1) {
		goto V
	}
U:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(o))+24)) = cj
V:
	ck = base.B2i32(ak != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 1))) = b(ck)
	if ak != 3 {
		goto W
	}
	*I(p.Add(a, v(u(o))+40)) = 4
W:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	switch cl + -2 {
	case 0:
		goto X
	case 1:
		a4 = 4
		goto m
	default:
	}
Y:
	cm = *I(p.Add(a, v(u(c))+72))
	a5 = 4
	cn = *I(p.Add(a, v(u(c))+136))
	co = base.B2i32(cm == a5) & base.B2i32(cn == a5)
	*B(p.Add(a, v(u(c))+132)) = b(co)
	a6 = aP
	goto K
S:
	R = 0
	a2 = 16
	a3 = c + a2
	S = *I(p.Add(a, v(u(l1))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	cb = m.G0
	x = cb - a2
	m.G0 = x
	cc = Fn29296(m, ah, S)
	a = m.M
	if cc != 0 {
		E = R
		goto d
	}
	cd = Fn29296(m, ah, ag)
	a = m.M
	if cd != 0 {
		E = R
		goto d
	}
	ce = Fn29296(m, S, ag)
	a = m.M
	if ce != 0 {
		E = R
		goto d
	}
	cR = Fn30095(m, S, ah, a3)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cR
	cS = Fn30095(m, S, ag, a3)
	a = m.M
	*D(p.Add(a, u(x))) = cS
	cf = Fn30049(m, x+8, x)
	a = m.M
	E = cf
d:
	m.G0 = x + 16
	T = E
	ai = E
	aj = R
	goto k
Z:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Y = 0
	bP = m.G0
	s = bP - 16
	m.G0 = s
	bQ = Fn29296(m, X, K)
	a = m.M
	if bQ != 0 {
		L = Y
		goto e
	}
	bR = Fn29296(m, X, W)
	a = m.M
	if bR != 0 {
		L = Y
		goto e
	}
	bS = Fn29296(m, K, W)
	a = m.M
	if bS != 0 {
		L = Y
		goto e
	}
	cH = Fn30095(m, K, X, aQ)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = cH
	cI = Fn30095(m, K, W, aQ)
	a = m.M
	*D(p.Add(a, u(s))) = cI
	bT = Fn30049(m, s+8, s)
	a = m.M
	L = bT
e:
	m.G0 = s + 16
	aV = 16
	aW = c + aV
	N = *I(p.Add(a, v(u(l1))+8))
	Z = *I(p.Add(a, v(u(l1))+12))
	aa = *I(p.Add(a, u(H)))
	ab = 0
	bU = m.G0
	t = bU - aV
	m.G0 = t
	bV = Fn29296(m, aa, N)
	a = m.M
	if bV != 0 {
		O = ab
		goto f
	}
	bW = Fn29296(m, aa, Z)
	a = m.M
	if bW != 0 {
		O = ab
		goto f
	}
	bX = Fn29296(m, N, Z)
	a = m.M
	if bX != 0 {
		O = ab
		goto f
	}
	cJ = Fn30095(m, N, aa, aW)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = cJ
	cK = Fn30095(m, N, Z, aW)
	a = m.M
	*D(p.Add(a, u(t))) = cK
	bY = Fn30049(m, t+8, t)
	a = m.M
	O = bY
f:
	m.G0 = t + 16
	aX = c + 16
	P = *I(p.Add(a, v(u(l1))+8))
	ac = *I(p.Add(a, v(u(l1))+12))
	bZ = m.G0
	g = bZ - 48
	m.G0 = g
	b0 = i(*B(p.Add(a, v(u(l1))+32)))
	if b0 != 0 {
		goto n
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	aZ = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = aZ
	bf = 9221120237041090560
	*J(p.Add(a, v(u(g))+16)) = bf
	*J(p.Add(a, v(u(g))+8)) = bf
	*I(p.Add(a, u(g))) = aZ
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = cL
	cM = *D(p.Add(a, v(u(aY))+8))
	*D(p.Add(a, v(u(g))+32)) = cM
	a0 = l1 + 16
	ad = 0
aa:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(a1+-8)), 0, 8)))
	*D(p.Add(a, v(u(g))+16)) = cN
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(a1+-16)), 0, 8)))
	*D(p.Add(a, v(u(g))+8)) = cO
	b1 = Fn29296(m, g+24, g)
	a = m.M
	if b1 == 0 {
		goto o
	}
	b2 = *I(p.Add(a, u(l1)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 84, 4)))
	if u(b3) <= u(ad) {
		goto o
	}
	Fn30232(m, a0)
	a = m.M
	ad = ad + 1
	goto aa
i:
	bO = *I(p.Add(a, v(u(l1))+16))
	m.G0 = f + 48
	W = bO + -24
	goto Z
j:
	bN = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bN)
	goto i
ab:
	af = 0
	b6 = m.G0
	w = b6 - 16
	m.G0 = w
	b7 = Fn29296(m, ae, P)
	a = m.M
	if b7 != 0 {
		Q = af
		goto g
	}
	b8 = Fn29296(m, ae, ac)
	a = m.M
	if b8 != 0 {
		Q = af
		goto g
	}
	b9 = Fn29296(m, P, ac)
	a = m.M
	if b9 != 0 {
		Q = af
		goto g
	}
	cP = Fn30095(m, P, ae, aX)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = cP
	cQ = Fn30095(m, P, ac, aX)
	a = m.M
	*D(p.Add(a, u(w))) = cQ
	ca = Fn30049(m, w+8, w)
	a = m.M
	Q = ca
g:
	m.G0 = w + 16
	T = O
	ai = L
	aj = Q
	goto k
n:
	b5 = *I(p.Add(a, v(u(l1))+16))
	m.G0 = g + 48
	ae = b5 + -24
	goto ab
o:
	b4 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b4)
	goto n
l:
	if aj*T == -1 {
		goto ac
	}
	if ai == -1 {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto b
ac:
	if T == -1 {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto b
ad:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto b
ae:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto b
m:
	*I(p.Add(a, v(u(o))+104)) = a4
	goto Y
X:
	a4 = 1
	goto m
L:
	a9 = 24
	goto M
N:
	bc = cp
	goto O
P:
	bd = bb
	goto Q
R:
	return 0
}
func Fn44208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, q, ag, ah, r, R, s, c, ai, aj, y, S, ak, z, T, al i
	var A, C, am, D, U, t, V, E, W, F, an, G, H, ao, K, L i
	var ap, aq, ar, as, at, X, d, l, au, e, w, f, g, Y, h, N i
	var Z, aa, O, n, av, aw, o, ax, x, ab, ay, ac, az, aA, P, Q i
	var ad, aB, aC, aD, aE, aF, ae i
	var aG j
	_, _, _ = ap, as, aE
	af = m.G0
	q = af - 16
	m.G0 = q
	if l2 != 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(l0))+132)) = ag + 1
g:
	ae = 0
h:
	m.G0 = q + 16
	return ae
i:
	aE = Fn9629(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ae = 1534
	goto h
j:
	Fn43585(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	r = *I(p.Add(a, v(u(l0))+272))
	if u(l2) < u(ah-r) {
		ad = r
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+268))
	s = r - R
	if u(s^-1) < u(l2) {
		goto k
	}
	if u(s) <= u(-1025-l2) {
		goto l
	}
k:
	c = Fn9626(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = 0
	S = Fn64572(m, aj, 65536, y, y)
	a = m.M
	if S == y {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 1
m:
	ak = *I(p.Add(a, u(c)))
	z = 0
	T = Fn64572(m, ak, 2, z, z)
	a = m.M
	if T == z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 11022
n:
	al = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, al, 512, A, A)
	a = m.M
	if C == A {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 4
	*I(p.Add(a, u(C))) = 305676
o:
	am = *I(p.Add(a, u(c)))
	D = 0
	U = Fn64572(m, am, 128, D, D)
	a = m.M
	if U == D {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 8489
p:
	t = 29
q:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[7]))), 0, 1))))
	if V == 47 {
		goto d
	}
	if V == 92 {
		goto d
	}
	E = -1
	W = t + E
	if W != E {
		t = W
		goto q
	}
	F = E
r:
	an = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, an, 64, G, G)
	a = m.M
	if H == G {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 28 - F
	*I(p.Add(a, u(H))) = F + 505023
s:
	ao = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, ao, 256, K, K)
	a = m.M
	if L == K {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 15
	*I(p.Add(a, u(L))) = 537285
t:
	ap = Fn9627(m, c, 11022, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto u
	}
	goto i
c:
	if l2 == 0 {
		goto v
	}
	base.MemoryCopy(m, ad, l1, l2)
v:
	aB = *I(p.Add(a, v(u(l0))+272))
	*I(p.Add(a, v(u(l0))+272)) = aB + l2
	aC = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aC + 1
	goto g
l:
	X = l2 + s + 1023
	d = X & -1024
	if d == 0 {
		P = r
		Q = R
		goto e
	}
	l = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	e = l0 + au
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	f = *I(p.Add(a, v(u(e))+144))
	g = w - f
	if u(d) <= u(g) {
		goto w
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	h = d - g
	if u(Y-w) < u(h) {
		goto x
	}
	if h == 0 {
		goto y
	}
	base.MemoryFill(m, w, i(0), h)
y:
	*I(p.Add(a, v(u(e))+148)) = w + h
	o = l
b:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ax)), 144, 4)))
	ab = *I(p.Add(a, v(u(l0))+268))
	if x != ab {
		goto z
	}
	ay = *I(p.Add(a, v(u(l0))+272))
	P = ay
	Q = ab
e:
	*I(p.Add(a, v(u(l0))+276)) = Q + d
	ad = P
	goto c
a:
	return 0
d:
	F = t
	goto r
u:
	ar = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	as = Fn9629(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
w:
	if u(g) <= u(d) {
		o = l
		goto b
	}
	*I(p.Add(a, v(u(e))+148)) = f + d
	o = l
	goto b
x:
	if X <= -1 {
		goto j
	}
	N = Y - f
	Z = N << 1
	if u(d) < u(Z) {
		goto A
	}
	aa = d
B:
	if u(N) < 1073741823 {
		goto C
	}
	O = 2147483647
D:
	n = Fn9012(m, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h == 0 {
		goto E
	}
	base.MemoryFill(m, n+g, i(0), h)
E:
	if g == 0 {
		goto F
	}
	base.MemoryCopy(m, n, f, g)
F:
	*I(p.Add(a, v(u(e))+152)) = n + O
	*I(p.Add(a, v(u(e))+148)) = n + d
	*I(p.Add(a, v(u(e))+144)) = n
	if f == 0 {
		o = l
		goto b
	}
	Fn9018(m, f, N)
	a = m.M
	aw = *I(p.Add(a, u(l0)))
	o = aw
	goto b
A:
	aa = Z
	goto B
C:
	O = aa
	goto D
z:
	*I(p.Add(a, v(u(l0))+268)) = x
	ac = x + s
	*I(p.Add(a, v(u(l0))+272)) = ac
	az = *I(p.Add(a, v(u(l0))+40))
	aA = *I(p.Add(a, v(u(l0))+140))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 42, 1))) = b(base.B2i32(aA != 0))
	P = ac
	Q = x
	goto e
}
func Fn44662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, U, V, W, X, Y, d, e, Z, aa, ab, f, ac, ad, ae, af i
	var ag, g, h, ah, k, ai, aj, ak, l, al, n, b, o, q, am, an i
	var ao, ap, aq, r, s, ar, t, as, at, au, av, w, x, aw, ax, ay i
	var az, aA, y, z, aB, A, aC, aD, aE, aF, C, D, aG, aH, aI, aJ i
	var aK, E, F, aL, G, aM, aN, aO, aP, aQ, H, K, aR, aS, aT, aU i
	var aV, aW, L, N, aX, aY, aZ, a0, a1, O, P, a2 i
	var Q, R, T, a3, a4, a5, a6 j
	c = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l3+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = c
		goto b
	}
	X = *I(p.Add(a, u(l3)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	d = i(u((32-base.I32_clz(Y))&255*575)>>12) + 2
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Z + d
	aa = Fn44663(m, 1, l3+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = aa + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l3+88)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		g = c
		goto c
	}
	ag = *I(p.Add(a, v(u(l3))+80))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	g = i(u((64-base.I32_wrap_i64(base.I64_clz((Q>>63^Q)<<1)))*575)>>12) + 2
c:
	h = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = ah + g
	k = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l3+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		o = k
		goto d
	}
	l = *I(p.Add(a, v(u(l3))+120))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if n < 0 {
		goto e
	}
	b = n
f:
	o = b + i(u((32-base.I32_clz(b))*575)>>12) + 2
d:
	q = *I(p.Add(a, u(l2)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = am + o
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 176, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l3+168)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		r = k
		goto g
	}
	aq = *I(p.Add(a, v(u(l3))+160))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	r = i(u((64-base.I32_wrap_i64(base.I64_clz((R>>63^R)<<1)))*575)>>12) + 2
g:
	s = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = ar + r
	t = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 216, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l3+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		w = t
		goto h
	}
	av = *I(p.Add(a, v(u(l3))+200))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	w = i(u((64-base.I32_wrap_i64(base.I64_clz((T>>63^T)<<1)))*575)>>12) + 2
h:
	x = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = aw + w
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 256, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l3+248)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		y = t
		goto i
	}
	aA = *I(p.Add(a, v(u(l3))+240))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	y = i(u((64-base.I32_wrap_i64(base.I64_clz(a3)))*575)>>12) + 2
i:
	z = *I(p.Add(a, u(l2)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = aB + y
	A = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 296, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l3+288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		C = A
		goto j
	}
	aF = *I(p.Add(a, v(u(l3))+280))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	C = i(u((64-base.I32_wrap_i64(base.I64_clz(a4)))*575)>>12) + 2
j:
	D = *I(p.Add(a, u(l2)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = aG + C
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 336, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l3+328)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		E = A
		goto k
	}
	aK = *I(p.Add(a, v(u(l3))+320))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
	E = i(u((64-base.I32_wrap_i64(base.I64_clz(a5)))*575)>>12) + 2
k:
	F = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(F))) = aL + E
	G = 0
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 376, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, l3+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		H = G
		goto l
	}
	aP = *I(p.Add(a, v(u(l3))+360))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	H = i(u((32-base.I32_clz(aQ))*575)>>12) + 2
l:
	K = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(K))) = aR + H
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 416, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l3+408)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		L = G
		goto m
	}
	aV = *I(p.Add(a, v(u(l3))+400))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	L = i(u((32-base.I32_clz(aW))*575)>>12) + 2
m:
	N = *I(p.Add(a, u(l2)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(N))) = aX + L
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 456, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l3+448)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		O = 0
		goto n
	}
	a1 = *I(p.Add(a, v(u(l3))+440))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	O = i(u((64-base.I32_wrap_i64(base.I64_clz(a6)))*575)>>12) + 2
n:
	P = *I(p.Add(a, u(l2)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = a2 + O
	return
a:
	return
e:
	b = al
	goto f
}
func Fn44935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ah, c, H, ai, aj, ak, K, L, d, r, N, O, al, P, am i
	var Q, an, s, ao, l, t, ap, aq, w, ar, g, x, R, as, y, at i
	var au, av, T, U, n, z, V, W, X, aw, ax, Y, ay, az, Z, aA i
	var aa, aB, aC, aD, aE, aF, A, C, e, h, k, aG, aH, aI, ab, aJ i
	var aK, aL, aM, o, aN, aO i
	var f, D, ac, aP, ad, ae, af, ag, E, q, F, aQ, aR, aS j
	_, _ = aL, aN
	G = 0
	ah = m.G0
	c = ah - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(G)
	*I(p.Add(a, v(u(c))+72)) = l0
	if 7 < u(l2) {
		goto i
	}
	H = 0
	Fn52178(m, 1773, H, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	o = 2
d:
	aN = Fn43801(m, c+72)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto g
	}
	m.G0 = c + 80
	return o
e:
	o = 2
	goto d
b:
	aK = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn43801(m, c+72)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
g:
	return 0
i:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	aj = base.B2i32(144115188075855871 < v(f))
	*I(p.Add(a, v(u(c))+48)) = aj
	D = 72057594037927935
	ak = base.B2i32(v(D) < v(f))
	*B(p.Add(a, v(u(c))+64)) = b(ak)
	if v(D) < v(f) {
		goto j
	}
	ac = f & D
k:
	*J(p.Add(a, v(u(c))+56)) = ac
	if 144115188075855871 < v(f) {
		goto l
	}
	K = l0 + 44
	L = G
	d = 8
	r = 0
m:
	aP = *J(p.Add(a, v(u(c))+56))
	if v(aP) <= v(base.I64_extend_i32_u(r)) {
		goto n
	}
	N = l2 - d
	if 15 < u(N) {
		goto o
	}
	O = 0
	Fn52178(m, 1773, O, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto e
j:
	ac = j(v(f)>>8) & 281474976710655
	goto k
l:
	ab = 0
	Fn52178(m, 1773, ab, ab)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto e
c:
	aG = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aG {
		goto p
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aI = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
p:
	if k != 0 {
		L = e
		d = h
		r = r + 1
		goto m
	}
	o = e
	goto d
f:
	e = 2
	h = A
	k = C
	goto c
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aF = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
n:
	if l3 != 0 {
		goto r
	}
	if l2 == d {
		goto h
	}
	aa = 0
	Fn52178(m, 1773, aa, aa)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto e
o:
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ad
	*J(p.Add(a, v(u(c))+16)) = ad
	P = Fn9646(m, c+32, 9359917)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	Q = Fn65743(m, c+16, l1+d, N, c+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q != 0 {
		goto s
	}
	s = 0
	Fn52178(m, 1773, s, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = d
	C = s
	goto f
s:
	l = Q + d
	if 7 < u(l2-l) {
		goto t
	}
	t = 0
	Fn52178(m, 1773, t, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = l
	C = t
	goto f
t:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	w = Fn44950(m, aq, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = l + 8
	x = 0
	if w < x {
		A = g
		C = x
		goto f
	}
	R = Fn44908(m, l0, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if R != 0 {
		e = R
		h = g
		k = x
		goto c
	}
	if v(ae) <= v(base.I64_extend_i32_u(i(u(l2-g)>>4))) {
		goto u
	}
	y = 0
	Fn52178(m, 1773, y, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = 2
	h = g
	k = y
	goto c
u:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	av = *I(p.Add(a, v(u(l0))+40))
	if av < 0 {
		goto v
	}
	T = K
w:
	U = w << 2
	*I(p.Add(a, v(u(c))+12)) = T + U + -4
	af = 0
	n = g
	ag = af
	E = af
x:
	z = base.B2i32(v(ae) <= v(E))
	if z == 0 {
		goto y
	}
	e = L
	h = n
	k = z
	goto c
v:
	T = au
	goto w
y:
	V = n + 16
	W = l1 + n
	q = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if q <= ag {
		goto z
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(W+8)), 0, 8)))
	if q < F {
		goto A
	}
z:
	X = 0
	Fn52178(m, 1773, X, X)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = 2
	h = V
	k = z
	goto c
A:
	ax = *I(p.Add(a, v(u(c))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if Y == 0 {
		goto B
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	if aQ <= q {
		goto C
	}
B:
	ay = *I(p.Add(a, v(u(l0))+44))
	az = *I(p.Add(a, v(u(l0))+40))
	if az < 0 {
		goto D
	}
	Z = K
E:
	*I(p.Add(a, v(u(c))+12)) = Z + U + -4
C:
	Fn44909(m, l0, c+12, q, F, c+72)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = V
	ag = F
	E = E + 1
	goto x
D:
	Z = ay
	goto E
h:
	o = 0
	goto d
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	goto h
	goto b
}
func Fn45588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, c, l, aw, ax, e, A, C, R, G, ay, t, T, U, az, V i
	var h, W, X, Y, H, K, k, aA, aB, Z, n, aC, aD, aE, aF, aG i
	var aa, o, aH, aI, aJ, aK, aL, aM, ab, aN, aO, q, aP, aQ, aR, aS i
	var aT, ac, r, aU, aV, aW, aX, aY, ad, D, ae, L, aZ, w, af, ag i
	var a0, E, d, a1, s, N, ah, O, x, f, y, ai, a2, aj, a3, ak i
	var al, F, z, am, g, a4, an, ao, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, ap, bm, bn, bo, bp, bq, br i
	var P, aq, ar, as, bs, Q i
	var at, bt, au, bu, bv, bw j
	_, _ = ay, aZ
	av = m.G0
	c = av - 32
	m.G0 = c
	l = l0 + 4
	aw = Fn9471(m, l1, 230721)
	a = m.M
	if aw != 0 {
		goto m
	}
	e = 1
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A == 0 {
		goto c
	}
	C = A
	R = l
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	ay = base.B2i32(G < e)
	if G < e {
		goto p
	}
	t = C
q:
	if G < e {
		goto r
	}
	T = 0
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(C+T)), 0, 4)))
	if U != 0 {
		C = U
		R = t
		goto o
	}
	if t == l {
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if az <= e {
		E = t
		goto d
	}
c:
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = at
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = at
	*I(p.Add(a, v(u(c))+4)) = c + 8
	V = c + 4
	if A == 0 {
		H = l
		K = l
		goto e
	}
	h = A
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if W <= e {
		goto t
	}
	X = *I(p.Add(a, u(h)))
	if X != 0 {
		h = X
		goto f
	}
	H = h
	K = h
e:
	k = Fn9012(m, 32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto u
	}
	au = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = k
	*I(p.Add(a, v(u(k))+16)) = e
	*I(p.Add(a, v(u(k))+8)) = H
	*I(p.Add(a, v(u(k))+20)) = k + 24
	aM = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if ab == 0 {
		goto v
	}
	*I(p.Add(a, u(l0))) = ab
v:
	aN = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, aN, k)
	a = m.M
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + 1
	q = *I(p.Add(a, v(u(c))+8))
	if q == 0 {
		goto w
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn45590(m, V, aP)
	a = m.M
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn45590(m, V, aQ)
	a = m.M
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 27, 1))))
	if -1 < aR {
		goto x
	}
	aS = *I(p.Add(a, v(u(q))+16))
	aT = *I(p.Add(a, v(u(q))+24))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
x:
	Fn9018(m, q, 32)
	a = m.M
w:
	ac = c + 16
	r = *I(p.Add(a, v(u(c))+20))
	if r == 0 {
		goto y
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn45590(m, ac, aU)
	a = m.M
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn45590(m, ac, aV)
	a = m.M
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 27, 1))))
	if -1 < aW {
		goto z
	}
	aX = *I(p.Add(a, v(u(r))+16))
	aY = *I(p.Add(a, v(u(r))+24))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
z:
	Fn9018(m, r, 32)
	a = m.M
y:
	ad = *I(p.Add(a, v(u(l0))+4))
	if ad == 0 {
		goto g
	}
	D = ad
	ae = l
A:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	aZ = base.B2i32(L < e)
	if L < e {
		goto B
	}
	w = D
C:
	if L < e {
		goto D
	}
	af = 0
E:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D+af)), 0, 4)))
	if ag != 0 {
		D = ag
		ae = w
		goto A
	}
	if w == l {
		goto g
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if a0 <= e {
		E = w
		goto d
	}
g:
	E = l
d:
	d = Fn9646(m, c, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	s = E + 20
	N = E + 24
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if ah != 0 {
		goto F
	}
	F = N
	z = N
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = F
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if am != 0 {
		goto G
	}
	g = Fn9012(m, 32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = s
	an = g + 16
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(ao)
	a5 = i(*S(p.Add(a, v(u(d))+11)))
	if a5 < ao {
		goto H
	}
	bu = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bu
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = a6
I:
	bj = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*J(p.Add(a, u(g))) = 0
	*I(p.Add(a, v(u(g))+8)) = bk
	*I(p.Add(a, u(z))) = g
	bl = *I(p.Add(a, u(s)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if ap == 0 {
		goto J
	}
	*I(p.Add(a, u(s))) = ap
J:
	bm = *I(p.Add(a, v(u(s))+4))
	Fn13373(m, bm, g)
	a = m.M
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, v(u(s))+8)) = bn + 1
G:
	bo = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bo {
		goto K
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
K:
	if am != 0 {
		Q = 1
		goto b
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if br != 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
L:
	P = 0
M:
	aq = l0 + 24 + P
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar == 0 {
		goto N
	}
	as = P + 4
	if as == 1024 {
		goto j
	}
	P = as
	goto M
m:
	ax = Fn9471(m, l1, 20821)
	a = m.M
	e = base.B2i32(ax == 0)
	goto n
b:
	m.G0 = c + 32
	return Q
p:
	t = R
	goto q
r:
	T = 4
	goto s
O:
	aa = c + 16
	o = *I(p.Add(a, v(u(c))+20))
	if o == 0 {
		goto P
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn45590(m, aa, aH)
	a = m.M
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn45590(m, aa, aI)
	a = m.M
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 27, 1))))
	if -1 < aJ {
		goto Q
	}
	aK = *I(p.Add(a, v(u(o))+16))
	aL = *I(p.Add(a, v(u(o))+24))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
Q:
	Fn9018(m, o, 32)
	a = m.M
P:
	Q = 1
	goto b
R:
	H = h
	K = h + 4
	goto e
t:
	if e <= W {
		goto O
	}
	Y = *I(p.Add(a, v(u(h))+4))
	if Y != 0 {
		h = Y
		goto f
	}
	goto R
u:
	aB = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = c + 16
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if n == 0 {
		goto S
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn45590(m, Z, aC)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn45590(m, Z, aD)
	a = m.M
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 27, 1))))
	if -1 < aE {
		goto T
	}
	aF = *I(p.Add(a, v(u(n))+16))
	aG = *I(p.Add(a, v(u(n))+24))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
T:
	Fn9018(m, n, 32)
	a = m.M
S:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
h:
	return 0
B:
	w = ae
	goto C
D:
	af = 4
	goto E
i:
	bf = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bg {
		goto U
	}
	bh = *I(p.Add(a, u(d)))
	bi = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto h
F:
	x = N
	y = ah
	O = x
	f = y
k:
	ai = f + 16
	a2 = Fn15126(m, d, ai)
	a = m.M
	if -1 < base.I32_extend8_s(a2) {
		goto V
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aj != 0 {
		x = f
		y = aj
		O = x
		f = y
		goto k
	}
	F = f
	z = f
	goto a
W:
	F = f
	z = ak
	goto a
V:
	a3 = Fn15126(m, ai, d)
	a = m.M
	if -1 < base.I32_extend8_s(a3) {
		F = f
		z = O
		goto a
	}
	ak = f + 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if al != 0 {
		x = ak
		y = al
		O = x
		f = y
		goto k
	}
	goto W
H:
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, an, a7, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		goto I
	}
	ba = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+20)), 4, 1))))
	if bb != 1 {
		goto l
	}
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
	if -1 < bc {
		goto l
	}
	bd = *I(p.Add(a, v(u(g))+16))
	be = *I(p.Add(a, v(u(g))+24))
	Fn9018(m, bd, be&2147483647)
	a = m.M
l:
	Fn9018(m, g, 32)
	a = m.M
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto i
j:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = bs + 1
	Q = base.B2i32(ar != 0)
	goto b
N:
	*I(p.Add(a, u(aq))) = l2
	goto j
}
func Fn49961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, d, A, B, C, D, E, e, F, G, s, H, g, c, K i
	var h, L, N, O, P, Q, k, R, T, U, l, V, W, X, t, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, f, ak, al, n, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, w, o, x i
	var q, r, aQ, aR, aS, aT, aU i
	var y, aV, aW, aX, aY, aZ, a0 j
	z = m.G0
	b = z - 80
	m.G0 = b
	d = Fn46546(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = D
g:
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	s = m.T0[G].(func(*base.Module, i) i)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if e == s {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = g
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = y
	*I(p.Add(a, v(u(b))+60)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = g
	*J(p.Add(a, v(u(b))+48)) = y
	c = Fn46546(m, e+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	h = Fn11138(m, b+36, 311932)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, c, h, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if P != 0 {
		n = 1
		goto i
	}
	k = Fn11138(m, b+24, 124291)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	T = Fn46411(m, c, k, b+60)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	if T != 0 {
		f = 1
		goto j
	}
	l = Fn11138(m, b+12, 358470)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	t = m.T0[X].(func(*base.Module, i, i, i) i)(m, c, l, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	ai = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ai {
		f = t
		goto j
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aj)
	a = m.M
	f = t
j:
	ak = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < ak {
		n = f
		goto i
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, al)
	a = m.M
	n = f
i:
	am = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, an)
	a = m.M
l:
	if n != 0 {
		goto m
	}
	ao = *I(p.Add(a, v(u(b))+60))
	Fn46625(m, l0, ao, b+64, b+48, l2, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 64, 4)))
	m.T0[aK].(func(*base.Module, i))(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < aM {
		goto n
	}
	aN = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, aN)
	a = m.M
n:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < aO {
		goto o
	}
	aP = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, aP)
	a = m.M
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if w == 0 {
		goto p
	}
	o = w
q:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if x != 0 {
		o = x
		goto q
	}
	e = o
	goto g
b:
	aR = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 4)))
	m.T0[aT].(func(*base.Module, i))(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
a:
	return 0
c:
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 4)))
	m.T0[aH].(func(*base.Module, i))(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.G0 = b + 80
	return base.B2i32(e != s)
m:
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 64, 4)))
	m.T0[aA].(func(*base.Module, i))(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < aC {
		goto r
	}
	aD = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, aD)
	a = m.M
r:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < aE {
		goto c
	}
	aF = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, aF)
	a = m.M
	goto c
h:
	au = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < av {
		goto s
	}
	aw = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, aw)
	a = m.M
s:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < ax {
		goto t
	}
	ay = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, ay)
	a = m.M
t:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto b
d:
	aq = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto u
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 64, 4)))
	m.T0[as].(func(*base.Module, i))(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
u:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto h
e:
	af = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < ag {
		goto v
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, ah)
	a = m.M
v:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto d
f:
	ac = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ad {
		goto w
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, ae)
	a = m.M
w:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto e
k:
	Z = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < aa {
		goto x
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, ab)
	a = m.M
x:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto f
p:
	q = e
y:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if base.B2i32(q == aQ) == 0 {
		q = r
		goto y
	}
	e = r
	goto g
}
func Fn51216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, aS, e, Z, aa, ab, aT, aU, aV, aW, aX, aY, f, n, ac, aZ i
	var a0, a1, ad, ae, L, a2, af, ag, ah, ai, aj, c, a3, s, z, t i
	var w, ak, a4, al, am, g, q, a5, a6, a7, an, a8, ao, ap, aq, a9 i
	var ar, as, ba, N, bb, l, bc, at, au, av, x, r, o, O, aw, ax i
	var bd, be, ay, az, bf, aA, aB, bg, aC, bh, aD, aE, bi, P, bj, Q i
	var R, bk, bl, bm, bn, aF, aG, bo, T, bp, bq, br, bs, bt, aH, A i
	var bu, h, C, aI, bv, bw, aJ, aK, bx, E, by, bz, bA, U, bB, F i
	var bC, k, G, aL, bD, bE, aM, aN, bF, H, bG, bH, V, bI, bJ, aO i
	var aP, bK, W, bL, X, bM, bN, aQ, aR i
	var y, bO, bP, bQ, Y, bR, bS, bT, bU, bV j
	var bW, bX d
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bi, bo, br, bs, bv, by, bz, bD, bG, bH, bK, bM, bN
	K = 0
	y = 0
	aS = m.G0
	e = aS - 96
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = y
	*J(p.Add(a, u(e))) = y
	*B(p.Add(a, v(u(e))+24)) = b(K)
	*J(p.Add(a, v(u(e))+16)) = y
	Z = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	if ab == K {
		X = Z
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab&-2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4))) = e
	aX = m.T0[aW].(func(*base.Module, i, i, i, i, i) i)(m, aa+20, aT, aU, e+76, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		X = Z
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if u(ac) <= u(n) {
		goto e
	}
	aZ = Fn51217(m, n, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(f))+4)) = aZ + 56
g:
	X = 0
b:
	bM = Fn50969(m, e+24)
	a = m.M
	bN = Fn7946(m, e)
	a = m.M
	m.G0 = e + 96
	return X
h:
	bt = *I(p.Add(a, v(u(c))+4))
	aH = *I(p.Add(a, v(u(f))+4))
	A = bk + 56
	bu = m.G0
	h = bu - 32
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = A
	*I(p.Add(a, v(u(h))+24)) = A
	*I(p.Add(a, v(u(h))+8)) = f
	*I(p.Add(a, v(u(h))+16)) = h + 28
	*I(p.Add(a, v(u(h))+12)) = h + 24
	C = n
	aI = A
i:
	if C == aH {
		goto j
	}
	bv = Fn51221(m, aI, C)
	a = m.M
	bw = *I(p.Add(a, v(u(h))+28))
	aJ = 56
	aK = bw + aJ
	*I(p.Add(a, v(u(h))+28)) = aK
	C = C + aJ
	aI = aK
	goto i
a:
	bq = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	br = Fn50969(m, e+24)
	a = m.M
	bs = Fn7946(m, e)
	a = m.M
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	return 0
e:
	ad = *I(p.Add(a, u(f)))
	ae = base.I32_div_s(n-ad, i(56))
	L = ae + 1
	if u(L) < 76695845 {
		goto k
	}
	Fn51218(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = n
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
k:
	af = 56
	ag = base.I32_div_s(ac-ad, af)
	ah = ag << 1
	if u(L) < u(ah) {
		goto l
	}
	ai = L
m:
	if u(ag) < 38347922 {
		goto n
	}
	aj = 76695844
o:
	c = Fn51219(m, e+af, aj, ae, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if s == z {
		goto p
	}
	Q = z
	R = s
c:
	bk = Fn51217(m, R, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	goto h
l:
	ai = ah
	goto m
n:
	aj = ai
	goto o
d:
	bm = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
q:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bn == aF {
		goto r
	}
	aG = aF + -56
	*I(p.Add(a, v(u(c))+8)) = aG
	bo = Fn50979(m, aG)
	a = m.M
	goto q
p:
	t = *I(p.Add(a, v(u(c))+4))
	w = *I(p.Add(a, u(c)))
	if u(t) <= u(w) {
		goto s
	}
	ak = 56
	a4 = base.I32_div_s(t-w, ak)
	al = base.I32_div_s(a4+1, i(-2))
	am = al * ak
	g = t
t:
	if g == s {
		goto u
	}
	q = g + am
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < a5 {
		goto v
	}
	a6 = *I(p.Add(a, u(q)))
	a7 = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
v:
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(q))) = bP
	an = 8
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g+an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+an)), 0, 4))) = a8
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(ao)
	*B(p.Add(a, u(g))) = b(ao)
	ap = 16
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(g+ap)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q+ap)), 0, 8))) = bW
	aq = 24
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+aq)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+aq)), 0, 1))) = b(a9)
	aQ = 28
	Fn29413(m, q+aQ, g+aQ)
	a = m.M
	aR = 40
	Fn29413(m, q+aR, g+aR)
	a = m.M
	g = g + 56
	goto t
s:
	as = 1
	ba = base.I32_div_s(s-w, i(56))
	if s == w {
		goto w
	}
	N = ba << (uint(as) % 32)
x:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = Fn51219(m, e+76, N, i(u(N)>>2), bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	au = s - t
	av = at + au
	x = 0
y:
	if au == x {
		goto z
	}
	r = at + x
	o = t + x
	O = 0
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bQ
	aw = 8
	ax = o + aw
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+aw)), 0, 4))) = bd
	*I(p.Add(a, u(ax))) = O
	Y = 0
	*J(p.Add(a, u(o))) = Y
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = bX
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 1))) = b(be)
	ay = 36
	az = o + ay
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+ay)), 0, 4))) = bf
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 8))) = bR
	*J(p.Add(a, v(u(o))+28)) = Y
	*I(p.Add(a, u(az))) = O
	aA = 48
	aB = o + aA
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+aA)), 0, 4))) = bg
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8))) = bS
	*J(p.Add(a, v(u(o))+40)) = Y
	*I(p.Add(a, u(aB))) = O
	x = x + 56
	goto y
u:
	*I(p.Add(a, v(u(c))+4)) = t + am
	ar = g + al*56
	*I(p.Add(a, v(u(c))+8)) = ar
	Q = z
	R = ar
	goto c
w:
	N = as
	goto x
z:
	*I(p.Add(a, v(u(c))+8)) = av
	*I(p.Add(a, v(u(l))+8)) = s
	bT = *J(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = w
	*I(p.Add(a, v(u(l))+4)) = t
	*J(p.Add(a, u(c))) = bT
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(l))+12)) = z
	*I(p.Add(a, v(u(c))+12)) = aC
	bh = *I(p.Add(a, v(u(l))+4))
A:
	aD = *I(p.Add(a, v(u(l))+8))
	if bh == aD {
		goto B
	}
	aE = aD + -56
	*I(p.Add(a, v(u(l))+8)) = aE
	bi = Fn50979(m, aE)
	a = m.M
	goto A
C:
	Q = aC
	R = av
	goto c
B:
	P = *I(p.Add(a, u(l)))
	if P == 0 {
		goto D
	}
	bj = *I(p.Add(a, v(u(l))+12))
	Fn9018(m, P, bj-P)
	a = m.M
D:
	goto C
E:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
r:
	T = *I(p.Add(a, u(c)))
	if T == 0 {
		goto F
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, T, bp-T)
	a = m.M
F:
	goto E
G:
	bA = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(f))+4)) = n
	U = *I(p.Add(a, u(f)))
	bB = base.I32_div_s(n-U, i(-56))
	F = bt + bB*56
	bC = m.G0
	k = bC - 32
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4))) = F
	*I(p.Add(a, v(u(k))+24)) = F
	*I(p.Add(a, v(u(k))+8)) = f
	*I(p.Add(a, v(u(k))+16)) = k + 28
	*I(p.Add(a, v(u(k))+12)) = k + 24
	G = U
	aL = F
H:
	if G == n {
		goto I
	}
	bD = Fn51221(m, aL, G)
	a = m.M
	bE = *I(p.Add(a, v(u(k))+28))
	aM = 56
	aN = bE + aM
	*I(p.Add(a, v(u(k))+28)) = aN
	G = G + aM
	aL = aN
	goto H
j:
	bx = 1
	*B(p.Add(a, v(u(h))+20)) = b(bx)
	E = n
J:
	if E != aH {
		by = Fn50979(m, E)
		a = m.M
		E = E + 56
		goto J
	}
	bz = Fn51226(m, h+8)
	a = m.M
	m.G0 = h + 32
	goto G
K:
	*I(p.Add(a, v(u(f))+4)) = A + (bA - n)
	V = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+4)) = V
	*I(p.Add(a, u(f))) = F
	*I(p.Add(a, v(u(c))+8)) = V
	bI = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(f))+8)) = Q
	*I(p.Add(a, v(u(c))+12)) = bI
	*I(p.Add(a, u(c))) = V
	bJ = *I(p.Add(a, v(u(c))+4))
L:
	aO = *I(p.Add(a, v(u(c))+8))
	if bJ == aO {
		goto M
	}
	aP = aO + -56
	*I(p.Add(a, v(u(c))+8)) = aP
	bK = Fn50979(m, aP)
	a = m.M
	goto L
I:
	bF = 1
	*B(p.Add(a, v(u(k))+20)) = b(bF)
	H = U
N:
	if H != n {
		bG = Fn50979(m, H)
		a = m.M
		H = H + 56
		goto N
	}
	bH = Fn51226(m, k+8)
	a = m.M
	m.G0 = k + 32
	goto K
M:
	W = *I(p.Add(a, u(c)))
	if W == 0 {
		goto O
	}
	bL = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, W, bL-W)
	a = m.M
O:
	goto g
}
func Fn52377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var a4, c, a5, n, a6, ar, a7, a8, as, at, au, a9, h, ba, r, f i
	var bb, C, D, av, bc, E, t, F, G, aw, ax, bd, ay, az, H, K i
	var L, aA, be, N, O, P, bf, Q, w, R, S, aB, aC, bg, aD, aE i
	var T, U, V, aF, aG, bh, W, aH, X, o, bi, aI, aJ, aK, bj, k i
	var bk, s, g, bl, Y, Z, aL, bm, aa, x, ab, ac, aM, aN, bn, aO i
	var aP, ad, ae, af, aQ, bo, ag, ah, ai, bp, aj, y, ak, al, aR, aS i
	var bq, aT, aU, am, an, ao, aV, aW, br, ap, aX, aY, aq, aZ, a0, bs i
	var bt, bu, a1, bv i
	var l, e, bw, bx, z, d, by, bz, A, a2, a3, q, bA, bB j
	a4 = m.G0
	c = a4 - 96
	m.G0 = c
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	n = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	l = Fn9459(m, l0, c+72, 10)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a7 != 0 {
		goto p
	}
	a8 = *I(p.Add(a, u(n)))
	if a8 == 0 {
		q = l
		goto c
	}
p:
	if -1 < l {
		e = l
		goto h
	}
	if l != j(-9223372036854775807-1) {
		goto q
	}
	*I(p.Add(a, u(n))) = 68
	e = j(-9223372036854775807 - 1)
h:
	*J(p.Add(a, v(u(c))+64)) = e
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))) = b(as)
	at = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = at
	*I(p.Add(a, v(u(c))+84)) = at
	*I(p.Add(a, v(u(c))+80)) = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 64
	bw = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+56)) = bw
	bx = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+48)) = bx
	au = c + 48
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	h = base.I32_wrap_i64(z)
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	r = base.I32_wrap_i64(j(v(z) >> 32))
	f = (a9-h)<<3 + (ba - r)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+79)), 0, 1))))
	if bb != as {
		goto r
	}
	if 4294967296 <= v(z) {
		goto s
	}
	E = h
	t = f
	F = 0
t:
	if 32 <= u(t) {
		goto u
	}
	K = t
	L = F
	aA = E
v:
	if K == 0 {
		W = L
		goto d
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aH = base.I32_popcnt(be&i(base.Ui32(i(-1))>>(uint(32-K)%32))) + L
w:
	X = *I(p.Add(a, u(n)))
	if X == 68 {
		d = 0
		goto a
	}
	o = i(*B(p.Add(a, u(ar))))
	if 100 < o {
		goto x
	}
	switch o + -69 {
	case 0:
		goto i
	case 1, 3, 4, 5, 7, 9, 10:
		goto e
	case 2:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 11:
		goto m
	default:
	}
	if o == 84 {
		goto n
	}
e:
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = a5
	*I(p.Add(a, v(u(c))+32)) = base.I32_extend8_s(o)
	Fn52183(m, 1, 58, c+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	*I(p.Add(a, u(l3))) = 1
	q = 0
c:
	if l1 == 0 {
		goto f
	}
	bu = *I(p.Add(a, u(l3)))
	if bu != 0 {
		goto f
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	if bA <= q {
		goto f
	}
	*J(p.Add(a, u(a1))) = q
f:
	bB = Fn52374(m, q, l2, 0)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		m.G0 = c + 96
		return bB
	}
b:
	return 0
q:
	e = 0 - l
	goto h
d:
	aH = W
	goto w
r:
	if 4294967296 <= v(z) {
		goto y
	}
	Q = h
	w = f
	R = 0
z:
	if 32 <= u(w) {
		goto A
	}
	U = w
	V = R
	aF = Q
B:
	if U == 0 {
		W = V
		goto d
	}
	aG = -1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	W = base.I32_popcnt(i(u(aG)>>(uint(32-U)%32))&(bh^aG)) + V
	goto d
s:
	C = 32 - r
	if u(f) < u(C) {
		goto C
	}
	D = C
D:
	av = -1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = h + 4
	t = f - D
	F = base.I32_popcnt(i(u(av)>>(uint(C-D)%32)) & (av << (uint(r) % 32)) & bc)
	goto t
C:
	D = f
	goto D
u:
	G = E
	aw = t
	ax = F
E:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ay = base.I32_popcnt(bd) + ax
	az = G + 4
	H = aw + -32
	if 31 < u(H) {
		G = az
		aw = H
		ax = ay
		goto E
	}
	K = H
	L = ay
	aA = az
	goto v
y:
	N = 32 - r
	if u(f) < u(N) {
		goto F
	}
	O = N
G:
	P = -1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = h + 4
	w = f - O
	R = base.I32_popcnt(i(u(P)>>(uint(N-O)%32)) & (P << (uint(r) % 32)) & (bf ^ P))
	goto z
F:
	O = f
	goto G
A:
	S = Q
	aB = w
	aC = R
H:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aD = base.I32_popcnt(bg^-1) + aC
	aE = S + 4
	T = aB + -32
	if 31 < u(T) {
		S = aE
		aB = T
		aC = aD
		goto H
	}
	U = T
	V = aD
	aF = aE
	goto B
a:
	*J(p.Add(a, v(u(c))+64)) = d
	aI = 1
	*B(p.Add(a, v(u(c))+79)) = b(aI)
	aJ = 0
	*I(p.Add(a, v(u(c))+92)) = aJ
	*I(p.Add(a, v(u(c))+84)) = aJ
	*I(p.Add(a, v(u(c))+80)) = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 64
	by = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+24)) = by
	bz = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+16)) = bz
	aK = c + 16
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	k = base.I32_wrap_i64(A)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	s = base.I32_wrap_i64(j(v(A) >> 32))
	g = (bj-k)<<3 + (bk - s)
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+79)), 0, 1))))
	if bl != aI {
		goto I
	}
	if 4294967296 <= v(A) {
		goto J
	}
	aa = k
	x = g
	ab = 0
K:
	if 32 <= u(x) {
		goto L
	}
	ae = x
	af = ab
	aQ = aa
M:
	if ae == 0 {
		ap = af
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aX = base.I32_popcnt(bo&i(base.Ui32(i(-1))>>(uint(32-ae)%32))) + af
N:
	if -1 < l {
		goto O
	}
	if v(d) < 9223372036854775809 {
		aq = X
		goto o
	}
P:
	aY = 68
	*I(p.Add(a, u(n))) = aY
	aq = aY
o:
	if aH == aX {
		a0 = aq
		goto Q
	}
	aZ = 68
	*I(p.Add(a, u(n))) = aZ
	a0 = aZ
Q:
	if a0 != 68 {
		goto R
	}
	*I(p.Add(a, u(c))) = l0
	bs = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	m.T0[bs].(func(*base.Module, i, i, i))(m, 1, 78, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*I(p.Add(a, u(l3))) = 1
	q = 0
	goto c
n:
	d = e << 40
	goto a
k:
	d = e << 10
	goto a
i:
	d = e << 60
	goto a
m:
	d = e << 50
	goto a
S:
	if o != 116 {
		goto e
	}
	goto n
j:
	d = e << 30
	goto a
l:
	d = e << 20
	goto a
x:
	switch o + -101 {
	case 0:
		goto i
	case 1, 3, 4, 5, 7, 9, 10:
		goto e
	case 2:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 11:
		goto m
	default:
		goto S
	}
g:
	aX = ap
	goto N
I:
	if 4294967296 <= v(A) {
		goto T
	}
	aj = k
	y = g
	ak = 0
U:
	if 32 <= u(y) {
		goto V
	}
	an = y
	ao = ak
	aV = aj
W:
	if an == 0 {
		ap = ao
		goto g
	}
	aW = -1
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	ap = base.I32_popcnt(i(u(aW)>>(uint(32-an)%32))&(br^aW)) + ao
	goto g
J:
	Y = 32 - s
	if u(g) < u(Y) {
		goto X
	}
	Z = Y
Y:
	aL = -1
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = k + 4
	x = g - Z
	ab = base.I32_popcnt(i(u(aL)>>(uint(Y-Z)%32)) & (aL << (uint(s) % 32)) & bm)
	goto K
X:
	Z = g
	goto Y
L:
	ac = aa
	aM = x
	aN = ab
Z:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aO = base.I32_popcnt(bn) + aN
	aP = ac + 4
	ad = aM + -32
	if 31 < u(ad) {
		ac = aP
		aM = ad
		aN = aO
		goto Z
	}
	ae = ad
	af = aO
	aQ = aP
	goto M
T:
	ag = 32 - s
	if u(g) < u(ag) {
		goto aa
	}
	ah = ag
ab:
	ai = -1
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aj = k + 4
	y = g - ah
	ak = base.I32_popcnt(i(u(ai)>>(uint(ag-ah)%32)) & (ai << (uint(s) % 32)) & (bp ^ ai))
	goto U
aa:
	ah = g
	goto ab
V:
	al = aj
	aR = y
	aS = ak
ac:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aT = base.I32_popcnt(bq^-1) + aS
	aU = al + 4
	am = aR + -32
	if 31 < u(am) {
		al = aU
		aR = am
		aS = aT
		goto ac
	}
	an = am
	ao = aT
	aV = aU
	goto W
O:
	if -1 < d {
		aq = X
		goto o
	}
	goto P
R:
	a2 = 0
	if l < a2 {
		goto ad
	}
	a3 = d
ae:
	q = a3
	goto c
ad:
	a3 = a2 - d
	goto ae
}
func Fn52969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var aa, ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, x i
	var ao, y, ap, aq, ar, as, at, z, A, au, C, av, l, aw, D, ax i
	var f, ay, az, aA, aB, aC, E, aD, aE, F, g, aF, aG, G, H, h i
	var aH, aI, K, aJ, aK, n, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var o, aV, aW, aX, aY, aZ, a0, L, N, q, a1, a2, a3, a4, O, a5 i
	var d i
	var a6, r, t, P, e, Q, R, s, S, T, V, W, X, w, a7, Y j
	var Z j
	_, _ = aP, a1
	aa = l5
	ab = l7
	ac = m.G0
	c = ac - 1344
	m.G0 = c
	base.MemoryFill(m, c+800, i(0), i(512))
	base.MemoryFill(m, c+288, i(0), i(512))
	base.MemoryFill(m, c+96, i(0), i(192))
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if ad != 1 {
		goto e
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 1))))
	if ae&8 == 0 {
		d = 187
		goto b
	}
e:
	af = Fn52812(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 1))))
	if ah&1 != 0 {
		goto f
	}
	Fn58918(m, af, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l0
	aj = Fn52798(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 93, 1))) = b(al)
	*B(p.Add(a, v(u(c))+92)) = b(ab)
	*I(p.Add(a, v(u(c))+88)) = l9
	*I(p.Add(a, v(u(c))+84)) = l8
	*B(p.Add(a, v(u(c))+76)) = b(aa)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = l2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = an
	*I(p.Add(a, v(u(c))+68)) = c + 96
	*I(p.Add(a, v(u(c))+64)) = c + 288
	*I(p.Add(a, v(u(c))+60)) = c + 800
	x = Fn52953(m, c+44)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	y = Fn52956(m, c+44, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto b
	}
	if l4 != 0 {
		goto g
	}
	z = 0
h:
	A = Fn52957(m, c+44, z, l10)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if A != 0 {
		f = A
		goto d
	}
	C = Fn52966(m, c+44, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto d
	}
	l = Fn52964(m, c+44)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l6 == 0 {
		d = l
		goto b
	}
	D = *I(p.Add(a, v(u(c))+88))
	if D&129 == 1 {
		d = l
		goto b
	}
	if D&128 != 0 {
		d = l
		goto b
	}
	Fn52949(m, c+44)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = l
b:
	m.G0 = c + 1344
	return d
a:
	return 0
g:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = as
	goto h
d:
	ay = *I(p.Add(a, v(u(c))+88))
	if ay&129 != 1 {
		goto i
	}
	*I(p.Add(a, v(u(c))+40)) = 14434
	*I(p.Add(a, v(u(c))+36)) = 518332
	a6 = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+24)) = a6
	az = *I(p.Add(a, k[8]))
	Fn52839(m, az, c+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = Fn52870(m, c+800)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, k[8]))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 4)))
	Fn52871(m, c+1320, E+16, c+1343)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1328, 8)))
	P = 0
	e = 32
	Q = j(v(r) >> (uint(e) % 64))
	R = j(v(t) >> (uint(e) % 64))
	s = 4294967295
	S = r & s
	T = t & s
	V = S * T
	W = j(v(V)>>(uint(e)%64)) + S*R
	X = W&s + Q*T
	*J(p.Add(a, v(u(c))+8)) = P*t + P*r + Q*R + j(v(W)>>(uint(e)%64)) + j(v(X)>>(uint(e)%64))
	*J(p.Add(a, u(c))) = X<<(uint(e)%64) | V&s
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	w = *J(p.Add(a, v(u(c))+1320))
	a7 = *J(p.Add(a, v(u(c))+8))
	Y = r - w*a7
	if v(Y) < v(w) {
		goto j
	}
	Z = w
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aE+base.I32_wrap_i64(Y-Z)<<2)), 0, 4)))
	if F == 0 {
		goto c
	}
	g = F
l:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	aG = Fn9471(m, aF, c+800)
	a = m.M
	if aG == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	if G != 0 {
		g = G
		goto l
	}
c:
	aK = 0
	n = *I(p.Add(a, k[8]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(aK))
	aL = base.AtomicLoad32_8u(m, n, i(28))
	if aL != 1 {
		d = f
		goto b
	}
	aM = 0
	base.AtomicStore32_8(m, n, i(28), aM)
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aQ + 1
	d = f
	goto b
i:
	aR = Fn52798(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aU = *I(p.Add(a, v(u(c))+60))
	o = Fn52869(m, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if o == 0 {
		d = f
		goto b
	}
	aW = Fn52798(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aZ = *I(p.Add(a, v(u(c))+60))
	Fn52962(m, aY, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	if L == 0 {
		goto n
	}
	N = o + 100
	q = L
o:
	a1 = Fn58607(m, q+472)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn52968(m, N, q)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn54284(m, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O != 0 {
		q = O
		goto o
	}
n:
	Fn59042(m, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = f
	goto b
j:
	Z = 0
	goto k
m:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if H == 0 {
		goto p
	}
	h = H
q:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	*I(p.Add(a, v(u(h))+28)) = -1
	Fn54084(m, h, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 348, 4)))
	if K != 0 {
		h = K
		goto q
	}
p:
	Fn53918(m, g, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn52997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, T, c, w, x, V, W, y, X, z, A, C, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, D, ai, aj, ak, al, am, an, k, ao, E i
	var F, ap, l, aq, ar, G, as, H, e, at, au, n, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, o, aI, q, aJ, r, d, aK i
	var K, aL, L, aM, aN, aO, N, aP, aQ, O, aR, aS, aT, aU, P, Q i
	var aV, f, R, aW, aX, s, S i
	var h, aY, aZ, g j
	_ = aB
	t = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == t {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	if x != 0 {
		y = x
		goto j
	}
i:
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+384)), 0, 4)))
	y = W
j:
	Fn52817(m, l0, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	if C&8192 == 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 204, 4)))
	*I(p.Add(a, v(u(c))+32)) = ab
	Fn52877(m, Y, 2, 1814, c+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 155
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = -1
	S = s
l:
	m.G0 = c + 48
	return S
a:
	return 0
k:
	if C&1048576 == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	ae = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 204, 4)))
	*I(p.Add(a, v(u(c))+16)) = ag
	Fn52877(m, ad, 2, 1812, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = 197
	goto d
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 4)))
	if D == 0 {
		goto e
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 33, 1))))
	if ai&4 == 0 {
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	ak = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 204, 4)))
	*I(p.Add(a, u(c))) = am
	Fn52998(m, aj, 1, 1817, 1119445, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 180
	goto d
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn52818(m, k, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+504))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 216, 4))) = 163302
	ap = *I(p.Add(a, v(u(E))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 100, 4)))
	aq = Fn54278(m, l, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+504))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	if aq != 0 {
		goto n
	}
	H = 0
o:
	*I(p.Add(a, v(u(G))+16)) = as&-5 | H
	h = -1
	e = *I(p.Add(a, v(u(l0))+504))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if at&4 == 0 {
		f = 159
		g = h
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 2, 4))) = n
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 2, 4))) = n
	*I(p.Add(a, v(u(e))+8)) = l
	aw = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(e))+16)) = aw | 8
	Fn52891(m, l0, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+504))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 264, 4)))
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18403132, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18403152, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, aA, aC)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+504))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	o = Fn58127(m, aG, l, aH, 0, c+44)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+504))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = aJ & -9
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 196, 1))) = b(r)
	d = *I(p.Add(a, v(u(l0))+504))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 1))) = b(r)
	*B(p.Add(a, v(u(d))+197)) = b(r)
	aK = i(*B(p.Add(a, v(u(d))+228)))
	if aK != 1 {
		goto p
	}
	K = 0
	*I(p.Add(a, v(u(d))+232)) = K
	*B(p.Add(a, v(u(d))+228)) = b(K)
	aL = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+16)) = aL&-97 | 64
p:
	L = o + -17
	if 28 < u(L) {
		goto f
	}
	if i(1)<<(uint(L)%32)&268697601 == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = -1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	aN = Fn52799(m, o, 0, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	R = aN
q:
	Fn52819(m, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto r
	}
	S = R
	goto l
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
	R = f
	goto q
g:
	aZ = j(*U(p.Add(a, v(u(c))+44)))
	f = 0
	g = aZ
	goto c
h:
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(6288), 4)))))
	if aV != 0 {
		f = N
		g = h
		goto c
	}
	goto g
s:
	aU = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aU+384)), 0, 4)))
	if P == 0 {
		goto g
	}
	Q = P
	goto h
b:
	aR = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto t
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
n:
	H = 4
	goto o
f:
	N = 196
	switch o + -10 {
	case 0:
		goto u
	default:
	case 2:
		f = N
		g = h
		goto c
	}
	f = -1
	g = h
	goto c
u:
	aP = *I(p.Add(a, v(u(l0))+504))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 216, 4))) = 9359917
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	if O != 0 {
		Q = O
		goto h
	}
	goto s
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, o, ae, H, g, e, h, K, af, q, ag, L, N, l, n, ah i
	var z, ai, O, f, aj, d, P, ak, r, al, Q, am, A, s, an, ao i
	var R, C, S, c, ap, aq, ar, as, at, T, au, av, D, E, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, W, aI, aJ, F, G, t i
	var w, aK, X, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, Y, Z, x, aa, a1, a2, a3, a4, a5, ab, a6, ac i
	var y, a7, a8, a9, ba, bb, bc, bd, be j
	_, _, _, _, _ = aD, aQ, aT, a8, be
	ad = m.G0
	o = ad - 16
	m.G0 = o
	if l1 != 0 {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	d = ae
g:
	if d == 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 73, 1))))
	if P == 1 {
		goto b
	}
	ak = i(*B(p.Add(a, v(u(d))+72)))
	if ak != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	Q = base.B2i32(P == 4) & base.B2i32(al == 5)
	if Q != 0 {
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	C = am
n:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	*I(p.Add(a, v(u(d))+120)) = S + 1
	if r == C {
		ac = S
		goto o
	}
	c = r
p:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if ap != 1 {
		goto d
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if Q == 0 {
		goto q
	}
	aq = *I(p.Add(a, v(u(c))+28))
	ar = *I(p.Add(a, v(u(c))+24))
	if aq != ar {
		goto h
	}
d:
	ab = c + 96
	if ab != C {
		c = ab
		goto p
	}
	a6 = *I(p.Add(a, v(u(d))+120))
	ac = a6 + -1
o:
	*I(p.Add(a, v(u(d))+120)) = ac
b:
	m.G0 = o + 16
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = l1
	H = l0 + 4
	g = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if e == g {
		f = g
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	K = base.I32_popcnt(e)
	if 1 < u(K) {
		goto r
	}
	q = (e + -1) & h
i:
	ag = *I(p.Add(a, u(H)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ag+q<<2)), 0, 4)))
	if L == 0 {
		f = g
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		f = g
		goto c
	}
	l = N
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if h == n {
		goto t
	}
	if 1 < u(K) {
		goto u
	}
	z = n & (e + -1)
j:
	if z != q {
		f = g
		goto c
	}
v:
	O = *I(p.Add(a, u(l)))
	if O != 0 {
		l = O
		goto s
	}
	f = g
c:
	if f == 0 {
		d = 0
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	d = aj
	goto g
r:
	if u(h) < u(e) {
		q = h
		goto i
	}
	af = base.I32_rem_u_s(h, e)
	q = af
	goto i
t:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ai != h {
		goto v
	}
	f = l
	goto c
u:
	if u(n) < u(e) {
		z = n
		goto j
	}
	ah = base.I32_rem_u_s(n, e)
	z = ah
	goto j
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	if r == A {
		goto b
	}
	s = r
w:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 4)))
	if an != ao {
		C = A
		goto n
	}
	R = s + 96
	if R == A {
		goto b
	}
	s = R
	goto w
h:
	as = i(*B(p.Add(a, v(u(d))+73)))
	switch as + -1 {
	case 0:
		goto x
	case 1, 3:
		goto y
	default:
	}
z:
	T = 0
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(18515076), 4)))))
	av = *I(p.Add(a, k[10]))
	D = base.B2i32(7 < au) & base.B2i32(1 < u(av))
	E = *I(p.Add(a, v(u(c))+44))
	if E == T {
		t = D
		w = E
		goto f
	}
	if D != 0 {
		t = D
		w = E
		goto f
	}
A:
	aw = *I(p.Add(a, v(u(c))+16))
	a9 = Fn57690(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(ay))
	az = base.AtomicLoad32_8u(m, l0, i(116))
	if az != 1 {
		goto B
	}
	aA = 0
	base.AtomicStore32_8(m, l0, i(116), aA)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aE + 1
B:
	aF = *I(p.Add(a, v(u(c))+16))
	Fn57679(m, aF, a9)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn53366(m, l0, 8114)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	W = 0
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(18515076), 4)))))
	aJ = *I(p.Add(a, k[10]))
	F = base.B2i32(y <= ba) | base.B2i32(7 < aI)&base.B2i32(1 < u(aJ))
	G = *I(p.Add(a, v(u(c))+44))
	if G == W {
		t = F
		w = G
		goto f
	}
	if F == 0 {
		goto A
	}
	t = F
	w = G
f:
	if t != 0 {
		goto C
	}
	aK = i(*B(p.Add(a, v(u(c))+8)))
	if aK == 0 {
		goto D
	}
	X = 1
	*I(p.Add(a, v(u(c))+44)) = w + X
	aL = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(aL))
	aM = base.AtomicLoad32_8u(m, l0, i(116))
	if aM != X {
		goto E
	}
	aN = 0
	base.AtomicStore32_8(m, l0, i(116), aN)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aR + 1
E:
	aS = *I(p.Add(a, v(u(c))+12))
	aT = Fn57595(m, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+28)) = aV
	Fn53366(m, l0, 8132)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+16))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+44)) = aZ + -1
C:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	if y <= bb {
		goto e
	}
	*J(p.Add(a, v(u(c))+64)) = y
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 1))))
	if a0 != 1 {
		goto e
	}
	Y = *I(p.Add(a, v(u(d))+76))
	Z = *I(p.Add(a, v(u(d))+80))
	if Y == Z {
		goto k
	}
	x = Y
F:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(x+56)), 0, 8)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(x+64)), 0, 8)))
	if bc != bd {
		goto e
	}
	aa = x + 96
	if aa == Z {
		goto k
	}
	x = aa
	goto F
q:
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	if y <= a7 {
		goto d
	}
	goto h
y:
	a8 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(18405936), 8))), base.Ui64(j(1))))
	goto z
x:
	Fn58989(m, 0, 512239, 8087)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	a4 = i(*B(p.Add(a, v(u(d))+73)))
	switch a4 + -1 {
	case 0:
		goto G
	case 1, 3:
		goto H
	default:
		goto d
	}
k:
	a2 = 0
	*B(p.Add(a, v(u(d))+208)) = b(a2)
	Fn53390(m, l0+68, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
D:
	Fn58989(m, 293618, 512239, 8123)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	be = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, i(0), i(18405936), 8))), base.Ui64(j(1))))
	goto d
G:
	Fn58989(m, 0, 512239, 8147)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, b, l, q, F, G, c, n, r, H, K, f, s, L, N i
	var O, t, d, P, e, Q, R, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, w, ak, al, x, am, y, an, ao i
	var ap, aq, ar, as, at, au, h, av, aw, ax, ay, z, az, aA, A, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, C, aM, aN, aO, D, g i
	var aP, aQ, aR, o i
	var aS, aT, aU, aV, aW j
	k = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l == k {
		c = k
		goto b
	}
	q = 0
	if u(l+51200015) < 399999 {
		c = q
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if l == F {
		c = q
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	c = base.B2i32(G&128 == 0)
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if n == 0 {
		f = k
		goto c
	}
	r = 0
	if u(n+51200015) < 399999 {
		f = r
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if n == H {
		f = r
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	f = base.B2i32(K&128 == 0)
c:
	if c|f != 1 {
		o = 10
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = 0
	s = Fn53508(m, b+48, l0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s != 10 {
		g = s
		goto d
	}
	if c == 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+48))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if O < 0 {
		goto i
	}
	t = b + 48
j:
	d = Fn9646(m, b+20, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = Fn9646(m, b+8, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	Fn53460(m, b+32, d, e, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ab {
		goto l
	}
	ac = *I(p.Add(a, u(e)))
	ad = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
l:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto m
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
m:
	ah = *I(p.Add(a, v(u(l0))+36))
	ai = *I(p.Add(a, v(u(b))+48))
	aj = i(*S(p.Add(a, v(u(b))+59)))
	if aj < 0 {
		goto n
	}
	w = b + 48
o:
	ak = *I(p.Add(a, v(u(b))+32))
	al = i(*S(p.Add(a, v(u(b))+43)))
	if al < 0 {
		goto p
	}
	x = b + 32
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	y = Fn53462(m, ah, w, x, i(u(am&8192)>>13))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto r
	}
	as = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < as {
		goto s
	}
	at = *I(p.Add(a, v(u(b))+32))
	au = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, at, au&2147483647)
	a = m.M
s:
	if f&base.B2i32(y == 10) == 0 {
		g = y
		goto d
	}
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	h = Fn53508(m, b+32, l1, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	if c|base.B2i32(h != 10) != 0 {
		C = h
		goto u
	}
	aw = *I(p.Add(a, v(u(l1))+36))
	ax = *I(p.Add(a, v(u(b))+32))
	ay = i(*S(p.Add(a, v(u(b))+43)))
	if ay < 0 {
		goto v
	}
	z = b + 32
w:
	az = *I(p.Add(a, v(u(b))+48))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if aA < 0 {
		goto x
	}
	A = b + 48
y:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aC = Fn53462(m, aw, z, A, i(u(aB&8192)>>13))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	C = aC
u:
	aM = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aM {
		goto z
	}
	aN = *I(p.Add(a, v(u(b))+32))
	aO = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
z:
	if h != 10 {
		goto A
	}
	D = C
B:
	g = D
d:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < aP {
		o = g
		goto e
	}
	aQ = *I(p.Add(a, v(u(b))+48))
	aR = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
	o = g
e:
	m.G0 = b + 64
	return o
a:
	aI = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < aJ {
		goto C
	}
	aK = *I(p.Add(a, v(u(b))+48))
	aL = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	return 0
h:
	if f == 0 {
		g = 10
		goto d
	}
	goto t
i:
	t = N
	goto j
f:
	X = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto D
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
k:
	T = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < U {
		goto E
	}
	V = *I(p.Add(a, u(e)))
	W = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto f
r:
	ao = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ap {
		goto F
	}
	aq = *I(p.Add(a, v(u(b))+32))
	ar = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
n:
	w = ai
	goto o
p:
	x = ak
	goto q
g:
	aE = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aF {
		goto G
	}
	aG = *I(p.Add(a, v(u(b))+32))
	aH = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
v:
	z = ax
	goto w
x:
	A = az
	goto y
A:
	D = h
	goto B
}
func Fn54748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, O, P, Q, t, w, x, o, R, d, S, T, W, X, Y i
	var Z, y, aa, f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, z i
	var q, A, g, h, am, an, ao, C, r, ap, s, aq, ar, e, as, at i
	var au, av, aw, ax, D, ay, l, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, E, F, aK, n, aL, aM, aN, aO, aP, aQ i
	var aR, aS, G, H, aT, aU, aV, aW, K, L, aX, aY j
	_, _, _, _, _, _, _ = aa, ag, ay, aE, aP, aU, aY
	N = m.G0
	c = N - 720
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2157
	*I(p.Add(a, v(u(c))+8)) = 505868
	aR = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aR
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, O, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 684, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = l0
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(c))+688)) = aS
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(c))+680)) = Q
	t = 0
	*I(p.Add(a, v(u(c))+704)) = t
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14854016, 4)))
	if w == t {
		goto g
	}
	x = w
	o = 14854020
h:
	*I(p.Add(a, v(u(c))+704)) = x
	Fn54699(m, c+680, c+16, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Fn54741(m, c+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if T&16 == 0 {
		goto j
	}
	Fn53909(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	Fn52872(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if Z&16 == Y {
		goto c
	}
	y = 0
	aa = 18427480
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(18427480), 8)))))
	H = G + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, y, i(18427480), 8))), v(H))
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if G < aT {
		goto c
	}
	*J(p.Add(a, k[11])) = H
c:
	aU = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8))), base.Ui64(j(1))))
	f = *I(p.Add(a, u(d)))
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, f, i(28))
	if ac != 1 {
		goto k
	}
	ad = 0
	base.AtomicStore32_8(m, f, i(28), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = ah + 1
k:
	ai = i(*B(p.Add(a, v(u(d))+62)))
	if ai&16 != 0 {
		goto l
	}
	Fn53923(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 413, 1))) = b(ak)
l:
	Fn53890(m, d, 1, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if z != 0 {
		x = z
		o = o + 4
		goto h
	}
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if q == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	if A == 0 {
		goto b
	}
	g = 0
	h = A
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if u(am) <= u(g) {
		goto b
	}
	*I(p.Add(a, v(u(c))+684)) = 0
	an = *I(p.Add(a, v(u(h))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao*g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	*I(p.Add(a, v(u(c))+708)) = r
	aV = *J(p.Add(a, u(C)))
	*J(p.Add(a, v(u(c))+696)) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, v(u(c))+688)) = aW
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	*I(p.Add(a, v(u(c))+680)) = ap
	s = 4
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[12]))), 0, 4)))
	*I(p.Add(a, v(u(c))+704)) = aq
	Fn54699(m, c+680, c+16, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = Fn54741(m, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 62, 1))))
	if at&16 == 0 {
		goto p
	}
	Fn53909(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
p:
	Fn52872(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if ax&16 == aw {
		goto d
	}
	D = 0
	ay = 18427480
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, D, i(18427480), 8)))))
	L = K + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, D, i(18427480), 8))), v(L))
	aX = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if K < aX {
		goto d
	}
	*J(p.Add(a, k[11])) = L
d:
	aY = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(336), 8))), base.Ui64(j(1))))
	l = *I(p.Add(a, u(e)))
	az = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(az))
	aA = base.AtomicLoad32_8u(m, l, i(28))
	if aA != 1 {
		goto q
	}
	aB = 0
	base.AtomicStore32_8(m, l, i(28), aB)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aF + 1
q:
	aG = i(*B(p.Add(a, v(u(e))+62)))
	if aG&16 != 0 {
		goto r
	}
	Fn53923(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 413, 1))) = b(aI)
r:
	Fn53890(m, e, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
o:
	E = s + 8
	if E != 52 {
		s = E
		goto n
	}
	F = *I(p.Add(a, v(u(q))+52))
	if F != 0 {
		g = g + 1
		h = F
		goto m
	}
b:
	if l1 != 0 {
		goto e
	}
	aK = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(aK))
	aL = base.AtomicLoad32_8u(m, n, i(28))
	if aL != 1 {
		goto e
	}
	aM = 0
	base.AtomicStore32_8(m, n, i(28), aM)
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aQ + 1
e:
	m.G0 = c + 720
	return
a:
	return
}
func Fn55010(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var X, d, Y, Z, g, w, aa, h, ab, x, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, c, ao, z, A, l, ap, e, n, o, aq i
	var C, ar, D, as, at, au, av, aw, ax, ay, az, aA, aB, E, aC, aD i
	var aE, F, q, aF, f, r, s, aG, G, aH, H, aI, aJ, aK, aL, aM i
	var aN, aO, aP, t, aQ, aR, aS, aT, aU, K, aV, aW, aX, aY, L, aZ i
	var a0, a1, N, O, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, y, P, be, Q, bf, R, bg, bh, S, bi, T, V, bj, W j
	var bk j
	_, _, _, _, _, _ = ac, ae, ah, ak, a3, ba
	X = m.G0
	d = X - 176
	m.G0 = d
	if v(l3) <= v(l2) {
		goto h
	}
	if l4 == 0 {
		goto d
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 1641
	*I(p.Add(a, v(u(d))+24)) = 339915
	bc = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, u(d))) = bc
	Fn52839(m, l0+88, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if Z != 1 {
		goto b
	}
	g = l0 + 160
	w = 0
i:
	if u(w) < 2 {
		goto j
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < aa {
		goto b
	}
	h = Fn52838(m, d+24, 2, 11848)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150336
	x = h + 4
	ac = Fn9639(m, x, 1255316, 30)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = Fn9639(m, x, 1548150, 11)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = Fn8119(m, x, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	a3 = Fn59015(m, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 5
b:
	a5 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(a5))
	a6 = base.AtomicLoad32_8u(m, l0, i(116))
	if a6 != 1 {
		goto d
	}
	a7 = 0
	base.AtomicStore32_8(m, l0, i(116), a7)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 0
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = bb + 1
d:
	m.G0 = d + 176
	return
a:
	return
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(am+(an+-1)&base.I32_wrap_i64(y)<<2)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	switch ao {
	case 0, 3:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	Fn58989(m, 889101, 515876, 1768)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ak = Fn59015(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
e:
	a2 = *I(p.Add(a, v(u(l0))+32))
	if a2 == 1 {
		w = O
		goto i
	}
	goto b
m:
	base.MemoryCopy(m, d+24, c, i(56))
	*I(p.Add(a, v(u(d))+20)) = 11157872
	*I(p.Add(a, v(u(d))+16)) = 23313
	t = Fn9012(m, 64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 0
	*I(p.Add(a, u(t))) = 23314
	base.MemoryCopy(m, t+8, d+24, i(56))
	*I(p.Add(a, v(u(d))+8)) = t
	aR = Fn55012(m, d+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto n
	}
	aY = *I(p.Add(a, v(u(d))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	if L == 0 {
		goto o
	}
	aZ = *I(p.Add(a, v(u(d))+8))
	m.T0[L].(func(*base.Module, i))(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto p
	}
o:
	if aR != 0 {
		goto q
	}
	N = 2
r:
	O = N
	goto e
k:
	E = 1
	*I(p.Add(a, v(u(c))+12)) = E
	*I(p.Add(a, v(u(c))+4)) = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if aC == E {
		goto s
	}
	S = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = S
	*J(p.Add(a, v(u(c))+40)) = S
	bi = base.I64_div_u_s(y, j(2043))
	*J(p.Add(a, v(u(c))+16)) = bi & 4294967295
t:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if 16384 < u(F+8) {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, u(c)))
	f = aF + F
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))) = b(r)
	s = 8
	aG = i(u(r) >> (uint(s) % 32))
	*B(p.Add(a, v(u(f))+6)) = b(aG)
	G = 16
	aH = i(u(r) >> (uint(G) % 32))
	*B(p.Add(a, v(u(f))+5)) = b(aH)
	H = 24
	aI = i(u(r) >> (uint(H) % 32))
	*B(p.Add(a, v(u(f))+4)) = b(aI)
	*B(p.Add(a, v(u(f))+3)) = b(q)
	aJ = i(u(q) >> (uint(s) % 32))
	*B(p.Add(a, v(u(f))+2)) = b(aJ)
	aK = i(u(q) >> (uint(G) % 32))
	*B(p.Add(a, v(u(f))+1)) = b(aK)
	aL = i(u(q) >> (uint(H) % 32))
	*B(p.Add(a, u(f))) = b(aL)
	aM = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(g))+8)) = aM + s
	aN = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = aN + s
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 72, 8)))
	W = *J(p.Add(a, v(u(c))+40))
	if v(W) < v(bj) {
		goto u
	}
	if v(W) <= v(V) {
		goto f
	}
u:
	*J(p.Add(a, v(u(c))+40)) = V
f:
	goto b
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	A = z + 8
	if 16384 < u(A) {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ap = *I(p.Add(a, u(c)))
	e = ap + z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(n)
	o = 8
	aq = i(u(n) >> (uint(o) % 32))
	*B(p.Add(a, v(u(e))+6)) = b(aq)
	C = 16
	ar = i(u(n) >> (uint(C) % 32))
	*B(p.Add(a, v(u(e))+5)) = b(ar)
	D = 24
	as = i(u(n) >> (uint(D) % 32))
	*B(p.Add(a, v(u(e))+4)) = b(as)
	*B(p.Add(a, v(u(e))+3)) = b(l)
	at = i(u(l) >> (uint(o) % 32))
	*B(p.Add(a, v(u(e))+2)) = b(at)
	au = i(u(l) >> (uint(C) % 32))
	*B(p.Add(a, v(u(e))+1)) = b(au)
	av = i(u(l) >> (uint(D) % 32))
	*B(p.Add(a, u(e))) = b(av)
	aw = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(g))+8)) = aw + o
	ax = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = ax + o
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 72, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if v(Q) < v(be) {
		goto v
	}
	if v(Q) <= v(P) {
		goto g
	}
v:
	*J(p.Add(a, v(u(c))+40)) = P
g:
	if u(A) < 16385 {
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = 32
	bf = *J(p.Add(a, v(u(l0))+160))
	R = bf + 1
	*J(p.Add(a, v(u(l0))+160)) = R
	bg = base.I64_rem_u_s(R, j(2043))
	if bg != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = 32
	az = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4))) = 2
	bh = *J(p.Add(a, v(u(l0))+176))
	*J(p.Add(a, v(u(l0))+176)) = bh + 1
w:
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18408952, 4)))
	Fn57688(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = w + 1
	goto e
s:
	T = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = T
	*J(p.Add(a, v(u(c))+40)) = T
	*J(p.Add(a, v(u(c))+16)) = y
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	Fn55006(m, aD, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto t
n:
	aT = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	if K == 0 {
		goto x
	}
	aV = *I(p.Add(a, v(u(d))+8))
	m.T0[K].(func(*base.Module, i))(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto y
	}
x:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
y:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = 0
	goto r
}
func Fn55816(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var aj, c, ak, L, al, am, an, ao, ap, f, aq, ar, as, at, au, av i
	var N, O, q, P, r, Q, R, aw, ax, ay, s, t, w, x, az, S i
	var aA, aB, aC, aD, e, g, T, aE, h, k, aF, y, V, W, X, l i
	var Y, aG, z, n, aH, aI, Z, aa, A, C, D, E, ab, aJ, d, ac i
	var F, ad, ae, G, aK, aL, H, K, o, af, aM, ag, aN, aO, aP, ah i
	var aQ, aR, ai, aS, aT i
	var aU, aV, aW, aX j
	_ = aC
	aj = m.G0
	c = aj - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if ak == 64 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+124))
	if L == 0 {
		goto e
	}
	al = Fn59005(m, L, c+8, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto f
	}
e:
	an = *I(p.Add(a, v(u(l0))+120))
	ao = Fn59005(m, an, c+8, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto b
	}
f:
	f = *I(p.Add(a, v(u(c))+8))
	aq = *I(p.Add(a, v(u(l0))+112))
	ar = Fn59005(m, aq, c+40, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 24, 4)))
	D = au
h:
	E = i(u(D) >> 3)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if u(E) < u(ab) {
		goto i
	}
	aJ = *I(p.Add(a, v(u(f))+28))
	d = ab
j:
	if u(d) <= u(E) {
		d = d << 1
		goto j
	}
	ac = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	ae = (d + 7) & -8
	aX = j(*U(p.Add(a, v(u(F))+28)))
	if v(base.I64_extend_i32_u(ad)+base.I64_extend_i32_u(ae)) <= v(aX) {
		H = ad
		K = F
		goto c
	}
	G = Fn59052(m, ac, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	o = 0
l:
	if d == 0 {
		goto m
	}
	base.MemoryFill(m, o, i(0), d)
m:
	*I(p.Add(a, v(u(f))+28)) = o
	af = *I(p.Add(a, v(u(f))+32))
	if af == 0 {
		goto n
	}
	base.MemoryCopy(m, o, aJ, af)
n:
	*I(p.Add(a, v(u(f))+32)) = d
i:
	aM = *I(p.Add(a, v(u(f))+28))
	ag = aM + E
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	aO = i(j(aN) | j(i(1)<<(uint(D&7)%32)))
	*B(p.Add(a, u(ag))) = b(aO)
b:
	m.G0 = c + 48
	return
o:
	ai = Fn9036(m, 4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = 9706628
	Fn9040(m, ai, 9706744, 3542)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = Fn9036(m, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 9706648
	Fn9040(m, ah, 9706704, 3542)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn55829(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	av = *I(p.Add(a, v(u(l0))+112))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	O = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = r&-8 + 8
	aU = j(*U(p.Add(a, v(u(q))+28)))
	if v(base.I64_extend_i32_u(P)+base.I64_extend_i32_u(Q)) <= v(aU) {
		s = q
		t = P
		w = r
		goto r
	}
	R = Fn59052(m, O, r+1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	ay = *I(p.Add(a, v(u(l2))+4))
	s = R
	t = ax
	w = ay
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + Q
	x = s + t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	if w == 0 {
		goto s
	}
	az = *I(p.Add(a, u(l2)))
	base.MemoryCopy(m, x, az, w)
s:
	S = *I(p.Add(a, v(u(l2))+4))
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+S)), 0, 1))) = b(aA)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = N
	*I(p.Add(a, v(u(c))+32)) = S
	aB = *I(p.Add(a, v(u(l0))+112))
	aC = Fn59001(m, aB, c+40, c+28)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if u(T) <= u(g) {
		goto t
	}
	aV = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aV
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = aE
	C = g + 12
d:
	*I(p.Add(a, v(u(e))+4)) = C
	D = N
	goto h
t:
	h = *I(p.Add(a, u(e)))
	k = g - h
	aF = base.I32_div_s(k, i(12))
	y = aF + 1
	if 357913942 <= u(y) {
		goto q
	}
	V = base.I32_div_s(T-h, i(12))
	W = V << 1
	if u(y) < u(W) {
		goto u
	}
	X = y
v:
	if u(V) < 178956970 {
		goto w
	}
	l = 357913941
x:
	if l != 0 {
		goto y
	}
	z = 0
z:
	n = z + k
	aW = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aW
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = aH
	aI = base.I32_div_s(k, i(-12))
	Z = n + aI*12
	if k == 0 {
		goto A
	}
	base.MemoryCopy(m, Z, h, k)
A:
	aa = 12
	*I(p.Add(a, v(u(e))+8)) = z + l*aa
	A = n + aa
	*I(p.Add(a, v(u(e))+4)) = A
	*I(p.Add(a, u(e))) = Z
	if h == 0 {
		C = A
		goto d
	}
	Fn9058(m, h)
	a = m.M
	C = A
	goto d
y:
	if 357913942 <= u(l) {
		goto p
	}
	Y = Fn9055(m, l*12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if Y == 0 {
		goto o
	}
	z = Y
	goto z
u:
	X = W
	goto v
w:
	l = X
	goto x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4))) = H + ae
	o = K + H
	goto l
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	H = aL
	K = G
	goto c
}
func Fn56242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, A, av, C, D, bT, bU i
	var bV, f, bW, aw, bX, g, ax, ay, bY, bZ, n, b0, o, b1, b2, b3 i
	var az, b4, b5, b6, b7, E, aA, b8, q, aB, F, aC, G, K, aD, L i
	var N, aE, O, aF, P, aG, aH, aI, aJ, aK, b9, ca, aL, Q, R, aM i
	var S, aN, T, aO, aP, r, cb, U, s, cc, cd, aQ, ce, aR, aS, cf i
	var cg, aT, ch, ci, cj, ck, cl, cm, cn, aU, co, aV, aW, cp, t, aX i
	var cq, cr, cs, aY, aZ, a0, w, a1, a2, a3, V, a4, a5, a6, W, X i
	var Y, a7, a8, a9, ba, bb, ct, bc, bd, be, bf, cu, bg, Z, bh, cv i
	var bi, cw, cx, cy, bj, cz, cA, cB, cC, bk, cD, cE, cF, cG, cH, bl i
	var bm, cI, cJ, bn, cK, cL, cM, k, cN, d, l, cO, aa, cP, ab, ac i
	var cQ, bo, x, bp, cR, cS, ad, cT, bq, ae, af, br, ag, bs, ah, bt i
	var bu, bv, y, ai, bw, aj, ak, bx, al, by, am, bz, bA, cU, cV, an i
	var ao, bB, ap, bC, aq, bD, bE, ar, as, bF, at, bG, au, bH, bI, e i
	var cW, cX, cY, z, cZ i
	var bJ, c0 j
	_, _, _ = bK, b5, cq
	bK = 0
	bL = m.G0
	c = bL - 64
	m.G0 = c
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 264, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 18403132, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 18403152, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i) i)(m, bO, bP)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if u(l4) < u(A) {
		goto k
	}
	av = A
l:
	if l4 != 0 {
		goto m
	}
	C = A
n:
	if 257 <= u(C) {
		goto o
	}
	D = Fn58187(m, C, l3)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = D
	if D != 0 {
		goto p
	}
	z = 168
d:
	m.G0 = c + 64
	return z
o:
	Fn58989(m, 808871, 508076, 10131)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	av = l4
	goto l
m:
	C = av
	goto n
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	bU = *I(p.Add(a, v(u(l0))+504))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 132, 4)))
	*I(p.Add(a, v(u(c))+56)) = bV
	f = Fn56193(m, c+60, c+56)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+32))
	bX = *I(p.Add(a, v(u(l0))+504))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 12, 4)))
	ax = *I(p.Add(a, v(u(l0))+8))
	if ax == 0 {
		goto q
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 44, 4)))
	if ay != 0 {
		n = ay
		goto r
	}
q:
	bY = m.G1
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+384)), 0, 4)))
	n = bZ
r:
	b0 = m.G0
	o = b0 - 16
	m.G0 = o
	Fn14679(m, n, 0, aw, o+8)
	a = m.M
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 225, 1))))
	if b1 != 0 {
		goto e
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1442, 1))))
	if b2&24 == 0 {
		goto e
	}
	Fn14679(m, n, 1, aw, o+8)
	a = m.M
e:
	b3 = 1
	*B(p.Add(a, v(u(g))+225)) = b(b3)
	m.G0 = o + 16
	az = 0
	Fn58913(m, g, az)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn58901(m, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	E = b7 + 132
	aA = 0
	b8 = m.G0
	q = b8 - 16
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	if u(F) <= u(aB) {
		aK = aA
		goto f
	}
	aC = 0
	G = aB
	K = -1
s:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aD == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = aD
	L = 0
	N = q + 8
u:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if aE == 0 {
		goto v
	}
	O = 0
	aF = K - L
w:
	P = 1
	aG = aF + P
	if i(u(aE)>>(uint(O)%32))&P == 0 {
		O = O + P
		aF = aG
		goto w
	}
	r = aG
g:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(cb) <= u(r) {
		goto h
	}
	U = c + 40
	s = r
x:
	Fn56006(m, l0, s)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, v(u(l0))+504))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 49, 1))))
	if ce&32 == 0 {
		goto y
	}
	aR = *I(p.Add(a, v(u(l0))+8))
	if aR == 0 {
		goto z
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 44, 4)))
	if aS != 0 {
		aT = aS
		goto A
	}
z:
	cf = m.G1
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf+384)), 0, 4)))
	aT = cg
A:
	ch = *I(p.Add(a, v(u(aQ))+20))
	*I(p.Add(a, u(c))) = ch
	Fn52877(m, aT, 2, 1814, c)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn56195(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn9058(m, cj)
	a = m.M
	z = 155
	goto d
h:
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	cX = *I(p.Add(a, v(u(l0))+504))
	Fn58268(m, f, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	z = az
	goto d
i:
	r = -1
	goto g
f:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ca = *I(p.Add(a, v(u(E))+8))
	aL = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b9 & (ca ^ aL)
	Q = aA
	R = aK + aL
B:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+12+Q)), 0, 1))))
	if aM == 0 {
		goto C
	}
	S = 0
	aN = R
D:
	T = 1
	aO = aN + T
	if i(u(aM)>>(uint(S)%32))&T == 0 {
		S = S + T
		aN = aO
		goto D
	}
	r = aO
	goto g
E:
	aK = aI << 5
	goto f
t:
	aI = aC + 1
	aJ = G + 4
	if u(aJ) < u(F) {
		aC = aI
		G = aJ
		K = K + 32
		goto s
	}
	goto E
v:
	aH = L + -8
	if aH != -32 {
		L = aH
		N = N + 1
		goto u
	}
	goto i
C:
	aP = Q + 1
	if aP != 4 {
		Q = aP
		R = R + 8
		goto B
	}
	goto i
y:
	Fn52891(m, l0, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, v(u(l0))+504))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 4, 4)))
	*J(p.Add(a, v(u(c))+24)) = 0
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 100, 4)))
	*I(p.Add(a, v(u(c))+32)) = aU
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 48, 4)))
	aW = 1
	cp = aV & aW
	*B(p.Add(a, v(u(c))+36)) = b(cp)
	t = aV & 255
	aX = i(u(t)>>(uint(aW)%32)) & 15
	if aX != 0 {
		goto F
	}
	bJ = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	a0 = base.I32_wrap_i64(bJ) & 131071
	w = base.I32_wrap_i64(j(v(bJ) >> 32))
G:
	a1 = t & 32
	if t&128 != 0 {
		goto H
	}
	a2 = i(u(a1) >> 5)
I:
	a3 = w & 131071
	if a3 == 16384 {
		W = 0
		goto J
	}
	V = 10
	a4 = 0
K:
	a5 = a4 + 64
	a6 = 1
	if u(a6<<(uint(V)%32)) < u(a3) {
		V = V + a6
		a4 = a5
		goto K
	}
	W = a5
J:
	if a2 != 0 {
		goto L
	}
	X = W
M:
	if w&131072 == 0 {
		ba = X
		goto N
	}
	Y = 10
	a7 = 0
O:
	a8 = a7 + 2
	a9 = 1
	if u(a9<<(uint(Y)%32)) < u(a0) {
		Y = Y + a9
		a7 = a8
		goto O
	}
	ba = a8 | X
N:
	bb = ba | t<<4&3072
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 1))))
	bc = i(u(bb)>>6) & 15
	if bc != 0 {
		goto P
	}
	bd = 16384
Q:
	be = bd & 130560
	bf = ct<<16&-131072 | be
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bg = i(u(bb)>>1) & 15
	if bg != 0 {
		goto R
	}
	Z = bf & 16645632
	bh = be
S:
	*H(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 2))) = h(Z)
	cv = i(u(Z) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 1))) = b(cv)
	*I(p.Add(a, u(U))) = bh | cu&-131072
	*I(p.Add(a, v(u(c))+52)) = s
	*I(p.Add(a, v(u(c))+48)) = 0
	*I(p.Add(a, v(u(c))+20)) = 11171884
	*I(p.Add(a, v(u(c))+16)) = 23707
	*I(p.Add(a, v(u(c))+8)) = f
	bi = Fn58223(m, f+112, g, c+24, c+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto T
	}
	cC = *I(p.Add(a, v(u(c))+20))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 4, 4)))
	if bk == 0 {
		goto U
	}
	cD = *I(p.Add(a, v(u(c))+8))
	m.T0[bk].(func(*base.Module, i))(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto V
	}
U:
	if bi == 10 {
		goto W
	}
	cG = Fn56195(m, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn9058(m, cG)
	a = m.M
	bl = *I(p.Add(a, v(u(l0))+8))
	if bl == 0 {
		goto X
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 44, 4)))
	if bm != 0 {
		bn = bm
		goto Y
	}
X:
	cI = m.G1
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+384)), 0, 4)))
	bn = cJ
Y:
	cK = Fn52799(m, bi, 0, bn)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	z = cK
	goto d
F:
	cq = 0
	cr = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aY = (cr | cs<<16) & 131071
	if aY != 0 {
		goto Z
	}
	aZ = 147456
aa:
	a0 = i(512) << (uint(aX) % 32) & 130048
	w = aZ
	goto G
Z:
	aZ = aY | 131072
	goto aa
H:
	a2 = base.B2i32(a1 != 0) & i(u(w&131072)>>17)
	goto I
L:
	X = W | 33
	goto M
P:
	bd = i(512) << (uint(bc) % 32)
	goto Q
R:
	Z = bf | 131072
	bh = i(512) << (uint(bg) % 32) & 130048
	goto S
T:
	cx = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	if bj == 0 {
		goto ab
	}
	cz = *I(p.Add(a, v(u(c))+8))
	m.T0[bj].(func(*base.Module, i))(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto ac
	}
ab:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
ac:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cM = *I(p.Add(a, v(u(l0))+564))
	k = cM + 132
	cN = m.G0
	d = cN - 16
	l = s + 1
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if u(cO) <= u(l) {
		e = -1
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	cP = *I(p.Add(a, u(k)))
	ab = i(u(l) >> 5)
	ac = cP + ab<<2
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = cQ
	bo = 3
	x = i(u(l)>>(uint(bo)%32)) & bo
	if x == 0 {
		goto j
	}
	if x == 0 {
		goto j
	}
	base.MemoryFill(m, d+8, i(0), x)
j:
	bp = d + 8 | x
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	cS = cR & (i(255) << (uint(l&7) % 32))
	*B(p.Add(a, u(bp))) = b(cS)
	ad = *I(p.Add(a, v(u(d))+8))
	if ac != aa {
		goto ad
	}
	cT = *I(p.Add(a, v(u(k))+8))
	bq = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ad & (cT ^ bq)
	ae = 0
	af = l&-32 + bq
ae:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+ae)), 0, 1))))
	if br == 0 {
		goto af
	}
	ag = 0
	bs = af
ag:
	ah = 1
	bt = bs + ah
	if i(u(br)>>(uint(ag)%32))&ah == 0 {
		ag = ag + ah
		bs = bt
		goto ag
	}
	e = bt
b:
	cW = *I(p.Add(a, v(u(l0))+572))
	if u(e) < u(cW) {
		s = e
		goto x
	}
	goto h
c:
	e = -1
	goto b
ad:
	if ad != 0 {
		goto ah
	}
	bv = ac
	y = ab<<5 | 31
ai:
	ai = bv + 4
	if u(aa) <= u(ai) {
		goto aj
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if bw == 0 {
		bv = ai
		y = y + 32
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = bw
	aj = 0
	ak = y
ak:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aj)), 0, 1))))
	if bx == 0 {
		goto al
	}
	al = 0
	by = ak
am:
	am = 1
	bz = by + am
	if i(u(bx)>>(uint(al)%32))&am == 0 {
		al = al + am
		by = bz
		goto am
	}
	e = bz
	goto b
af:
	bu = ae + 1
	if bu != 4 {
		ae = bu
		af = af + 8
		goto ae
	}
	goto c
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ad
	ar = 0
	as = ab<<5 + -1
an:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+ar)), 0, 1))))
	if bF == 0 {
		goto ao
	}
	at = 0
	bG = as
ap:
	au = 1
	bH = bG + au
	if i(u(bF)>>(uint(at)%32))&au == 0 {
		at = at + au
		bG = bH
		goto ap
	}
	e = bH
	goto b
aj:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cV = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = cU & (cV ^ -1)
	an = 0
	ao = d + 12
aq:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if bB == 0 {
		goto ar
	}
	ap = 0
	bC = y - an
as:
	aq = 1
	bD = bC + aq
	if i(u(bB)>>(uint(ap)%32))&aq == 0 {
		ap = ap + aq
		bC = bD
		goto as
	}
	e = bD
	goto b
al:
	bA = aj + 1
	if bA != 4 {
		aj = bA
		ak = ak + 8
		goto ak
	}
	goto c
ar:
	bE = an + -8
	if bE != -32 {
		an = bE
		ao = ao + 1
		goto aq
	}
	goto c
ao:
	bI = ar + 1
	if bI != 4 {
		ar = bI
		as = as + 8
		goto an
	}
	goto c
	goto c
}
func Fn56617(m *base.Module) int32 {
	a := m.M
	var f, ah, c, y, z, ai, aj, A, ak, C, D, al, am, an, E, d i
	var s, g, F, G, ao, ap, aq, K, L, ar, as, at, N, au, O, av i
	var t, aw, ax, ay, P, Q, q, az, aA, aB, aC, aD, aE, R, S, aF i
	var aG, r, aH, T, aI, V, l, W, aJ, X, Y, Z, aa, aK, ab, w i
	var ac, aL, o, aM, aN, aO, aP, x, aQ, ad, aR, aS, aT, aU, aV, ae i
	var af, ag, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var n, e, a4, a5, a6, a7, a8 j
	_, _, _, _, _, _, _ = ai, al, ao, ar, aT, a0, a2
	f = 0
	ah = m.G0
	c = ah - 1200
	m.G0 = c
	y = c + 56
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = f
	z = c + 68
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = f
	*J(p.Add(a, v(u(c))+580)) = n
	*I(p.Add(a, v(u(c))+52)) = z
	ai = 60
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	A = 1
	ak = aj + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(ak))
	C = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = f
	D = c + 612
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4))) = f
	*J(p.Add(a, v(u(c))+1124)) = n
	*I(p.Add(a, v(u(c))+596)) = D
	al = 604
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	an = am + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(an))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4))) = f
	*B(p.Add(a, v(u(c))+1138)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 4))) = f
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	d = c + 48
	s = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	F = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	G = c + 612
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = g
	*I(p.Add(a, u(F))) = G
	ao = 556
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aq = ap + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aq))
	*J(p.Add(a, u(d))) = e
	K = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = g
	L = c + 68
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	ar = 12
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	at = as + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(at))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1196, 4))) = 1788
	*I(p.Add(a, v(u(c))+1192)) = 513745
	a4 = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+24)) = a4
	N = E + 128
	Fn58611(m, N, 0, c+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = Fn53755(m, c+48, 8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 128
	*J(p.Add(a, v(u(c))+1184)) = 12884901888
	*I(p.Add(a, v(u(c))+1196)) = 363
	*I(p.Add(a, v(u(c))+1192)) = 513745
	a5 = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+16)) = a5
	t = 0
	aw = Fn53750(m, c+1184, 18514668, 2, t, t, c+16, c+48, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 184, 4)))
	P = 0
	Q = c + 48
	q = Fn53317(m, ay+94, P, 111, P, Q, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	Fn57561(m, c+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	a2 = Fn53157(m, c+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	m.G0 = c + 1200
	return base.B2i32(q != 0)
a:
	aZ = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn53157(m, c+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
b:
	return 0
c:
	*I(p.Add(a, v(u(c))+44)) = 1812
	*I(p.Add(a, v(u(c))+40)) = 513745
	aB = 1
	*B(p.Add(a, v(u(c))+1136)) = b(aB)
	a6 = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = a6
	Fn52839(m, 18410812, c+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn56604(m, c+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = 74
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	Fn54500(m, aD+R, S+R, c+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn57541(m, S+24, 4, 2, c+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	T = 1
	*I(p.Add(a, v(u(r))+8)) = aH + T
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	*I(p.Add(a, v(u(r))+16)) = aI + T
	V = *I(p.Add(a, v(u(q))+4))
	l = c + 32
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+38)), 0, 1))))
	X = i(u(W)>>6) & 15
	if X != 0 {
		goto e
	}
	Y = 16384
f:
	Z = Y & 130560
	aa = aJ<<16&-131072 | Z
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ab = i(u(W)>>1) & 15
	if ab != 0 {
		goto g
	}
	w = aa & 16645632
	ac = Z
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))) = h(w)
	aL = i(u(w) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+38)), 0, 1))) = b(aL)
	*I(p.Add(a, u(l))) = ac | aK&-131072
	*I(p.Add(a, v(u(c))+1188)) = 1836
	*I(p.Add(a, v(u(c))+1184)) = 513745
	o = 0
	*I(p.Add(a, v(u(c))+1192)) = o
	aM = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(c))+1196)) = V&(o-aM&131071) + 1
	a7 = *J(p.Add(a, v(u(c))+1184))
	*J(p.Add(a, u(c))) = a7
	aN = Fn53750(m, c+1192, l, 2, o, o, c, c+48, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 184, 4)))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(18410812), 4))), u(x))
	aQ = base.AtomicLoad32_8u(m, x, i(18410840))
	if aQ != 1 {
		goto i
	}
	ad = 0
	base.AtomicStore32_8(m, ad, i(18410840), ad)
	aR = *I(p.Add(a, k[13]))
	Fn57688(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aU + 1
i:
	aV = *I(p.Add(a, u(l)))
	ae = base.I32_rem_u_s(V, aV&131071)
	af = 1
	ag = aP + i(u(ae)>>(uint(af)%32))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 94, 1))))
	Fn57541(m, ag+94, i(j(i(8)<<(uint(ae<<2&4)%32))|j(aW)), af, c+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn57561(m, c+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
e:
	Y = i(512) << (uint(X) % 32)
	goto f
g:
	w = aa | 131072
	ac = i(512) << (uint(ab) % 32) & 130048
	goto h
}
func Fn56687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, c, d, r, k, aj, ak, f, al, am, an, ao, ap, aq, G, ar i
	var K, as, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, s, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, e, aN, aO, t, aP, w, O i
	var P, l, Q, x, aQ, g, R, S, aR, aS, aT, y, n, z, A, T i
	var o, aU, U, aV, V, W, aW, aX, X, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, C, Y, a6, a7, Z, a8, a9, ba, bb, bc, bd, be, bf, bg, D i
	var bh, E, bi, bj, aa, bk, ab, bl, ac, F, ad, bm, ae, bn, af, bo i
	var ag, bp, bq, br, bs, bt, bu, q i
	var bv, ah, bw, bx, by j
	_, _ = aA, aQ
	ai = m.G0
	c = ai - 64
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 != 0 {
		goto f
	}
	ah = 0
g:
	r = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	am = i(*B(p.Add(a, v(u(f))+16)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 18, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	if al|am|an|ao == 0 {
		goto d
	}
	Fn57541(m, f+16, k, 4, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aq == 3 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 4)))
	if ar != 0 {
		goto h
	}
	K = 0
i:
	as = *I(p.Add(a, v(u(l0))+12))
	at = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, v(u(l0))+16))
	av = *I(p.Add(a, u(l3)))
	aw = *I(p.Add(a, u(l0)))
	Fn57764(m, K, as, at, au, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	ay = *I(p.Add(a, v(u(d))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	L = i(u(az)>>1) & 15
	if L != 0 {
		goto j
	}
	bw = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = bw
k:
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aF = Fn56835(m, c+36, base.B2i32(aE == 3))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto l
	}
	q = 14
c:
	m.G0 = c + 64
	return q
f:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	ah = bv
	goto g
a:
	return 0
h:
	K = G + 64
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = i(512) << (uint(L) % 32) & 130048
	aA = 0
	aB = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	N = (aB | aC<<16) & 131071
	if N != 0 {
		goto m
	}
	s = 147456
n:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 2))) = h(s)
	aD = i(u(s) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))) = b(aD)
	goto k
m:
	s = N | 131072
	goto n
l:
	aH = *I(p.Add(a, v(u(c))+36))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 184, 4)))
	aJ = *I(p.Add(a, v(u(c))+40))
	Fn57541(m, aI+40, 1, 4, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn56688(m, c+36, ah)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(c))+36))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	*I(p.Add(a, v(u(c))+32)) = e
	aN = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(c))+28)) = aN
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	if aO&192 == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4)))
	if aP != 10 {
		goto b
	}
	w = *I(p.Add(a, v(u(t))+36))
	if w == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if O == 0 {
		goto b
	}
	P = w + 4
	l = O
	Q = P
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aQ = base.B2i32(u(x) < u(e))
	if u(x) < u(e) {
		goto p
	}
	g = l
q:
	if u(x) < u(e) {
		goto r
	}
	R = 0
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l+R)), 0, 4)))
	if S != 0 {
		l = S
		Q = g
		goto o
	}
	if g == P {
		goto b
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(e) < u(aR) {
		goto b
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 65624, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = bx
b:
	if k == 0 {
		goto t
	}
	aS = *I(p.Add(a, v(u(c))+36))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 184, 4)))
	y = aj
	n = k
	z = aT + 88
	A = 1
u:
	*J(p.Add(a, v(u(c))+20)) = -4294967296
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, v(u(c))+8)) = 0
	T = 131072
	if u(n) < u(T) {
		goto v
	}
	o = T
w:
	aU = *I(p.Add(a, v(u(l0))+24))
	U = Fn56685(m, d, c+36, l1, y, o, c+8, r, base.B2i32(aU == 3))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if U != 10 {
		q = U
		goto c
	}
	V = *I(p.Add(a, v(u(c))+8))
	W = *I(p.Add(a, v(u(c))+12))
	Fn57541(m, V+62, 1, 4, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn54500(m, z, V, W)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	X = n - o
	if A&3 != 0 {
		Z = z
		goto x
	}
	Fn56650(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l0))+12))
	a0 = *I(p.Add(a, v(u(l0))+8))
	a1 = *I(p.Add(a, v(u(l0))+16))
	a2 = *I(p.Add(a, u(l3)))
	a3 = Fn56642(m, a0, a1, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = aZ + a3
	a5 = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 433
	*I(p.Add(a, v(u(c))+56)) = 504208
	by = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(c))) = by
	C = 0
	Y = Fn53750(m, c+28, c+48, 2, C, C, c, a5, C)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = Y
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 184, 4)))
	Z = a7 + 88
x:
	if X != 0 {
		y = y + o
		n = X
		z = Z
		A = A + 1
		goto u
	}
t:
	a8 = *I(p.Add(a, v(u(l0))+12))
	a9 = *I(p.Add(a, v(u(l0))+8))
	ba = *I(p.Add(a, v(u(l0))+16))
	bb = *I(p.Add(a, u(l3)))
	bc = Fn56642(m, a9, ba, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = a8 + bc
	Fn56689(m, l2, ak, e, 1, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, u(l2)))
	Fn57541(m, bf+16, k, 4, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	bh = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, u(l3)))
	if D == 0 {
		F = E
		goto e
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 47, 1))))
	if bi&4 == 0 {
		F = E
		goto e
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 60, 4)))
	aa = bj + E*12
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 2))))
	if bl&4095 != 0 {
		goto y
	}
	ac = ab & 32767
z:
	F = ac
e:
	ad = bh + F<<2 + 12
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bm | 1073741824
	ae = 10
	bn = *I(p.Add(a, v(u(l0))+24))
	if bn == 3 {
		q = ae
		goto c
	}
	af = *I(p.Add(a, v(u(l0))+20))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 64, 4)))
	if bo != 0 {
		goto A
	}
	ag = 0
B:
	bp = *I(p.Add(a, v(u(l0))+12))
	bq = *I(p.Add(a, v(u(l0))+8))
	br = *I(p.Add(a, v(u(l0))+16))
	bs = *I(p.Add(a, u(l3)))
	bt = *I(p.Add(a, u(l0)))
	Fn57764(m, ag, bp, bq, br, bs, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = ae
	goto c
p:
	g = Q
	goto q
r:
	R = 4
	goto s
v:
	o = n
	goto w
y:
	ac = i(u(ab) >> 16)
	goto z
A:
	ag = af + 64
	goto B
}
func Fn56691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, Q, R, l, S, T, U, V, W, X, Y, Z, aa, ab, e i
	var r, s, t, n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, w, x, y, az, z i
	var aA, aB, f, aC, c, A, aD, aE, aF, C, aG, aH, g, o, d, aI i
	var aJ, aK, D, aL, E, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, F i
	var aW, aX, aY, aZ, h, G, H, K, a0, L, N, a1, a2, O, a3, a4 i
	var a5, q j
	_ = ac
	P = m.G0
	b = P - 48
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = *I(p.Add(a, v(u(l0))+4))
	l = Fn56804(m, Q, R, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l
	if l != 0 {
		goto b
	}
	O = 0
c:
	m.G0 = b + 48
	return O
a:
	return 0
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	U = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, T+24, 28, 2, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 184, 4)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, X+38, 0, 1, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	r = 24
	s = 65280
	t = 8
	n = e<<(uint(r)%32) | e&s<<(uint(t)%32) | (i(u(e)>>(uint(t)%32))&s | i(u(e)>>(uint(r)%32)))
	switch n + 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	a5 = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = a5
	ac = Fn56692(m, b+8, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(b))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 184, 4)))
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = *I(p.Add(a, v(u(b))+12))
	Fn57541(m, af+8, ah, 4, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 184, 4)))
	am = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, al+12, n, 4, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 184, 4)))
	aq = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, ap+8, -1, 4, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 184, 4)))
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn57541(m, at+8, av, 4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	ay = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 184, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	q = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	y = base.I32_wrap_i64(q)
	if 163208757247 < v(q) {
		goto h
	}
	if y != -1 {
		goto e
	}
h:
	az = *I(p.Add(a, k[14]))
	z = w + 39
	if u((az+-1)&z) <= 37 {
		goto d
	}
	Fn57541(m, z, y, 4, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn57541(m, w+43, base.I32_wrap_i64(j(v(q)>>32)), 2, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = f
	aC = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 184, 4)))
	*I(p.Add(a, v(u(b))+36)) = c
	A = c + 45
	*I(p.Add(a, v(u(b))+40)) = A
	Fn56693(m, b+36)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+32)) = aE
	aF = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	*I(p.Add(a, v(u(b))+24)) = C
	*I(p.Add(a, v(u(b))+28)) = C + 53
	Fn56693(m, b+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 184, 4)))
	o = g + 61
	*I(p.Add(a, v(u(b))+12)) = o
	*I(p.Add(a, v(u(b))+8)) = g
	d = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+16)) = d
	aI = *I(p.Add(a, v(u(l0))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	D = i(u(aK)>>1) & 15
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if D != 0 {
		goto i
	}
	E = aL & 131071
j:
	Fn57541(m, g+65, E+-71, 2, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))))
	aO = i(*B(p.Add(a, v(u(c))+45)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if aN|aO|aP|aQ != 0 {
		goto k
	}
	Fn56694(m, b+36, b+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(b))+20))
	aT = *I(p.Add(a, v(u(b))+12))
	L = aS
	N = aT
l:
	Fn57541(m, N+6, 65535, 2, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(l0)))
	O = a2
	goto c
i:
	E = i(512) << (uint(D) % 32) & 130048
	goto j
k:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 1))))
	F = aU<<8 | aV
	Fn57541(m, g+63, F, 2, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn57541(m, o, 0, 2, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn57541(m, c+F, 61, 2, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn57541(m, c+49, 61, 2, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+45))
	G = 24
	H = 65280
	K = 8
	Fn57541(m, A, h<<(uint(G)%32)|h&H<<(uint(K)%32)|(i(u(h)>>(uint(K)%32))&H|i(u(h)>>(uint(G)%32)))+1, 4, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	L = d
	N = o
	goto l
}
func Fn56982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, au, b, H, K, av, g, e, aw, L, N, n, o, O, P, Q i
	var q, R, T, U, ax, ay, az, aA, x, y, V, z, W, aB, aC, aD i
	var aE, h, aF, X, aG, aH, aI, aJ, Y, Z, A, r, aa, c, ab, aK i
	var aL, aM, aN, ac, aO, C, aP, aQ, aR, aS, aT, aU, aV, s, ad, ae i
	var af, t, ag, ah, ai, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5 i
	var a6, D, E, aj, l, d, ak, w, al, am, an, ao, ap, aq, ar, F j
	var a7, as, at, a8 j
	_, _, _, _ = ay, aR, aX, a1
	G = 0
	au = m.G0
	b = au - 128
	m.G0 = b
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-1)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-2)), 0, 1))))
	av = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = (av - g) & l1
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if -1 < aw {
		goto d
	}
	L = g + -1
	N = K<<8 | H
	if N != 0 {
		goto e
	}
	n = 0
f:
	if u(g) <= u(n) {
		goto g
	}
	y = -4
	V = n
	z = -3
h:
	W = e + V
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+z)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+y)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 2523
	*I(p.Add(a, v(u(b))+88)) = 512797
	a6 = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+24)) = a6
	h = Fn54415(m, b+96, b+24, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 98376, 4)))
	Fn52871(m, b+104, aG+16, b+127)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		f = h
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	aj = 0
	l = 4294967295
	d = 32
	ak = j(v(D) >> (uint(d) % 64))
	w = D&l*1048577 + ak ^ 1653893711
	al = j(v(w) >> (uint(d) % 64))
	am = j(v(E) >> (uint(d) % 64))
	an = w & l
	ao = E & l
	ap = an * ao
	aq = j(v(ap)>>(uint(d)%64)) + an*am
	ar = aq&l + al*ao
	*J(p.Add(a, v(u(b))+8)) = aj*E + aj*w + al*am + j(v(aq)>>(uint(d)%64)) + j(v(ar)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = ar<<(uint(d)%64) | ap&l
	aI = *I(p.Add(a, v(u(X))+v(k[15])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	F = *J(p.Add(a, v(u(b))+104))
	a7 = *J(p.Add(a, v(u(b))+8))
	as = w - F*a7
	if v(as) < v(F) {
		goto i
	}
	at = F
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.I32_wrap_i64(as-at)<<2)), 0, 4)))
	if Y == 0 {
		goto k
	}
	Z = 8
	A = 3
	r = i(u((aC<<(uint(Z)%32)|aB)&65528) >> (uint(A) % 32))
	aa = 1
	c = Y
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if aK != base.I32_wrap_i64(D) {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if aL != base.I32_wrap_i64(ak) {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(aM) <= u(r) {
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(u(r)>>(uint(A)%32)))), 56, 1))))
	if aa<<(uint(r&7)%32)&aN == 0 {
		goto a
	}
	ac = *I(p.Add(a, u(c)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 68, 1))))
	if aO != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if C&2048 != 0 {
		goto a
	}
	if r == aa {
		goto m
	}
	if C&1024 != 0 {
		goto a
	}
m:
	aP = *I(p.Add(a, v(u(c))+12))
	Fn56964(m, C&15|544, l0, i(u(aE<<(uint(Z)%32)|aD)>>(uint(A)%32)), aP, ac, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		f = h
		goto b
	}
a:
	if ab != 0 {
		c = ab
		goto l
	}
k:
	aR = Fn56864(m, h+4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		f = h
		goto b
	}
	aT = *I(p.Add(a, k[16]))
	Fn56866(m, aT+64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto n
	}
	m.G0 = b + 128
	return
b:
	a0 = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = Fn56864(m, f+4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, a3+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto o
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
c:
	return
p:
	s = *I(p.Add(a, v(u(e))+34))
	ad = 24
	ae = 65280
	af = 8
	t = *I(p.Add(a, v(u(e))+4))
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = t<<(uint(ag)%32) | t&ah<<(uint(ai)%32) | (i(u(t)>>(uint(ai)%32))&ah | i(u(t)>>(uint(ag)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = s<<(uint(ad)%32) | s&ae<<(uint(af)%32) | (i(u(s)>>(uint(af)%32))&ae | i(u(s)>>(uint(ad)%32)))
	*I(p.Add(a, v(u(b))+64)) = x
	*I(p.Add(a, v(u(b))+72)) = l1
	*I(p.Add(a, v(u(b))+68)) = (g + -1) & l1
	aW = *I(p.Add(a, k[17]))
	aX = Fn9386(m, aW, 1557723, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		f = G
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = K<<8 | H
	if u(g) <= u(x) {
		goto p
	}
	y = -5
	V = x
	z = -4
	goto h
g:
	o = *I(p.Add(a, v(u(e))+34))
	O = 24
	P = 65280
	Q = 8
	q = *I(p.Add(a, v(u(e))+4))
	R = 24
	T = 65280
	U = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = q<<(uint(R)%32) | q&T<<(uint(U)%32) | (i(u(q)>>(uint(U)%32))&T | i(u(q)>>(uint(R)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = o<<(uint(O)%32) | o&P<<(uint(Q)%32) | (i(u(o)>>(uint(Q)%32))&P | i(u(o)>>(uint(O)%32)))
	*I(p.Add(a, v(u(b))+32)) = n
	*I(p.Add(a, v(u(b))+40)) = l1
	*I(p.Add(a, v(u(b))+36)) = L & l1
	ax = *I(p.Add(a, k[17]))
	ay = Fn9386(m, ax, 1557723, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		f = G
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = L & (l1 + N)
	goto f
i:
	at = 0
	goto j
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		f = h
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto c
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, V, b, W, n, X, w, Y, x, Z, o, aa, ab, y, ac, ad i
	var ae, af, z, A, q, c, C, ag, ah, ai, aj, ak, D, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, E, aQ, aR, g i
	var aS, h, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var r, a6, a7, s, F, e, d, G, l, H, K, L, N, O, P, Q j
	var t, a8, R, T, a9, ba j
	_, _, _, _, _, _, _, _, _, _, _, _ = X, aq, as, aE, aJ, aL, aT, aV, aX, aZ, a2, a4
	f = 0
	V = m.G0
	b = V - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = 3860
	*I(p.Add(a, v(u(b))+204)) = 512797
	W = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u((f-W)&l2)), 42, 1))))
	X = base.B2i32(n < f)
	if n < f {
		goto f
	}
	w = -4
g:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+w)), 0, 1))))
	if n < f {
		goto h
	}
	x = -5
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+x)), 0, 1))))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	a6 = *J(p.Add(a, v(u(b))+204))
	*J(p.Add(a, v(u(b))+32)) = a6
	o = Fn54415(m, b+212, b+32, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+200)) = 3861
	*I(p.Add(a, v(u(b))+196)) = 512797
	a7 = *J(p.Add(a, v(u(b))+196))
	*J(p.Add(a, v(u(b))+24)) = a7
	Fn52839(m, l0, b+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 98376, 4)))
	Fn52871(m, b+40, ac+16, b+223)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	s = *J(p.Add(a, v(u(b))+48))
	F = 0
	e = 4294967295
	d = 32
	G = j(v(r) >> (uint(d) % 64))
	l = r&e*1048577 + G ^ 1653893711
	H = j(v(l) >> (uint(d) % 64))
	K = j(v(s) >> (uint(d) % 64))
	L = l & e
	N = s & e
	O = L * N
	P = j(v(O)>>(uint(d)%64)) + L*K
	Q = P&e + H*N
	*J(p.Add(a, v(u(b))+8)) = F*s + F*l + H*K + j(v(P)>>(uint(d)%64)) + j(v(Q)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = Q<<(uint(d)%64) | O&e
	ae = *I(p.Add(a, v(u(y))+v(k[15])))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	t = *J(p.Add(a, v(u(b))+40))
	a8 = *J(p.Add(a, v(u(b))+8))
	R = l - t*a8
	if v(R) < v(t) {
		goto j
	}
	T = t
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(R-T)<<2)), 0, 4)))
	if z == 0 {
		goto l
	}
	A = Z<<8 | Y
	q = i(u(A) >> 3)
	c = z
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if ag != base.I32_wrap_i64(r) {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if ah != base.I32_wrap_i64(G) {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(ai) <= u(q) {
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(u(A)>>6))), 56, 1))))
	if i(1)<<(uint(q&7)%32)&aj == 0 {
		goto c
	}
	ak = *I(p.Add(a, u(c)))
	if ak != l0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if D&1024 == 0 {
		goto c
	}
	if D&15 == l3 {
		goto n
	}
c:
	if C != 0 {
		c = C
		goto m
	}
l:
	al = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(al))
	am = base.AtomicLoad32_8u(m, l0, i(28))
	if am != 1 {
		goto o
	}
	an = 0
	base.AtomicStore32_8(m, l0, i(28), an)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = ar + 1
o:
	as = Fn56864(m, o+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, k[16]))
	Fn56866(m, au+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto p
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1036, 4)))
	aR = *I(p.Add(a, v(u(E))+1032))
	g = Fn52838(m, b+40, 1, 13053)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	h = g + 4
	aT = Fn9639(m, h, 1528844, 28)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	aV = Fn8117(m, h, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	aX = Fn9639(m, h, 1537684, 45)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = Fn8136(m, h, aR, aQ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a4 = Fn59015(m, g)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	m.G0 = b + 224
	return
f:
	w = -3
	goto g
h:
	x = -4
	goto i
a:
	return
e:
	aL = Fn56864(m, o+4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, k[16]))
	Fn56866(m, aN+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto r
	}
	goto q
s:
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[9])) = aK + 1
	goto e
b:
	aD = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = Fn56864(m, o+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aG+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto t
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
n:
	Fn56993(m, c, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ay))
	az = base.AtomicLoad32_8u(m, l0, i(28))
	if az != 1 {
		goto e
	}
	aA = 0
	base.AtomicStore32_8(m, l0, i(28), aA)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto s
j:
	T = 0
	goto k
p:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn59015(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
}
func Fn58556(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, c, ab, ac, ad, t, ae, af, ag, q, ah, ai, w, aj, ak, al i
	var x, am, an, y, ao, ap, aq, z, e, A, ar, as, C, at, D, E i
	var au, av, aw, F, G, K, r, ax, L, N, O, ay, az, aA, d, s i
	var g, P, Q, aB, aC, aD, R, S, aE, aF, aG, T, aH, aI, aJ, n i
	var aK, W, aL, aM, aN, aO, aP, X, aQ, aR, aS, aT, aU, Y, aV, aW i
	var aX, aY, aZ, Z, a0, a1, o i
	var l, f, a2, a3, a4, a5, a6, a7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = af, ak, ap, ar, au, aB, aE, aM, aS, aW, aY, a0, a2, a3, a4, a5
	_ = a6
	aa = m.G0
	c = aa - 1920
	m.G0 = c
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18408362, 1))) = b(ab)
	Fn54876(m, 18408312)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 1
	*B(p.Add(a, k[18])) = b(ad)
	t = Fn52838(m, c+1764, 3, 12923)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150376
	af = Fn59015(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, k[19])) = -3
	q = Fn54842(m, 18408312, 1, 12582912)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q == 10 {
		goto f
	}
	if q != 1000 {
		goto g
	}
	ai = *I(p.Add(a, k[20]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = ai
	w = Fn52841(m, c+1612, 1, 12924, c+168)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150416
	ak = Fn59015(m, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 11
c:
	m.G0 = c + 1920
	return o
a:
	return 0
e:
	a0 = Fn53157(m, c+168)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	o = Z
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11150416
	aY = Fn59015(m, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = 11
	goto e
g:
	aU = *I(p.Add(a, k[20]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = aU
	Y = Fn52841(m, c+1460, 1, 12925, c+168)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150416
	aW = Fn59015(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	o = q
	goto c
f:
	x = Fn54843(m, 18408312, 1, l0, c+1916, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if x == 10 {
		goto i
	}
	an = *I(p.Add(a, k[20]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = an
	y = Fn52841(m, c+1308, 1, 12926, c+168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 11150416
	ap = Fn59015(m, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = x
	goto c
i:
	z = c + 176
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = l
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = e
	A = c + 188
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = e
	*J(p.Add(a, v(u(c))+700)) = l
	*I(p.Add(a, v(u(c))+172)) = A
	ar = 180
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(180), 4)))))
	C = 1
	at = as + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(180), 4))), u(at))
	D = c + 720
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = e
	E = c + 732
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1252, 4))) = e
	*J(p.Add(a, v(u(c))+1244)) = l
	*I(p.Add(a, v(u(c))+716)) = E
	au = 724
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(724), 4)))))
	aw = av + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(724), 4))), u(aw))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = e
	*B(p.Add(a, v(u(c))+1258)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = e
	F = *I(p.Add(a, k[21]))
	G = *I(p.Add(a, k[22]))
	if F == G {
		O = e
		goto j
	}
	K = 0
	r = F
k:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 4)))
	L = ax + K
	N = r + 224
	if N != G {
		K = L
		r = N
		goto k
	}
	O = L
j:
	ay = *I(p.Add(a, k[19]))
	az = Fn53411(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if az == 0 {
		goto l
	}
	d = c + 168
	s = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	P = c + 720
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	Q = c + 732
	*I(p.Add(a, v(u(d))+548)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = g
	*I(p.Add(a, u(P))) = Q
	aB = 556
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aD = aC + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aD))
	*J(p.Add(a, u(d))) = f
	R = c + 176
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = g
	S = c + 188
	*I(p.Add(a, v(u(d))+4)) = S
	*I(p.Add(a, u(R))) = S
	aE = 12
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aG = aF + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aG))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	T = *I(p.Add(a, v(u(c))+1268))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 14862258, 1))))
	if aH != 1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+1268)) = 2
m:
	if T != 2 {
		goto n
	}
	aI = i(*B(p.Add(a, v(u(c))+1258)))
	if aI != 1 {
		goto o
	}
	aJ = *I(p.Add(a, v(u(c))+1260))
	n = aJ<<6&8128 + 18416584
	aK = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aK + -1 {
	case 0, 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	a2 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	W = 0
	*I(p.Add(a, v(u(c))+1260)) = W
	*B(p.Add(a, v(u(c))+1258)) = b(W)
o:
	*I(p.Add(a, v(u(c))+1268)) = 2
n:
	aL = *I(p.Add(a, k[19]))
	aM = Fn53285(m, aL, O, c+168)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	Fn57561(m, c+168)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		Z = 10
		goto e
	}
d:
	aR = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = Fn53157(m, c+168)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
l:
	aP = *I(p.Add(a, k[20]))
	*I(p.Add(a, v(u(c))+12)) = aP
	X = Fn52841(m, c+16, 1, 12927, c+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	goto h
s:
	a6 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
r:
	a5 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
q:
	a4 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
p:
	a3 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
}
func Fn58617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, am, r, an, d, Q, R, s, w, ao, x, T, U, b, ap, n i
	var V, c, aq, y, ar, W, o, X, t, as, z, A, at, C, Y, D i
	var au, Z, f, aa, ab, ac, ad, E, F, av, G, K, aw, ae, q, af i
	var L, N, O, ax, ag, g, ah, ai, aj, k, l, e, ay, ak, az, aA i
	var aB, aC, aD, aE, aF, al, aG, aH, aI, aJ, aK, aL i
	var aM j
	_ = ao
	P = l3
	am = m.G0
	r = am - 16
	m.G0 = r
	Fn53125(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	d = l0 + 28
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if Q == 0 {
		b = d
		goto j
	}
	R = d
	s = Q
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ao = base.B2i32(u(w) < u(l1))
	if u(w) < u(l1) {
		goto l
	}
	x = s
m:
	if u(w) < u(l1) {
		goto n
	}
	T = 0
o:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s+T)), 0, 4)))
	if U != 0 {
		R = x
		s = U
		goto k
	}
	b = x
j:
	ap = Fn9478(m, l2)
	a = m.M
	n = ap + l2 + -1
p:
	if u(n) <= u(l2) {
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if V == 92 {
		goto e
	}
	if V != 47 {
		n = n + -1
		goto p
	}
e:
	c = Fn9646(m, r, n+1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(P)
	y = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, u(c))) = 0
	W = c + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = 0
	if b == d {
		goto q
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(X) <= u(l1) {
		goto r
	}
q:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	as = *I(p.Add(a, v(u(l0))+24))
	if b == as {
		G = b
		goto f
	}
	if t != 0 {
		goto s
	}
	z = b
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z == at {
		z = A
		goto t
	}
	D = A
u:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	if u(au) < u(l1) {
		G = D
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if Z == 0 {
		k = d
		l = d
		goto a
	}
	f = Z
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(aa) <= u(l1) {
		goto v
	}
	ab = *I(p.Add(a, u(f)))
	if ab != 0 {
		f = ab
		goto g
	}
	k = f
	l = f
a:
	e = Fn9055(m, 36)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if e != 0 {
		goto w
	}
	ak = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 9706628
	Fn9040(m, ak, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
l:
	x = R
	goto m
n:
	T = 4
	goto o
d:
	aI = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aI {
		goto y
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
y:
	Fn53127(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	m.G0 = r + 16
	return
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = o
	*I(p.Add(a, v(u(e))+24)) = ar
	*I(p.Add(a, v(u(e))+20)) = y
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+16)) = l1
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 2))) = h(P)
	*I(p.Add(a, v(u(e))+8)) = k
	aF = *I(p.Add(a, v(u(l0))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if al == 0 {
		goto z
	}
	*I(p.Add(a, v(u(l0))+24)) = al
z:
	aG = *I(p.Add(a, v(u(l0))+28))
	Fn13373(m, aG, e)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = aH + 1
	goto d
c:
	if -1 < o {
		goto d
	}
	Fn9018(m, y, o&2147483647)
	a = m.M
	goto d
h:
	if N == d {
		k = L
		l = O
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	if u(l1) < u(ax) {
		k = L
		l = O
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ag == 0 {
		k = d
		l = d
		goto a
	}
	g = ag
i:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(ah) <= u(l1) {
		goto A
	}
	ai = *I(p.Add(a, u(g)))
	if ai != 0 {
		g = ai
		goto i
	}
	k = g
	l = g
	goto a
B:
	q = ad
C:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if af != 0 {
		q = af
		goto C
	}
	L = q
	N = q
	O = q
	goto h
f:
	if t != 0 {
		goto D
	}
	K = b
E:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aw != 0 {
		goto c
	}
	if t != 0 {
		goto F
	}
	ae = b
G:
	k = ae
	l = K
	goto a
r:
	if u(l1) <= u(X) {
		goto c
	}
	ad = *I(p.Add(a, v(u(b))+4))
	if ad != 0 {
		goto B
	}
	E = b
H:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if E != av {
		E = F
		goto H
	}
	L = b
	N = F
	O = b + 4
	goto h
s:
	C = t
I:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if Y != 0 {
		C = Y
		goto I
	}
	D = C
	goto u
J:
	k = f
	l = f + 4
	goto a
v:
	if u(l1) <= u(aa) {
		goto c
	}
	ac = *I(p.Add(a, v(u(f))+4))
	if ac != 0 {
		f = ac
		goto g
	}
	goto J
D:
	K = G + 4
	goto E
F:
	ae = G
	goto G
K:
	k = g
	l = g + 4
	goto a
A:
	if u(l1) <= u(ah) {
		goto c
	}
	aj = *I(p.Add(a, v(u(g))+4))
	if aj != 0 {
		g = aj
		goto i
	}
	goto K
x:
	aB = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if -1 < o {
		goto L
	}
	Fn9018(m, y, o&2147483647)
	a = m.M
L:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aC {
		goto M
	}
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
	goto b
}
func Fn59435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, K, x, ap, aq, ar, L, y, as, at, au, N, d, O, l, g i
	var av, z, aw, P, ax, ay, A, C, D, az, Q, R, S, T, aA, aB i
	var n, e, E, aC, U, aD, aE, V, o, aF, W, X, Y, Z, aG, aH i
	var k, f, F, aI, aJ, aa, q, aK, ab, ac, r, aL, ad, ae, aM, aN i
	var aO, aP, s, af, aQ, c, aR, aS, ag, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, ah, G, ai, t, w, aj, ak, al, a4, a5, am, an i
	var a6, a7, a8, a9, ba, H, bb, bc, bd, J, be, bf, bg, ao, bh i
	var bi, bj j
	_, _, _, _, _, _ = ap, aU, aX, a8, bb, be
	h = 0
	K = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(h)
	*B(p.Add(a, v(u(l0))+17)) = b(h)
	*B(p.Add(a, v(u(l0))+8)) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if x == h {
		goto g
	}
	ap = Fn59114(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn60393(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	L = 0
	*I(p.Add(a, v(u(l0))+28)) = L
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y == L {
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	m.T0[at].(func(*base.Module, i))(m, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	N = 4
	d = l0 + N
	O = 0
	*I(p.Add(a, v(u(l0))+32)) = O
	l = l1 + N
	g = Fn9478(m, l)
	a = m.M
	av = *I(p.Add(a, v(u(l0))+4))
	if O < av {
		goto b
	}
	z = l0 + 8
	if g != 0 {
		goto i
	}
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aw)
	P = l1 + 16
	ax = Fn9478(m, P)
	a = m.M
	n = P
	e = ax
j:
	E = l0 + 17
	if e != 0 {
		goto k
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aC)
	U = l1 + 22
	aD = Fn9478(m, U)
	a = m.M
	k = U
	f = aD
l:
	F = l0 + 22
	if f != 0 {
		goto m
	}
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aI)
b:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	aO = *I(p.Add(a, v(u(l1))+28))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 1))))
	if aP != 0 {
		goto n
	}
	s = aN + aO
o:
	if s == 0 {
		goto p
	}
	af = Fn9478(m, s)
	a = m.M
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 1 <= aQ {
		goto c
	}
	if af == 0 {
		goto d
	}
	c = Fn60392(m, 56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(aS)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = ag
	aT = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))) = b(ag)
	aU = Fn59301(m, c, s, af, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto r
	}
	a3 = *I(p.Add(a, u(d)))
	if 1 <= a3 {
		goto c
	}
	ah = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+52))
	if G < 1 {
		am = G
		an = ah
		goto s
	}
	ai = G
	t = ah
t:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if u((w+-65)&255) < 26 {
		goto u
	}
	aj = w
v:
	if w == 95 {
		goto w
	}
	ak = aj
x:
	*B(p.Add(a, u(t))) = b(ak)
	al = ai + -1
	if al != 0 {
		ai = al
		t = t + 1
		goto t
	}
	a4 = *I(p.Add(a, v(u(c))+52))
	a5 = *I(p.Add(a, u(c)))
	am = a4
	an = a5
s:
	a6 = Fn60124(m, 24498, an, am)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto y
	}
	a8 = Fn59114(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = 1
c:
	ao = Fn59378(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = ao
	if ao != 0 {
		goto z
	}
	*I(p.Add(a, u(d))) = 7
z:
	return l0
a:
	return 0
i:
	if -1 < g {
		A = g
		goto A
	}
	ay = Fn9478(m, l)
	a = m.M
	A = ay
A:
	if 6 < u(A+-2) {
		goto B
	}
	C = l
	D = A + -1
C:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	Q = az&-33 + -65
	if 25 < u(Q&255) {
		goto D
	}
	if D != 0 {
		C = C + 1
		D = D + -1
		goto C
	}
D:
	if u(Q&255) < 26 {
		R = 1
		goto E
	}
B:
	R = 0
E:
	if R == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1
		goto b
	}
	if g == 0 {
		goto F
	}
	base.MemoryCopy(m, z, l, g)
F:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+g)), 0, 1))) = b(S)
	T = l1 + 16
	aA = Fn9478(m, T)
	a = m.M
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if S < aB {
		goto b
	}
	n = T
	e = aA
	goto j
k:
	if -1 < e {
		V = e
		goto G
	}
	aE = Fn9478(m, n)
	a = m.M
	V = aE
G:
	if V != 4 {
		goto H
	}
	o = 0
I:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))))
	W = aF&-33 + -65
	if 25 < u(W&255) {
		goto J
	}
	if o != 3 {
		o = o + 1
		goto I
	}
J:
	if u(W&255) < 26 {
		X = 1
		goto K
	}
H:
	X = 0
K:
	if X == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1
		goto b
	}
	if e == 0 {
		goto L
	}
	base.MemoryCopy(m, E, n, e)
L:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+e)), 0, 1))) = b(Y)
	Z = l1 + 22
	aG = Fn9478(m, Z)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if Y < aH {
		goto b
	}
	k = Z
	f = aG
	goto l
m:
	if -1 < f {
		aa = f
		goto M
	}
	aJ = Fn9478(m, k)
	a = m.M
	aa = aJ
M:
	switch aa + -2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
e:
	ae = 0
P:
	if ae == 0 {
		goto Q
	}
	if f == 0 {
		goto R
	}
	base.MemoryCopy(m, F, k, f)
R:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+f)), 0, 1))) = b(aM)
	goto b
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1
	goto b
f:
	ae = 1
	goto P
O:
	r = 0
S:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 1))))
	ad = aL + -48
	if 9 < u(ad&255) {
		goto T
	}
	if r != 2 {
		r = r + 1
		goto S
	}
T:
	if u(ad&255) < 10 {
		goto f
	}
	goto e
N:
	q = 0
U:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+q)), 0, 1))))
	ab = aK&-33 + -65
	if 25 < u(ab&255) {
		goto V
	}
	ac = 1
	if q != ac {
		q = q + ac
		goto U
	}
V:
	if 26 <= u(ab&255) {
		goto e
	}
	goto f
d:
	J = *I(p.Add(a, v(u(l0))+28))
	if J == 0 {
		goto W
	}
	be = Fn59114(m, J)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn60393(m, J)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
W:
	*I(p.Add(a, v(u(l0))+28)) = 0
	goto c
p:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if a2 < 1 {
		goto d
	}
	goto c
n:
	s = 9359917
	goto o
q:
	a1 = *I(p.Add(a, u(d)))
	if 1 <= a1 {
		goto c
	}
	*I(p.Add(a, u(d))) = 7
	goto c
X:
	aZ = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = K
	Fn60393(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
r:
	aW = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = K
	aX = Fn59114(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto X
u:
	aj = w | 32
	goto v
w:
	ak = 45
	goto x
y:
	H = *I(p.Add(a, v(u(l0))+28))
	if H == 0 {
		goto Y
	}
	bb = Fn59114(m, H)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn60393(m, H)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
Y:
	*I(p.Add(a, v(u(l0))+28)) = c
	goto c
}
func Fn59607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, C, c, f, g, r, s, l, t, n, D, w, h, E, F, G i
	var H, K, L, N, O, P, Q, o, R, x, S, T, U, V, W, X i
	var Y, Z, y, aa, ab, ac, z, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var d, k, A, q, ay, az, aA, aB j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, K, U, W, Y, ab, ae, ag, ai, al, ao, aq, as, au, aw
	e = 0
	C = m.G0
	c = C - 224
	m.G0 = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = d
	*B(p.Add(a, v(u(l0))+24)) = b(e)
	k = 4294967321
	*J(p.Add(a, v(u(l0))+16)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+168)) = k
	*I(p.Add(a, u(l0))) = 11256640
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 8))) = d
	*I(p.Add(a, v(u(l0))+12)) = l0 + 56
	f = 11514844
	*I(p.Add(a, v(u(l0))+8)) = f
	g = 11514704
	*I(p.Add(a, v(u(l0))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = d
	A = 4785074604081152
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = A
	*I(p.Add(a, v(u(l0))+164)) = l0 + 208
	*I(p.Add(a, v(u(l0))+160)) = f
	*I(p.Add(a, v(u(l0))+156)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+320)) = k
	*I(p.Add(a, v(u(l0))+316)) = l0 + 360
	*I(p.Add(a, v(u(l0))+312)) = f
	*I(p.Add(a, v(u(l0))+308)) = g
	r = 1114112
	*I(p.Add(a, v(u(l0))+208)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+340)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+348)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+356)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = l0 + 512
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+492)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+500)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+508)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4))) = l1
	*I(p.Add(a, v(u(l0))+512)) = r
	s = l0 + 460
	l = l0 + 308
	t = l0 + 156
	n = Fn59580(m, c+8, 11256668)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = q
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = q
	*B(p.Add(a, v(u(c))+92)) = b(w)
	*J(p.Add(a, v(u(c))+84)) = 4294967321
	*I(p.Add(a, v(u(c))+80)) = c + 124
	*I(p.Add(a, v(u(c))+76)) = f
	*I(p.Add(a, v(u(c))+72)) = g
	h = Fn60311(m, c+72, n, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	K = Fn60353(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < N {
		goto e
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, l0, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	o = Fn59595(m, c+8, 11256724)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Fn60311(m, s, o, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	W = Fn60353(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn60237(m, x, 32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Fn60239(m, t, h, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn60234(m, l, 6016, 6067)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 1114112
	*J(p.Add(a, v(u(c))+8)) = 26195005544402
	z = 2
	Fn60279(m, y, c+8, z, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn60287(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn60287(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn60287(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aw = Fn60245(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	m.G0 = c + 224
	return l0
b:
	an = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn60245(m, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = Fn60245(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = Fn60245(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256124
	au = Fn60245(m, l0+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
c:
	return 0
d:
	F = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = Fn60353(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
a:
	ak = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn60245(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
f:
	T = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = Fn60353(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn60090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, bl, c, bm, d, bn, T, as, at, U, au, av, aw, V, E, bo i
	var W, ax, bp, ay, az, X, aA, s, aB, aC, aD, F, n, Y, Z, aa i
	var aE, bq, br, bs, aF, ab, bt, bu, aG, bv, G, bw, ac, aH, aI, bx i
	var by, bz, aJ, bA, t, bB, ad, ae, aK, aL, aM, bC, af, aN, aO, aP i
	var ag, aQ, aR, ah, H, bD, ai, aS, bE, aT, aU, aj, aV, w, aW, aX i
	var aY, ak, aZ, e, a0, bF, x, a1, a2, y, bG, z, a3, a4, A, bH i
	var C, a5, a6, a7, D, bI, a8, k, f, g, bJ, K, al, bK, a9, ba i
	var bb, am, an, L, o, q, N, bc, bL, bd, ao, be, O, bf, bg, ap i
	var P, r, bh, bi, aq, bM, bN, bO, bP, Q, ar, bj, bQ, bR, bS, bk i
	var R, S, h i
	var bT j
	l = 0
	bl = m.G0
	c = bl - 208
	m.G0 = c
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if l < bm {
		h = l
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		h = l
		goto a
	}
	if l1 == 45 {
		goto i
	}
	if l1 == 95 {
		goto i
	}
	if l1 != 64 {
		goto o
	}
	bn = *I(p.Add(a, u(l0)))
	bg = bn
	ap = d
	P = 0
p:
	r = 0
	bh = l3
q:
	bi = bg + r
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	if aq == 46 {
		R = r
		S = P
		goto e
	}
	if aq == 64 {
		R = r
		S = P
		goto e
	}
	if r != 179 {
		goto r
	}
	*I(p.Add(a, u(l4))) = 1
	h = 0
a:
	m.G0 = c + 208
	return h
f:
	h = Z
	goto a
e:
	h = R + S
	goto a
s:
	R = 0
	S = O
	goto e
o:
	e = *I(p.Add(a, u(l0)))
	a0 = 0
	if e&3 == a0 {
		goto j
	}
	if d == 0 {
		goto j
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bF != 64 {
		goto t
	}
	o = e
	q = d
c:
	N = o
	bc = q
u:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bL != 64 {
		goto v
	}
	ao = N
w:
	if e == 0 {
		h = l
		goto a
	}
	if ao == 0 {
		h = l
		goto a
	}
	be = ao - e
	if be == -1 {
		h = l
		goto a
	}
	O = be + 1
	bf = d - O
	if bf == 0 {
		goto s
	}
	bg = O + e
	ap = bf
	P = O
	goto p
i:
	bT = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = bT
	T = 0
	as = c + 200
	at = 1409252
	U = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	au = -1
	av = Fn9478(m, at)
	a = m.M
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if u(aw) <= u(T) {
		s = au
		goto k
	}
	if av == 0 {
		s = au
		goto k
	}
	V = U + aw
	E = U + T
x:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	W = at
	ax = av
y:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bo&255 == bp {
		X = E
		goto z
	}
	ay = ax + -1
	if ay != 0 {
		W = W + 1
		ax = ay
		goto y
	}
	az = E + 1
	if az != V {
		E = az
		goto x
	}
	X = V
z:
	if X == V {
		goto A
	}
	aA = X - U
B:
	s = aA
k:
	aB = *I(p.Add(a, v(u(c))+204))
	aC = s + 1
	aD = base.B2i32(aC == 0) | base.B2i32(aC == aB)
	if aD != 0 {
		goto C
	}
	F = s
D:
	if 179 < u(F) {
		goto E
	}
	n = F
	Y = l3
	Z = F
	aa = s
	aE = aD
F:
	if l2 == 0 {
		aJ = Y
		goto G
	}
	if Y&1 == 0 {
		goto H
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
	m.T0[br].(func(*base.Module, i, i, i))(m, l2, 545311, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
H:
	*I(p.Add(a, v(u(c))+12)) = 0
	aF = 179
	if n < aF {
		goto I
	}
	ab = aF
J:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 12, 4)))
	aG = m.T0[bu].(func(*base.Module, i, i, i, i, i, i) i)(m, l2, ab, ab, c+16, 179, c+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto d
	}
	if n == 0 {
		goto K
	}
	G = 0
L:
	bw = *I(p.Add(a, v(u(c))+200))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw+G)), 0, 1))))
	if u((ac+-97)&255) < 26 {
		goto M
	}
	aH = ac
N:
	*B(p.Add(a, base.MemoryEA(m, v(u(aG+G)), 0, 1))) = b(aH)
	aI = G + 1
	if n != aI {
		G = aI
		goto L
	}
K:
	bx = *I(p.Add(a, u(l2)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	m.T0[by].(func(*base.Module, i, i, i))(m, l2, aG, n)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	aJ = 1
G:
	if aE&1 != 0 {
		goto f
	}
	bA = *I(p.Add(a, v(u(c))+200))
	t = bA + aa
	*I(p.Add(a, v(u(c))+200)) = t
	bB = *I(p.Add(a, v(u(c))+204))
	ad = bB - aa
	*I(p.Add(a, v(u(c))+204)) = ad
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ae == 46 {
		goto f
	}
	if ae == 64 {
		goto f
	}
	if u(ad) < 3 {
		goto g
	}
	if ae != 45 {
		goto g
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	aL = aK + -84
	if 4 < u(aL) {
		goto O
	}
	if i(1)<<(uint(aL)%32)&19 != 0 {
		goto P
	}
O:
	aM = aK + -116
	if 4 < u(aM) {
		goto g
	}
	if i(1)<<(uint(aM)%32)&19 == 0 {
		goto g
	}
P:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	if bC == 45 {
		goto f
	}
g:
	af = -1
	*I(p.Add(a, v(u(c))+204)) = ad + af
	*I(p.Add(a, v(u(c))+200)) = t + 1
	aN = c + 200
	aO = 1409252
	aP = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aQ = Fn9478(m, aO)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if u(aR) <= u(aP) {
		w = af
		goto l
	}
	if aQ == 0 {
		w = af
		goto l
	}
	ah = ag + aR
	H = ag + aP
Q:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	ai = aO
	aS = aQ
R:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bD&255 == bE {
		aj = H
		goto S
	}
	aT = aS + -1
	if aT != 0 {
		ai = ai + 1
		aS = aT
		goto R
	}
	aU = H + 1
	if aU != ah {
		H = aU
		goto Q
	}
	aj = ah
S:
	if aj == ah {
		goto T
	}
	aV = aj - ag
U:
	w = aV
l:
	aW = *I(p.Add(a, v(u(c))+204))
	aX = w + 1
	aY = base.B2i32(aX == 0) | base.B2i32(aX == aW)
	if aY != 0 {
		goto V
	}
	ak = w
W:
	aZ = Z + ak + 1
	if u(aZ) <= 179 {
		n = ak
		Y = aJ
		Z = aZ
		aa = w
		aE = aY
		goto F
	}
E:
	*I(p.Add(a, u(l4))) = 1
	h = T
	goto a
A:
	aA = -1
	goto B
C:
	F = aB
	goto D
d:
	return 0
I:
	ab = n
	goto J
M:
	aH = ac + -32
	goto N
T:
	aV = -1
	goto U
V:
	ak = aW
	goto W
h:
	ao = 0
	goto w
b:
	if k == 0 {
		goto h
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if bJ == 64 {
		an = f
		L = g
		goto m
	}
	if u(g) < 4 {
		an = f
		L = g
		goto m
	}
	K = f
	al = g
X:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a9 = bK ^ 1077952576
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		o = K
		q = al
		goto c
	}
	bb = K + 4
	am = al + -4
	if 3 < u(am) {
		K = bb
		al = am
		goto X
	}
	an = bb
	L = am
m:
	if L == 0 {
		goto h
	}
	o = an
	q = L
	goto c
j:
	k = base.B2i32(d != a0)
	f = e
	g = d
	goto b
t:
	x = d + -1
	a1 = 0
	a2 = base.B2i32(x != a1)
	y = e + 1
	if y&3 == a1 {
		k = a2
		f = y
		g = x
		goto b
	}
	if x == 0 {
		k = a2
		f = y
		g = x
		goto b
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bG == 64 {
		o = y
		q = x
		goto c
	}
	z = d + -2
	a3 = 0
	a4 = base.B2i32(z != a3)
	A = e + 2
	if A&3 == a3 {
		k = a4
		f = A
		g = z
		goto b
	}
	if z == 0 {
		k = a4
		f = A
		g = z
		goto b
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if bH == 64 {
		o = A
		q = z
		goto c
	}
	C = d + -3
	a5 = 0
	a6 = base.B2i32(C != a5)
	a7 = 3
	D = e + a7
	if D&a7 == a5 {
		k = a6
		f = D
		g = C
		goto b
	}
	if C == 0 {
		k = a6
		f = D
		g = C
		goto b
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if bI == 64 {
		o = D
		q = C
		goto c
	}
	a8 = d + -4
	k = base.B2i32(a8 != 0)
	f = e + 4
	g = a8
	goto b
v:
	bd = bc + -1
	if bd != 0 {
		N = N + 1
		bc = bd
		goto u
	}
	goto h
Y:
	R = ap
	S = P
	goto e
r:
	if bh&1 == 0 {
		goto Z
	}
	if l2 == 0 {
		goto n
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	m.T0[bN].(func(*base.Module, i, i, i))(m, l2, 545311, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto d
	}
	bP = i(*B(p.Add(a, u(bi))))
	Q = bP
aa:
	if u((Q+-97)&255) < 26 {
		goto ab
	}
	ar = Q
ac:
	if ar&254 == 44 {
		goto ad
	}
	bj = ar
ae:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(bj)
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	m.T0[bR].(func(*base.Module, i, i, i))(m, l2, c+16, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
n:
	bk = r + 1
	if ap != bk {
		r = bk
		bh = 0
		goto q
	}
	goto Y
Z:
	if l2 == 0 {
		goto n
	}
	Q = aq
	goto aa
ab:
	ar = Q + -32
	goto ac
ad:
	bj = 95
	goto ae
}
func Fn60992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, d, c, s, Q, t, n, R, w, S, T, V, g, W, X, Y i
	var Z, x, aa, h, ab, ac, ad, ae, af, y, ag, o, q, e, ah, ai i
	var aj, ak, al, l, am, an, ao, ap, aq, ar, as, k, at, z, A, au i
	var av, aw, ax, ay, az, aA, aB, aC, C, aD, aE, aF, aG, D, aH, aI i
	var aJ, aK, f, E, F, aL, G, H, aM, aN, aO, aP, aQ, aR, aS, K i
	var aT, aU, r, aV, L, aW, N, O, aX, aY, aZ j
	_, _, _, _, _, _, _, _, _, _ = T, W, aq, at, av, ay, aA, aI, aP, aR
	P = m.G0
	d = P - 2288
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4)))
	if s == 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	t = s
	n = Q + 8
i:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if R == 2 {
		goto c
	}
	w = t + -1
	if w != 0 {
		t = w
		n = n + 68
		goto i
	}
h:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	if S&64 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l2
	T = Fn9414(m, 9336407, d+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	g = l0 + 182
	W = Fn52070(m, g, l2, 9359917, 886735, 38)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn52070(m, g, g, 9359917, 864237, 6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	h = Fn52174(m, Y, x, aa, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < h {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	Fn60820(m, l0, 1490915, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
l:
	K = -1
m:
	m.G0 = d + 2288
	return K
c:
	K = 0
	goto m
a:
	return 0
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	aT = j(*U(p.Add(a, v(u(c))+216)))
	ae = Fn60984(m, l0, h, ad, aT, 317484)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	aU = *J(p.Add(a, v(u(c))+216))
	*J(p.Add(a, v(u(l0))+48)) = aU
	y = *I(p.Add(a, v(u(c))+304))
	if y == 0 {
		goto n
	}
	ag = *I(p.Add(a, v(u(c))+412))
	o = y
	q = ag
	e = 0
	r = 0
o:
	ah = *I(p.Add(a, u(l1)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 152, 8)))
	if base.I32_wrap_i64(j(v(aV)>>(uint(r)%64)))&1 != 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d+240+e)), 0, 8))) = -1
	l = o
e:
	N = r + 1
	if v(N) < v(base.I64_extend_i32_u(l)) {
		o = l
		q = q + 68
		e = e + 8
		r = N
		goto o
	}
n:
	am = *I(p.Add(a, v(u(c))+464))
	an = Fn60877(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(c))+556))
	aq = Fn52113(m, am, an, ap, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = m.G0
	k = as - 16
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = 0
	O = 1000000000
	at = Fn9115(m, 0, O, k+8)
	a = m.M
	aX = *J(p.Add(a, v(u(k))+8))
	aY = base.I64_div_u_s(aX, O)
	m.G0 = k + 16
	*U(p.Add(a, v(u(c))+164)) = u(aY)
	base.MemoryCopy(m, d+24, c, i(216))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4))) = 0
	z = *I(p.Add(a, v(u(c))+576))
	A = *I(p.Add(a, v(u(c))+572))
	*J(p.Add(a, v(u(c))+572)) = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 336, 4)))
	av = Fn61078(m, l1, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(c))+556))
	ay = Fn52215(m, ax, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+556)) = -1
	aA = Fn52215(m, h, 16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(c))+456))
	if l3 != 0 {
		goto q
	}
	C = 0
r:
	aD = Fn60990(m, aC, 886735, 864237, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(c))+448))
	aG = *I(p.Add(a, v(u(c))+564))
	D = Fn52214(m, aF, aG, 16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+556)) = D
	if D < 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+336)) = 2
	aI = Fn61077(m, l1, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+576)) = z
	*I(p.Add(a, v(u(l1))+336)) = au
	*I(p.Add(a, v(u(c))+580)) = A + z
	*I(p.Add(a, v(u(c))+572)) = A
	base.MemoryCopy(m, c, d+24, i(216))
	*I(p.Add(a, v(u(l1))+300)) = 1025
	aK = *I(p.Add(a, v(u(l1))+4))
	aZ = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 8))) = aZ
	f = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 304, 4)))
	if E == 0 {
		goto f
	}
	F = E << 3
	if F == 0 {
		goto f
	}
	aL = *I(p.Add(a, v(u(f))+124))
	base.MemoryCopy(m, aL, d+240, F)
f:
	G = i(*B(p.Add(a, v(u(f))+21)))
	if G == 0 {
		goto g
	}
	H = G << 3
	if H == 0 {
		goto g
	}
	aM = *I(p.Add(a, v(u(f))+128))
	base.MemoryFill(m, aM, i(255), H)
g:
	aN = i(*B(p.Add(a, v(u(f))+200)))
	aO = aN & 223
	*B(p.Add(a, v(u(f))+200)) = b(aO)
	goto c
b:
	aR = Fn52175(m, g, 16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
d:
	aP = Fn52215(m, h, 16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
p:
	ai = *I(p.Add(a, v(u(c))+124))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(ai+e)), 0, 8)))
	if L == -1 {
		goto s
	}
	aW = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+240+e)), 0, 8))) = aW
	aj = Fn60993(m, l0, l1, q, L, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(c))+304))
	l = al
	goto e
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+240+e)), 0, 8))) = -1
	l = o
	goto e
q:
	C = 512
	goto r
}
func Fn61015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, V, t, W, w, X, Y, n, Z, aa, ab, ac, ad, e, f, ae i
	var x, af, ag, ah, ai, y, aj, ak, al, am, an, ao, ap, z, g, aq i
	var A, ar, h, o, as, C, at, q, D, au, av, E, aw, ax, ay, az i
	var aA, aB, aC, F, aD, aE, G, aF, r, H, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, J, j, aR, aS, aT, aU, aV, K, aW, L, aX i
	var k, s, aY, N, aZ, a0, a1, O, P, a2, Q, a3, a4, l, a5, a6 i
	var R, S, a7, a8, a9, ba, d, bb, bc, T, bd, be i
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, ag, at, aJ, aL, aU, aX, aZ, a0, a1, a2, a6
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	if V == 0 {
		goto d
	}
	t = 18400732
	W = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if W&15 != 0 {
		goto i
	}
	w = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if X == w {
		goto d
	}
i:
	Y = Fn9547(m, t, 0)
	a = m.M
d:
	n = 0
	Z = *I(p.Add(a, v(u(l0))+336))
	switch Z + 1 {
	case 0:
		goto j
	default:
	case 3:
		e = n
		goto b
	}
	aa = Fn61070(m, l0, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		e = n
		goto b
	}
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+496)), 0, 4)))
	e = ad
b:
	f = c + 704
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ae&15 != 0 {
		goto k
	}
	x = 0
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if af == x {
		goto l
	}
k:
	ag = Fn9547(m, f, 0)
	a = m.M
l:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 529, 1))))
	if ah&128 == 0 {
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	y = -1
	*I(p.Add(a, v(u(c))+576)) = ai + y
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	*I(p.Add(a, v(u(c))+580)) = aj + y
m:
	ak = i(*B(p.Add(a, v(u(l0))+296)))
	if ak&18 == 0 {
		g = e
		goto n
	}
	al = Fn52094(m, l0+368)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+296))
	*I(p.Add(a, v(u(l0))+296)) = an & -19
	ao = m.G1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+496)), 0, 4)))
	if al != 0 {
		goto o
	}
	z = e
p:
	g = z
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4)))
	A = aq + -1
	*I(p.Add(a, v(u(c))+568)) = A
	ar = *I(p.Add(a, v(u(l0))+364))
	if ar == 0 {
		goto q
	}
	h = *I(p.Add(a, v(u(l0))+360))
	o = *I(p.Add(a, v(u(l0))+356))
	if o == 0 {
		C = h
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = h
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18527624, 4)))
	C = as
r:
	if h == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = o
s:
	*I(p.Add(a, base.MemoryEA(m, 0, 18527624, 4))) = C
q:
	at = Fn9550(m, f)
	a = m.M
	q = *I(p.Add(a, v(u(l0))+184))
	if q != 0 {
		goto t
	}
	D = 0
u:
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 528, 4)))
	if av&1 != 0 {
		goto v
	}
	E = q
w:
	Fn9058(m, E)
	a = m.M
	if A != 0 {
		l = g
		goto e
	}
	aw = *I(p.Add(a, v(u(c))+556))
	if aw < 0 {
		j = g
		goto f
	}
	ax = *I(p.Add(a, v(u(c))+464))
	ay = Fn60877(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 1))))
	aB = m.G1
	aC = *I(p.Add(a, v(u(c))+556))
	if aA != 0 {
		goto x
	}
	F = 1
y:
	aD = Fn52113(m, ax, ay, aC, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = aB + 496
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aD != 0 {
		goto z
	}
	r = g
A:
	H = *I(p.Add(a, v(u(c))+556))
	if H < 0 {
		j = r
		goto f
	}
	aG = *I(p.Add(a, v(u(c))+564))
	if aG == 67108864 {
		goto g
	}
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 200, 1))))
	if aI&2 == 0 {
		goto g
	}
	aJ = Fn61096(m, H, c, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	aL = Fn61080(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(c))+556))
	aO = Fn52215(m, aN, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, u(G)))
	if aO != 0 {
		goto B
	}
	J = r
C:
	j = J
f:
	aR = *I(p.Add(a, v(u(c))+460))
	if aR == 0 {
		goto c
	}
	aS = i(*B(p.Add(a, v(u(c))+528)))
	if aS&4 == 0 {
		goto D
	}
	Fn61130(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	K = *I(p.Add(a, v(u(c))+468))
	if K == 0 {
		goto E
	}
	Fn9058(m, K)
	a = m.M
	aW = *I(p.Add(a, v(u(c))+472))
	Fn9058(m, aW)
	a = m.M
E:
	L = c + 604
	aX = Fn9546(m, 18400844)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	s = *I(p.Add(a, u(L)))
	if s == 0 {
		N = k
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = k
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4)))
	N = aY
F:
	if k == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = s
G:
	*I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4))) = N
	aZ = Fn9550(m, 18400844)
	a = m.M
	a0 = Fn9544(m, c+616)
	a = m.M
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = i(*B(p.Add(a, v(u(c))+18)))
	if O == 0 {
		goto H
	}
	P = 0
I:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	Q = P + 36
	if O*36 != Q {
		P = Q
		goto I
	}
H:
	a3 = *I(p.Add(a, u(l0)))
	Fn9058(m, a3)
	a = m.M
	if l1 == 0 {
		l = j
		goto e
	}
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(a4)
	l = j
e:
	a5 = *I(p.Add(a, v(u(l0))+364))
	if a5 == 0 {
		goto J
	}
	a6 = Fn9550(m, 18400732)
	a = m.M
J:
	R = *I(p.Add(a, v(u(l0))+144))
	if R == 0 {
		goto K
	}
	Fn9058(m, R)
	a = m.M
	*I(p.Add(a, v(u(l0))+144)) = 0
K:
	S = *I(p.Add(a, v(u(l0))+292))
	if S < 0 {
		d = l
		goto h
	}
	a7 = Fn52215(m, S, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		d = l
		goto h
	}
	a9 = m.G1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+496)), 0, 4)))
	d = ba
h:
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	if bc < bb {
		goto L
	}
	T = 0
	Fn61083(m, 4, l0, T, T, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
L:
	Fn9058(m, l0)
	a = m.M
	if d == 0 {
		goto M
	}
	be = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(be+496)), 0, 4))) = d
M:
	return d
j:
	*I(p.Add(a, v(u(l0))+336)) = 2
	e = n
	goto b
a:
	return 0
o:
	z = ap
	goto p
t:
	D = q + -24
	goto u
v:
	E = D
	goto w
x:
	F = 2
	goto y
z:
	r = aF
	goto A
B:
	J = aQ
	goto C
D:
	aU = Fn61033(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn61859(m *base.Module) {
	var f u
	a := m.M
	var E, F, af, s, ag, l, ah, G, ai, aj, ak, H, g, K, L, N i
	var t, n, al, O, am, an, ao, P, h, Q, R, w, o, ap, S, aq i
	var ar, T, k, V, W, x, q, as, X, at, au, Y, b, Z, aa, y i
	var r, av, ab, aw, ax, ac, c, ad, ae i
	var z, A, B, d, C, e, D j
	_, _, _, _, _ = ah, al, ap, as, av
	E = 0
	F = 1
	for {
		f++
		if f&4095 == 0 {
			base.SpinRelax()
		}
		af = *I(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 18543032, 4)))
		s = 0
		for {
			f++
			if f&4095 == 0 {
				base.SpinRelax()
			}
			ag = 0
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af+148+s<<2, i(0), 4)))))
			if l == ag {
			} else {
				ah = 68
				G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
				ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
				aj = 72
				ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
				H = ai + ak*aj
				if u(H) <= u(G) {
				} else {
					g = G
					for {
						z = 0
						*J(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 8))) = z
						*J(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 8))) = z
						*J(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 8))) = z
						*J(p.Add(a, base.MemoryEA(m, v(u(g+48)), 0, 8))) = -1
						K = g + 72
						if u(K) < u(H) {
							g = K
							continue
						}
						break
						break
					}
				}
			}
			L = s + 1
			if L != 1024 {
				s = L
				continue
			}
			break
			break
		}
		N = 1
		if F&N != 0 {
			E = N
			F = 0
			continue
		}
		break
		break
	}
	t = 0
	for {
		f++
		if f&4095 == 0 {
			base.SpinRelax()
		}
		n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t<<2, i(18543188), 4)))))
		if n == 0 {
		} else {
			al = 68
			O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
			am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
			an = 72
			ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
			P = am + ao*an
			if u(P) <= u(O) {
			} else {
				h = O
				for {
					A = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(h+40)), 0, 8))) = A
					*J(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 8))) = A
					*J(p.Add(a, base.MemoryEA(m, v(u(h+56)), 0, 8))) = A
					*J(p.Add(a, base.MemoryEA(m, v(u(h+48)), 0, 8))) = -1
					Q = h + 72
					if u(Q) < u(P) {
						h = Q
						continue
					}
					break
					break
				}
			}
		}
		R = t + 1
		if R != 1024 {
			t = R
			continue
		}
		break
		break
	}
	w = 0
	for {
		f++
		if f&4095 == 0 {
			base.SpinRelax()
		}
		o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w<<2, i(18547464), 4)))))
		if o == 0 {
		} else {
			ap = 68
			S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
			aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
			ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
			T = aq + ar<<6
			if u(T) <= u(S) {
			} else {
				k = S
				for {
					B = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(k+40)), 0, 8))) = B
					*J(p.Add(a, base.MemoryEA(m, v(u(k+32)), 0, 8))) = B
					*J(p.Add(a, base.MemoryEA(m, v(u(k+56)), 0, 8))) = B
					*J(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 8))) = -1
					V = k + 64
					if u(V) < u(T) {
						k = V
						continue
					}
					break
					break
				}
			}
		}
		W = w + 1
		if W != 256 {
			w = W
			continue
		}
		break
		break
	}
	x = 0
	for {
		f++
		if f&2047 == 0 {
			base.SpinRelax()
		}
		q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x<<2, i(18548668), 4)))))
		if q == 0 {
		} else {
			as = 68
			X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
			at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
			au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
			Y = at + au*704
			if u(Y) <= u(X) {
			} else {
				b = X
				for {
					d = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+560)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+552)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+576)), 0, 8))) = d
					C = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+568)), 0, 8))) = C
					*J(p.Add(a, base.MemoryEA(m, v(u(b+584)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+592)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+600)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+616)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+608)), 0, 8))) = C
					*J(p.Add(a, base.MemoryEA(m, v(u(b+624)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+632)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+640)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+656)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+648)), 0, 8))) = C
					*J(p.Add(a, base.MemoryEA(m, v(u(b+664)), 0, 8))) = d
					Z = b + 704
					if u(Z) < u(Y) {
						b = Z
						continue
					}
					break
					break
				}
			}
		}
		aa = x + 1
		if aa != 4096 {
			x = aa
			continue
		}
		break
		break
	}
	y = 0
	for {
		f++
		if f&2047 == 0 {
			base.SpinRelax()
		}
		r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y<<2, i(18569508), 4)))))
		if r == 0 {
		} else {
			av = 68
			ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
			aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
			ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
			ac = aw + ax*224
			if u(ac) <= u(ab) {
			} else {
				c = ab
				for {
					e = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = e
					D = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = D
					*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
					*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = e
					*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = D
					*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
					ad = c + 224
					if u(ad) < u(ac) {
						c = ad
						continue
					}
					break
					break
				}
			}
		}
		ae = y + 1
		if ae != 256 {
			y = ae
			continue
		}
		break
		break
	}
	return
}
func Fn63285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, h, k, l, d, n, f, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, g i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br j
	var bs, bt, bu, bv, bw, bx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, z, E, L, Q, U, Y, ac, ag, ak, ao, as, aw, aA, aE, aI
	_, _, _, _, _, _, _ = aM, aQ, aU, aY, a2, a6, ba
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = e
	c = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = h
f:
	switch f & 65535 {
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
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 19:
		goto z
	case 20:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	default:
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 0 {
		b = g
		c = c + 4
		goto d
	}
c:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto f
C:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	a8 = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 32, 4)))
	ba = m.T0[a9].(func(*base.Module, i, j, i) i)(m, b, bx, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
B:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	a4 = *I(p.Add(a, u(b)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 32, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, j, i) i)(m, b, bw, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto a
A:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	a0 = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, j, i) i)(m, b, bv, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
z:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	aW = *I(p.Add(a, u(b)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, j, i) i)(m, b, bu, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
y:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	aS = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	aU = m.T0[aT].(func(*base.Module, i, j, i) i)(m, b, bt, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto a
x:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	aO = *I(p.Add(a, u(b)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, j, i) i)(m, b, bs, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto a
w:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	aM = m.T0[aL].(func(*base.Module, i, j, i) i)(m, b, br, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto a
v:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	aG = *I(p.Add(a, u(b)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = m.T0[aH].(func(*base.Module, i, j, i) i)(m, b, bq, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
u:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	aC = *I(p.Add(a, u(b)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, j, i) i)(m, b, bp, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
t:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	ay = *I(p.Add(a, u(b)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, j, i) i)(m, b, bo, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
s:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	au = *I(p.Add(a, u(b)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, j, i) i)(m, b, bn, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
r:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	as = m.T0[ar].(func(*base.Module, i, j, i) i)(m, b, bm, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
q:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, j, i) i)(m, b, bl, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
p:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, b, bk, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
o:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, b, bj, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
n:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j, i) i)(m, b, bi, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
m:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, b, bh, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
l:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, j, i) i)(m, b, bg, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
k:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, b, bf, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
j:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	G = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, b, be, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, b, bd, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, b, bc, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, o, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return 0
}
func Fn63766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, ae, C, af, ag, ah, d, ai, E, aj, ak, G, e, H, g, al i
	var am, J, K, h, L, j, an, N, ao, O, P, l, Q, n, R, o i
	var S, q, T, r, ap, V, W, s, X, t, aq, ar, Y, w, Z, x i
	var as, aa, at, y, z, ab, A, au, av, aw, ax, ay, ac, az, ad, aA i
	var aB, aC i
	var aD f
	_, _, _, _, _ = ag, ak, aw, aB, aC
	c = l1 + 1140
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ae&15 != 0 {
		goto a
	}
	C = 0
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if af == C {
		goto b
	}
a:
	ag = Fn9547(m, c, 0)
	a = m.M
b:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	d = ah + 1140
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ai&15 != 0 {
		goto c
	}
	E = 0
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if aj == E {
		goto d
	}
c:
	ak = Fn9547(m, d, 0)
	a = m.M
d:
	G = l1 + 1516
	e = Fn9478(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = e
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+24, G, e)
e:
	H = l1 + 1710
	g = Fn9478(m, H)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4))) = g
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+220, H, g)
f:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7992, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))) = al
	am = i(*B(p.Add(a, v(u(l1))+1966)))
	if am != 0 {
		goto g
	}
	J = 1967
h:
	K = l1 + J
	h = Fn9478(m, K)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 4))) = h
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+484, K, h)
i:
	L = l1 + 8077
	j = Fn9478(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4))) = j
	if j == 0 {
		goto j
	}
	base.MemoryCopy(m, l0+584, L, j)
j:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9676, 1))))
	if an != 0 {
		goto k
	}
	N = 2
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4))) = N
	ao = i(*B(p.Add(a, v(u(l1))+3349)))
	if ao != 0 {
		goto m
	}
	O = 2
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4))) = O
	P = l1 + 3350
	l = Fn9478(m, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1364, 4))) = l
	if l == 0 {
		goto o
	}
	base.MemoryCopy(m, l0+852, P, l)
o:
	Q = l1 + 3862
	n = Fn9478(m, Q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4))) = n
	if n == 0 {
		goto p
	}
	base.MemoryCopy(m, l0+1368, Q, n)
p:
	R = l1 + 4374
	o = Fn9478(m, R)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2396, 4))) = o
	if o == 0 {
		goto q
	}
	base.MemoryCopy(m, l0+1884, R, o)
q:
	S = l1 + 4886
	q = Fn9478(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2912, 4))) = q
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, l0+2400, S, q)
r:
	T = l1 + 5398
	r = Fn9478(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3428, 4))) = r
	if r == 0 {
		goto s
	}
	base.MemoryCopy(m, l0+2916, T, r)
s:
	ap = i(*B(p.Add(a, v(u(l1))+v(k[23]))))
	if ap != 0 {
		goto t
	}
	V = 2
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3432, 4))) = V
	W = l1 + 6440
	s = Fn9478(m, W)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3948, 4))) = s
	if s == 0 {
		goto v
	}
	base.MemoryCopy(m, l0+3436, W, s)
v:
	X = l1 + 6952
	t = Fn9478(m, X)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4464, 4))) = t
	if t == 0 {
		goto w
	}
	base.MemoryCopy(m, l0+3952, X, t)
w:
	aq = *I(p.Add(a, v(u(l1))+v(k[24])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4468, 4))) = aq
	ar = *I(p.Add(a, v(u(l1))+v(k[25])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4472, 4))) = ar
	aD = *F(p.Add(a, v(u(l1))+v(k[26])))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 4480, 8))) = base.F64_promote_f32(aD)
	Y = l1 + 5910
	w = Fn9478(m, Y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5000, 4))) = w
	if w == 0 {
		goto x
	}
	base.MemoryCopy(m, l0+4488, Y, w)
x:
	Z = l1 + 7464
	x = Fn9478(m, Z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5516, 4))) = x
	if x == 0 {
		goto y
	}
	base.MemoryCopy(m, l0+5004, Z, x)
y:
	as = i(*B(p.Add(a, v(u(l1))+v(k[27]))))
	if as != 0 {
		goto z
	}
	aa = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5520, 4))) = aa
	at = i(*B(p.Add(a, v(u(l1))+v(k[28]))))
	if at != 0 {
		goto B
	}
	y = 9359917
C:
	z = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5716, 4))) = z
	if z == 0 {
		goto D
	}
	base.MemoryCopy(m, l0+5524, y, z)
D:
	ab = l1 + 8525
	A = Fn9478(m, ab)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4))) = A
	if A == 0 {
		goto E
	}
	base.MemoryCopy(m, l0+5720, ab, A)
E:
	au = *I(p.Add(a, v(u(l1))+v(k[29])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5824, 4))) = au
	av = i(*B(p.Add(a, v(u(l1))+v(k[30]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5828, 1))) = b(av)
	aw = Fn9696(m, l0+5832, l1+6428)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto F
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9677, 1))))
	if ay != 0 {
		goto G
	}
	ac = 2
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4))) = ac
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10272, 1))))
	if az != 0 {
		goto I
	}
	ad = 2
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5848, 4))) = ad
	aA = *I(p.Add(a, v(u(l1))+v(k[31])))
	aB = Fn9550(m, aA+1140)
	a = m.M
	aC = Fn9550(m, c)
	a = m.M
	return
g:
	J = 2097
	goto h
k:
	N = 1
	goto l
m:
	O = 1
	goto n
t:
	V = 1
	goto u
z:
	aa = 1
	goto A
B:
	y = l1 + 8333
	goto C
F:
	return
G:
	ac = 1
	goto H
I:
	ad = 1
	goto J
}
func Fn64006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, N, O, l, P, w, Q, R, S, d, C, T, U, V, n, W i
	var x, X, Y, Z, e, D, aa, ab, ac, o, ad, y, ae, af, ag, f i
	var E, F, ah, ai, aj, q, ak, z, al, am, an, c, G, r, K, g i
	var s, t, A, L j
	k = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		g = 0
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = g
	return 0
f:
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = *I(p.Add(a, v(u(q))+4))
	if u(ak-z) < 720 {
		goto g
	}
	*I(p.Add(a, v(u(q))+4)) = z + 720
	c = z
h:
	G = 0
	if c == G {
		g = G
		goto a
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = r
	L = 0
	*J(p.Add(a, v(u(c))+24)) = L
	*I(p.Add(a, v(u(c))+12)) = r
	*J(p.Add(a, v(u(c))+4)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4))) = r
	*I(p.Add(a, v(u(c))+40)) = 837007
	*I(p.Add(a, u(c))) = 11571264
	K = 1
	*H(p.Add(a, v(u(c))+48)) = h(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 4))) = r
	*B(p.Add(a, v(u(c))+708)) = b(K)
	*I(p.Add(a, v(u(c))+700)) = 770907
	*I(p.Add(a, v(u(c))+36)) = 11562288
	*I(p.Add(a, v(u(c))+696)) = 11571432
	*I(p.Add(a, v(u(c))+20)) = c + 696
	*I(p.Add(a, v(u(c))+16)) = c + 36
	g = c
	goto a
e:
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	y = *I(p.Add(a, v(u(o))+4))
	if u(ad-y) < 56 {
		goto i
	}
	*I(p.Add(a, v(u(o))+4)) = y + 56
	f = y
j:
	E = 0
	if f == E {
		g = E
		goto a
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 8))) = A
	F = 0
	*I(p.Add(a, v(u(f))+12)) = F
	*J(p.Add(a, v(u(f))+4)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4))) = F
	ah = 1
	*B(p.Add(a, v(u(f))+48)) = b(ah)
	*I(p.Add(a, v(u(f))+40)) = 964982
	*I(p.Add(a, u(f))) = 11571188
	*I(p.Add(a, v(u(f))+36)) = 11571380
	*I(p.Add(a, v(u(f))+16)) = f + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 8))) = A
	g = f
	goto a
d:
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	x = *I(p.Add(a, v(u(n))+4))
	if u(W-x) < 64 {
		goto k
	}
	*I(p.Add(a, v(u(n))+4)) = x + 64
	e = x
l:
	D = 0
	if e == D {
		g = D
		goto a
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = t
	*I(p.Add(a, v(u(e))+12)) = 0
	*J(p.Add(a, v(u(e))+4)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = t
	aa = 1
	*B(p.Add(a, v(u(e))+52)) = b(aa)
	*I(p.Add(a, v(u(e))+44)) = 967186
	*I(p.Add(a, u(e))) = 11571112
	*I(p.Add(a, v(u(e))+40)) = 11549156
	*I(p.Add(a, v(u(e))+16)) = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = t
	g = e
	goto a
c:
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	w = *I(p.Add(a, v(u(l))+4))
	if u(P-w) < 64 {
		goto m
	}
	*I(p.Add(a, v(u(l))+4)) = w + 64
	d = w
n:
	C = 0
	if d == C {
		g = C
		goto a
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = s
	*I(p.Add(a, v(u(d))+12)) = 0
	*J(p.Add(a, v(u(d))+4)) = s
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 1))) = b(T)
	*I(p.Add(a, v(u(d))+44)) = 860351
	*I(p.Add(a, u(d))) = 11570988
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = s
	*I(p.Add(a, v(u(d))+40)) = 11559060
	*I(p.Add(a, v(u(d))+16)) = d + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = s
	g = d
	goto a
m:
	Q = Fn52150(m, l, 64)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		d = Q
		goto n
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
k:
	X = Fn52150(m, n, 64)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		e = X
		goto l
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = Fn52150(m, o, 56)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		f = ae
		goto j
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = Fn52150(m, q, 720)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		c = al
		goto h
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, h, k, l, d, n, f, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, g i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br j
	var bs, bt, bu, bv, bw, bx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, z, E, L, Q, U, Y, ac, ag, ak, ao, as, aw, aA, aE, aI
	_, _, _, _, _, _, _ = aM, aQ, aU, aY, a2, a6, ba
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = e
	c = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = h
f:
	switch f & 65535 {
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
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 19:
		goto z
	case 20:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	default:
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 0 {
		b = g
		c = c + 4
		goto d
	}
c:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto f
C:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	a8 = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 32, 4)))
	ba = m.T0[a9].(func(*base.Module, i, j, i) i)(m, b, bx, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
B:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	a4 = *I(p.Add(a, u(b)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 32, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, j, i) i)(m, b, bw, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto a
A:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	a0 = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, j, i) i)(m, b, bv, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
z:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	aW = *I(p.Add(a, u(b)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, j, i) i)(m, b, bu, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
y:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	aS = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	aU = m.T0[aT].(func(*base.Module, i, j, i) i)(m, b, bt, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto a
x:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	aO = *I(p.Add(a, u(b)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, j, i) i)(m, b, bs, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto a
w:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	aM = m.T0[aL].(func(*base.Module, i, j, i) i)(m, b, br, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto a
v:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	aG = *I(p.Add(a, u(b)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = m.T0[aH].(func(*base.Module, i, j, i) i)(m, b, bq, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
u:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	aC = *I(p.Add(a, u(b)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, j, i) i)(m, b, bp, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
t:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	ay = *I(p.Add(a, u(b)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, j, i) i)(m, b, bo, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
s:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	au = *I(p.Add(a, u(b)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, j, i) i)(m, b, bn, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
r:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	as = m.T0[ar].(func(*base.Module, i, j, i) i)(m, b, bm, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
q:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, j, i) i)(m, b, bl, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
p:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, b, bk, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
o:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, b, bj, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
n:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j, i) i)(m, b, bi, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
m:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, b, bh, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
l:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, j, i) i)(m, b, bg, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
k:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, b, bf, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
j:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	G = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, b, be, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, b, bd, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, b, bc, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, o, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return 0
}
func Fn65355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aF, Y, aG, aH, q, g, G, h, Z, j, z, aa, ab, ac, k, aI i
	var aJ, r, aK, ad, ae, H, J, K, af, ag, ah, ai, aj, L, ak, aL i
	var aM, al, s, l, n, am, an, t, w, A, x, C, y, e, aN, aO i
	var aP, aQ, aR, aS, aT, aU, ao, N, aV, aW, O, P, ap, aq, ar, d i
	var o, D, aX, aY, aZ, a0, a1, a2, a3, a4, as, at, au, Q, a5, f i
	var R, a6, a7, E, a8, a9, ba, bb, bc, bd, be, bf, bg, av, S, b i
	var aw, T, U, V, ax, ay, az, aA, aB, W, bh, bi, bj, bk, bl, F i
	var aC, bm, bn, bo, bp, bq, br, bs, bt, bu, aD, aE, X, c i
	aF = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 23988280, 4)))
	if Y == aF {
		goto k
	}
	aG = m.T0[Y].(func(*base.Module, i) i)(m, l8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto c
	}
k:
	q = l1
	g = l3
	G = -1
l:
	if g == l4 {
		X = q
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	Z = base.B2i32(l6 == h)
	if l7 == h {
		t = q
		w = g
		A = h
		x = G
		C = Z
		goto e
	}
	if l6 == h {
		t = q
		w = g
		A = h
		x = G
		C = Z
		goto e
	}
	j = q
	z = g
	aa = h
m:
	ab = z + 1
	if ab == l4 {
		goto n
	}
	ac = ab
o:
	if l5 == aa {
		goto p
	}
	k = z
q:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	r = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, l0, k, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if r == 0 {
		goto r
	}
	ad = 1
	ae = j + r
	if u(l2) < u(ae) {
		c = ad
		goto b
	}
	H = 0
	if r == H {
		L = H
		goto g
	}
	J = j
	K = k
	af = r
s:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ag != ah {
		goto t
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		J = J + ai
		K = K + ai
		af = aj
		goto s
	}
	L = H
g:
	if L != 0 {
		c = ad
		goto b
	}
	s = ae
	l = k + r
u:
	if l == l4 {
		X = s
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	am = base.B2i32(l6 == n)
	an = 1
	if l7 == n {
		t = s
		w = l
		A = n
		x = an
		C = am
		goto e
	}
	if l6 != n {
		j = s
		z = l
		aa = n
		goto m
	}
	t = s
	w = l
	A = n
	x = an
	C = am
e:
	if C == 0 {
		O = t
		P = w
		ap = A
		goto v
	}
	y = t
	e = w + 1
w:
	if y == l2 {
		c = x
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, l0, y, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto x
	}
	ao = 1
y:
	N = y + ao
	if u(l4) <= u(e) {
		goto z
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l6 == aV {
		y = N
		e = e + 1
		goto w
	}
z:
	if e == l4 {
		X = N
		goto d
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	O = N
	P = e
	ap = aW
v:
	if l7 != ap&255 {
		q = O
		g = P
		G = x
		goto l
	}
	aq = 0
	ar = P + 1
	if ar == l4 {
		c = aq
		goto b
	}
	d = O
	o = ar
A:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if l7 == D {
		at = d
		goto B
	}
	if l6 != D {
		goto C
	}
	if d == l2 {
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i) i)(m, l0, d, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto D
	}
	as = 1
E:
	at = d + as
B:
	au = o + 1
	if au == l4 {
		c = aq
		goto b
	}
	d = at
	o = au
	goto A
c:
	return -1
a:
	return 0
b:
	return c
d:
	c = base.B2i32(X != l2)
	goto b
r:
	ak = 1
	if j == l2 {
		c = ak
		goto b
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if aL != aM {
		c = ak
		goto b
	}
	al = 1
	s = j + al
	l = k + al
	goto u
n:
	ac = z
	goto o
p:
	k = ac
	goto q
t:
	L = ag - ah
	goto g
x:
	aR = *I(p.Add(a, v(u(l0))+108))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i) i)(m, l0, y, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ao = aT
	goto y
C:
	if d == l2 {
		goto c
	}
	if l5 != D {
		f = o
		R = D
		goto h
	}
	Q = o + 1
	if Q == l4 {
		f = o
		R = l5
		goto h
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	f = Q
	R = a5
h:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	E = m.T0[a7].(func(*base.Module, i, i, i) i)(m, l0, f, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+108))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i, i) i)(m, l0, f, l4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		av = 1
		goto F
	}
	bd = *I(p.Add(a, v(u(l0))+108))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	bf = m.T0[be].(func(*base.Module, i, i, i) i)(m, l0, f, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = bf
F:
	S = d
G:
	if u(l2) <= u(S) {
		goto c
	}
	b = S
H:
	if E == 0 {
		goto I
	}
	aw = b + E
	if u(l2) < u(aw) {
		goto f
	}
	T = 0
	if E == T {
		W = T
		goto i
	}
	U = b
	V = f
	ax = E
J:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if ay != az {
		goto K
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		U = U + aA
		V = V + aA
		ax = aB
		goto J
	}
	W = T
i:
	if W == 0 {
		F = aw
		goto j
	}
f:
	bn = *I(p.Add(a, v(u(l0))+108))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i) i)(m, l0, b, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto L
	}
	aD = 1
M:
	aE = b + aD
	if u(l2) <= u(aE) {
		goto c
	}
	b = aE
	goto H
D:
	a1 = *I(p.Add(a, v(u(l0))+108))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, l0, d, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	as = a3
	goto E
j:
	aC = Fn65355(m, l0, F, l2, f+av, l4, l5, l6, l7, l8+1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aC < 1 {
		c = aC
		goto b
	}
	if F == l2 {
		goto c
	}
	S = F
	goto G
I:
	bh = *I(p.Add(a, v(u(l0))+108))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i, i) i)(m, l0, b, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto f
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if R != bl {
		goto f
	}
	F = b + 1
	goto j
K:
	W = ay - az
	goto i
L:
	br = *I(p.Add(a, v(u(l0))+108))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i) i)(m, l0, b, l2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = bt
	goto M
}
func Fn65846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, aj, ak, al, am, V, bk, an, ao, bl, W, X, ap, bm, aq i
	var ar, L, Y, bn, as, bo, d, at, g, au, av, bp, aw, ax, ay, az i
	var aA, h, N, k, Z, bq, br, aB, aC, O, aD, aa, aE, aF, aG, l i
	var D, bs, bt, aH, n, ab, bu, bv, aI, o, q, P, aJ, e, r, bw i
	var bx, aK, aL, ac, aM, ad, by, aN, aO, aP, aQ, bz, c, bA, ae, E i
	var Q, af, bB, F, aR, R, aS, aT, aU, s, aV, aW, aX, aY, aZ, G i
	var t, bC, bD, a0, ag, w, bE, bF, a1, f, S, a2, a3, a4, a5, a6 i
	var x, a7, a8, a9, ba, bb, K, y, bG, bH, bc, ah, z, bI, bJ, bd i
	var ai, be, T, A, bf, bg, U, bh i
	var bi, bK, bL, bj j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - C
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	ak = i(1) << (uint(aj) % 32)
	al = b - ak
	if u(b) < u(al) {
		goto l
	}
	am = al
m:
	V = *I(p.Add(a, v(u(l0))+16))
	bk = *I(p.Add(a, v(u(l0))+184))
	an = i(1) << (uint(bk) % 32)
	if u(an) < u(b-V) {
		goto n
	}
	ao = V
o:
	bl = *I(p.Add(a, v(u(l0))+24))
	if bl != 0 {
		goto p
	}
	W = ao
q:
	X = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(X) {
		goto r
	}
	ap = b
s:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aq = i(1) << (uint(bm) % 32)
	ar = *I(p.Add(a, v(u(l0))+12))
	L = C + ar
	Y = -1
	bn = *I(p.Add(a, v(u(l0))+192))
	bi = base.I64_extend_i32_u(64 - bn)
	as = *I(p.Add(a, v(u(l0))+92))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	d = *I(p.Add(a, v(u(l0))+180))
	at = *I(p.Add(a, v(u(l0))+100))
	g = X
t:
	if ap == g {
		goto u
	}
	au = 2
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(C+g)), 0, 8)))
	av = as + base.I32_wrap_i64(j(v(bK*-3523014627271114752)>>(uint(bi)%64)))<<(uint(au)%32)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at+g&i(j(Y<<(uint(aj)%32))^j(Y))<<(uint(au)%32))), 0, 4))) = bp
	*I(p.Add(a, u(av))) = g
	if bo == 0 {
		g = g + 1
		goto t
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = b
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	bj = bL * -3523014627271114752
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(as+base.I32_wrap_i64(j(v(bj)>>(uint(bi)%64)))<<2)), 0, 4)))
	if u(aw) < u(W) {
		e = 3
		r = aq
		goto a
	}
	ax = -3
	ay = 4
	az = 3
	aA = l2 + ax
	h = az
	N = aq
	k = aw
v:
	Z = C + k
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Z+h+-3)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ax+h)), 0, 4)))
	if bq != br {
		q = h
		goto c
	}
	if u(l1) < u(aA) {
		goto w
	}
	l = l1
	D = Z
x:
	if u(l2+-1) <= u(l) {
		n = l
		ab = D
		goto d
	}
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if bs != bt {
		n = l
		ab = D
		goto d
	}
	aH = 2
	n = l + aH
	ab = D + aH
d:
	if u(l2) <= u(n) {
		aI = n
		goto y
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aI = n + base.B2i32(bu == bv)
y:
	o = aI - l1
e:
	if u(o) <= u(h) {
		q = h
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + az - k
	if l1+o != l2 {
		q = o
		goto c
	}
	e = o
	r = N
a:
	if r == 0 {
		U = e
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bw+base.I32_wrap_i64(j(v(bj)>>(uint(base.I64_extend_i32_u(64-bx))%64)))<<2)), 0, 4)))
	aL = *I(p.Add(a, v(u(d))+12))
	if u(aK) < u(aL) {
		U = e
		goto b
	}
	ac = *I(p.Add(a, u(d)))
	aM = *I(p.Add(a, v(u(d))+4))
	ad = ac - aM
	by = *I(p.Add(a, v(u(d))+188))
	aN = i(1) << (uint(by) % 32)
	aO = ad - aN
	if u(ad) < u(aO) {
		goto z
	}
	aP = aO
A:
	aQ = -1
	bz = *I(p.Add(a, v(u(d))+100))
	c = l1 + 4
	bA = *I(p.Add(a, u(l1)))
	ae = r + aQ
	E = aK
	Q = e
B:
	af = aM + E
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bB != bA {
		A = Q
		goto f
	}
	F = af + 4
	aR = c + (ac - F)
	if u(aR) < u(l2) {
		goto C
	}
	R = l2
D:
	aS = R + -3
	if u(aS) <= u(c) {
		G = F
		t = c
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aT != aU {
		goto E
	}
	bh = 8
	s = 0
F:
	aV = l1 + bh + s
	if u(aS) <= u(aV) {
		goto G
	}
	aW = s + 4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(af+bh+s)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if aX == aY {
		s = aW
		goto F
	}
	f = i(u(base.I32_ctz(aY^aX))>>3) + aW
h:
	if F+f != ac {
		be = f
		goto H
	}
	S = c + f
	a2 = l2 + -3
	if u(S) < u(a2) {
		goto I
	}
	K = L
	y = S
J:
	if u(l2+-1) <= u(y) {
		ah = K
		z = y
		goto i
	}
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if bG != bH {
		ah = K
		z = y
		goto i
	}
	bc = 2
	ah = K + bc
	z = y + bc
i:
	if u(l2) <= u(z) {
		bd = z
		goto K
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bd = z + base.B2i32(bI == bJ)
K:
	ai = bd - S
j:
	be = ai + f
H:
	T = be + 4
	if u(T) <= u(Q) {
		A = Q
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + ad + 3 - (ar + E)
	if l1+T == l2 {
		bg = T
		goto L
	}
	A = T
f:
	if u(E) <= u(aP) {
		U = A
		goto b
	}
	if ae == 0 {
		U = A
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bz+E&i(j(aN)+j(aQ))<<2)), 0, 4)))
	if u(aL) <= u(bf) {
		ae = ae + -1
		E = bf
		Q = A
		goto B
	}
	bg = A
L:
	return bg
l:
	am = 0
	goto m
n:
	ao = b - an
	goto o
p:
	W = V
	goto q
r:
	ap = X
	goto s
M:
	e = q
	r = P
	goto a
c:
	if u(k) <= u(am) {
		e = q
		r = N
		goto a
	}
	P = N + -1
	if P == 0 {
		e = q
		r = P
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(at+k&i(j(ak)+j(Y))<<2)), 0, 4)))
	if u(W) <= u(aJ) {
		h = q
		N = P
		k = aJ
		goto v
	}
	goto M
w:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aC = *I(p.Add(a, u(l1)))
	if aB != aC {
		goto N
	}
	O = 0
O:
	aD = C + ay + k + O
	aa = l1 + ay + O
	if u(aA) <= u(aa) {
		l = aa
		D = aD
		goto x
	}
	aE = O + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aF == aG {
		O = aE
		goto O
	}
	o = i(u(base.I32_ctz(aG^aF))>>3) + aE
	goto e
N:
	o = i(u(base.I32_ctz(aC^aB)) >> 3)
	goto e
b:
	return U
z:
	aP = 0
	goto A
E:
	f = i(u(base.I32_ctz(aU^aT)) >> 3)
	goto h
g:
	if u(R+-1) <= u(t) {
		ag = G
		w = t
		goto k
	}
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if bC != bD {
		ag = G
		w = t
		goto k
	}
	a0 = 2
	ag = G + a0
	w = t + a0
k:
	if u(R) <= u(w) {
		a1 = w
		goto P
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	a1 = w + base.B2i32(bE == bF)
P:
	f = a1 - c
	goto h
C:
	R = aR
	goto D
G:
	aZ = 4
	G = F + s + aZ
	t = c + s + aZ
	goto g
Q:
	ai = i(u(base.I32_ctz(a4^a3)) >> 3)
	goto j
I:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a3 != a4 {
		goto Q
	}
	a5 = 4
	a6 = c + f
	x = 0
R:
	a7 = a6 + a5 + x
	if u(a2) <= u(a7) {
		goto S
	}
	a8 = x + 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(L+a5+x)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a9 == ba {
		x = a8
		goto R
	}
	ai = i(u(base.I32_ctz(ba^a9))>>3) + a8
	goto j
S:
	bb = 4
	K = L + x + bb
	y = a6 + x + bb
	goto J
}
func Fn65847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, aj, ak, al, am, V, bk, an, ao, bl, W, X, ap, bm, aq i
	var ar, L, Y, bn, as, bo, d, at, g, au, av, bp, aw, ax, ay, az i
	var aA, h, N, k, Z, bq, br, aB, aC, O, aD, aa, aE, aF, aG, l i
	var D, bs, bt, aH, n, ab, bu, bv, aI, o, q, P, aJ, e, r, bw i
	var bx, aK, aL, ac, aM, ad, by, aN, aO, aP, aQ, bz, c, bA, ae, E i
	var Q, af, bB, F, aR, R, aS, aT, aU, s, aV, aW, aX, aY, aZ, G i
	var t, bC, bD, a0, ag, w, bE, bF, a1, f, S, a2, a3, a4, a5, a6 i
	var x, a7, a8, a9, ba, bb, K, y, bG, bH, bc, ah, z, bI, bJ, bd i
	var ai, be, T, A, bf, bg, U, bh i
	var bi, bK, bL, bj j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - C
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	ak = i(1) << (uint(aj) % 32)
	al = b - ak
	if u(b) < u(al) {
		goto l
	}
	am = al
m:
	V = *I(p.Add(a, v(u(l0))+16))
	bk = *I(p.Add(a, v(u(l0))+184))
	an = i(1) << (uint(bk) % 32)
	if u(an) < u(b-V) {
		goto n
	}
	ao = V
o:
	bl = *I(p.Add(a, v(u(l0))+24))
	if bl != 0 {
		goto p
	}
	W = ao
q:
	X = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(X) {
		goto r
	}
	ap = b
s:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aq = i(1) << (uint(bm) % 32)
	ar = *I(p.Add(a, v(u(l0))+12))
	L = C + ar
	Y = -1
	bn = *I(p.Add(a, v(u(l0))+192))
	bi = base.I64_extend_i32_u(64 - bn)
	as = *I(p.Add(a, v(u(l0))+92))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	d = *I(p.Add(a, v(u(l0))+180))
	at = *I(p.Add(a, v(u(l0))+100))
	g = X
t:
	if ap == g {
		goto u
	}
	au = 2
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(C+g)), 0, 8)))
	av = as + base.I32_wrap_i64(j(v(bK*-3523014627193847808)>>(uint(bi)%64)))<<(uint(au)%32)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at+g&i(j(Y<<(uint(aj)%32))^j(Y))<<(uint(au)%32))), 0, 4))) = bp
	*I(p.Add(a, u(av))) = g
	if bo == 0 {
		g = g + 1
		goto t
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = b
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	bj = bL * -3523014627193847808
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(as+base.I32_wrap_i64(j(v(bj)>>(uint(bi)%64)))<<2)), 0, 4)))
	if u(aw) < u(W) {
		e = 3
		r = aq
		goto a
	}
	ax = -3
	ay = 4
	az = 3
	aA = l2 + ax
	h = az
	N = aq
	k = aw
v:
	Z = C + k
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Z+h+-3)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ax+h)), 0, 4)))
	if bq != br {
		q = h
		goto c
	}
	if u(l1) < u(aA) {
		goto w
	}
	l = l1
	D = Z
x:
	if u(l2+-1) <= u(l) {
		n = l
		ab = D
		goto d
	}
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if bs != bt {
		n = l
		ab = D
		goto d
	}
	aH = 2
	n = l + aH
	ab = D + aH
d:
	if u(l2) <= u(n) {
		aI = n
		goto y
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aI = n + base.B2i32(bu == bv)
y:
	o = aI - l1
e:
	if u(o) <= u(h) {
		q = h
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + az - k
	if l1+o != l2 {
		q = o
		goto c
	}
	e = o
	r = N
a:
	if r == 0 {
		U = e
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bw+base.I32_wrap_i64(j(v(bj)>>(uint(base.I64_extend_i32_u(64-bx))%64)))<<2)), 0, 4)))
	aL = *I(p.Add(a, v(u(d))+12))
	if u(aK) < u(aL) {
		U = e
		goto b
	}
	ac = *I(p.Add(a, u(d)))
	aM = *I(p.Add(a, v(u(d))+4))
	ad = ac - aM
	by = *I(p.Add(a, v(u(d))+188))
	aN = i(1) << (uint(by) % 32)
	aO = ad - aN
	if u(ad) < u(aO) {
		goto z
	}
	aP = aO
A:
	aQ = -1
	bz = *I(p.Add(a, v(u(d))+100))
	c = l1 + 4
	bA = *I(p.Add(a, u(l1)))
	ae = r + aQ
	E = aK
	Q = e
B:
	af = aM + E
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bB != bA {
		A = Q
		goto f
	}
	F = af + 4
	aR = c + (ac - F)
	if u(aR) < u(l2) {
		goto C
	}
	R = l2
D:
	aS = R + -3
	if u(aS) <= u(c) {
		G = F
		t = c
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aT != aU {
		goto E
	}
	bh = 8
	s = 0
F:
	aV = l1 + bh + s
	if u(aS) <= u(aV) {
		goto G
	}
	aW = s + 4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(af+bh+s)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if aX == aY {
		s = aW
		goto F
	}
	f = i(u(base.I32_ctz(aY^aX))>>3) + aW
h:
	if F+f != ac {
		be = f
		goto H
	}
	S = c + f
	a2 = l2 + -3
	if u(S) < u(a2) {
		goto I
	}
	K = L
	y = S
J:
	if u(l2+-1) <= u(y) {
		ah = K
		z = y
		goto i
	}
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if bG != bH {
		ah = K
		z = y
		goto i
	}
	bc = 2
	ah = K + bc
	z = y + bc
i:
	if u(l2) <= u(z) {
		bd = z
		goto K
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bd = z + base.B2i32(bI == bJ)
K:
	ai = bd - S
j:
	be = ai + f
H:
	T = be + 4
	if u(T) <= u(Q) {
		A = Q
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + ad + 3 - (ar + E)
	if l1+T == l2 {
		bg = T
		goto L
	}
	A = T
f:
	if u(E) <= u(aP) {
		U = A
		goto b
	}
	if ae == 0 {
		U = A
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bz+E&i(j(aN)+j(aQ))<<2)), 0, 4)))
	if u(aL) <= u(bf) {
		ae = ae + -1
		E = bf
		Q = A
		goto B
	}
	bg = A
L:
	return bg
l:
	am = 0
	goto m
n:
	ao = b - an
	goto o
p:
	W = V
	goto q
r:
	ap = X
	goto s
M:
	e = q
	r = P
	goto a
c:
	if u(k) <= u(am) {
		e = q
		r = N
		goto a
	}
	P = N + -1
	if P == 0 {
		e = q
		r = P
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(at+k&i(j(ak)+j(Y))<<2)), 0, 4)))
	if u(W) <= u(aJ) {
		h = q
		N = P
		k = aJ
		goto v
	}
	goto M
w:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aC = *I(p.Add(a, u(l1)))
	if aB != aC {
		goto N
	}
	O = 0
O:
	aD = C + ay + k + O
	aa = l1 + ay + O
	if u(aA) <= u(aa) {
		l = aa
		D = aD
		goto x
	}
	aE = O + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aF == aG {
		O = aE
		goto O
	}
	o = i(u(base.I32_ctz(aG^aF))>>3) + aE
	goto e
N:
	o = i(u(base.I32_ctz(aC^aB)) >> 3)
	goto e
b:
	return U
z:
	aP = 0
	goto A
E:
	f = i(u(base.I32_ctz(aU^aT)) >> 3)
	goto h
g:
	if u(R+-1) <= u(t) {
		ag = G
		w = t
		goto k
	}
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if bC != bD {
		ag = G
		w = t
		goto k
	}
	a0 = 2
	ag = G + a0
	w = t + a0
k:
	if u(R) <= u(w) {
		a1 = w
		goto P
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	a1 = w + base.B2i32(bE == bF)
P:
	f = a1 - c
	goto h
C:
	R = aR
	goto D
G:
	aZ = 4
	G = F + s + aZ
	t = c + s + aZ
	goto g
Q:
	ai = i(u(base.I32_ctz(a4^a3)) >> 3)
	goto j
I:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a3 != a4 {
		goto Q
	}
	a5 = 4
	a6 = c + f
	x = 0
R:
	a7 = a6 + a5 + x
	if u(a2) <= u(a7) {
		goto S
	}
	a8 = x + 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(L+a5+x)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a9 == ba {
		x = a8
		goto R
	}
	ai = i(u(base.I32_ctz(ba^a9))>>3) + a8
	goto j
S:
	bb = 4
	K = L + x + bb
	y = a6 + x + bb
	goto J
}
func Fn65939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bQ, d, l, bR, b, bS, Z, aa, bT, e, n, bU, bV, ab, o, bW i
	var ac, ad, ae, af, ag, bX, q, r, ah, bY, ai, s, bZ, aj, ak, al i
	var am, an, b0, t, w, ao, b1, ap, x, b2, aq, ar, as, at, au, b3 i
	var y, z, av, b4, aw, A, b5, ax, f, C, D, ay, E, b6, az, b7 i
	var aA, aB, aC, F, G, b8, J, K, aD, aE, aF, aG, b9, aH, L, aI i
	var aJ, aK, aL, aM, aN, ca, cb, N, aO, aP, cc, aQ, aR, aS, O, cd i
	var P, aT, aU, g, aV, aW, ce, aX, aY, aZ, a0, a1, a2, a3, Q, cf i
	var R, a4, a5, h, a6, a7, cg, a8, a9, ba, bb, bc, bd, be, S, ch i
	var T, bf, bg, j, bh, bi, ci, bj, bk, bl, bm, bn, bo, bp, U, cj i
	var V, bq, br, k, bs, bt, ck, bu, bv, bw, bx, by, cl, cm, bz, bA i
	var bB, bC, bD, cn, bE, bF, W, bG, c, co, bH, bI, bJ, cp, bK, bL i
	var X, Y, cq, bM, cr, bN, bO, bP i
	bQ = m.G0
	d = bQ - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	bR = *I(p.Add(a, v(u(l0))+28))
	if bR != 0 {
		goto c
	}
	if 8 < u(l2) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
d:
	b = *I(p.Add(a, v(u(l0))+60))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1028, 4)))
	if bS != 2 {
		goto e
	}
	Z = 0
	*I(p.Add(a, v(u(l0))+56)) = Z
	if l == 2 {
		goto f
	}
	aa = 0
	*I(p.Add(a, v(u(l0))+24)) = aa
	bT = *I(p.Add(a, u(l0)))
	e = Z
	n = aa
g:
	bU = i(*B(p.Add(a, v(u(b))+1)))
	if u(bU) < u(n) {
		goto a
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(b+e+4)), 0, 4)))
	ab = bV & 255
	if ab == 0 {
		goto a
	}
	o = i(1) << (uint(11-ab) % 32)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(bT+e)), 0, 4))) = o
	bW = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = bW + o
	ac = n + 1
	if ac != 256 {
		e = e + 4
		n = ac
		goto g
	}
f:
	ad = 0
	*I(p.Add(a, v(u(l0))+28)) = ad
	ae = 1
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 3256, 2))))
	if af != 0 {
		goto i
	}
	ag = ae
j:
	bX = *I(p.Add(a, v(u(l0))+4))
	q = ad
	r = ag<<2 + b + 3264
k:
	ah = 1
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ai = bY + 65535
	if u(ai) < 65536 {
		goto l
	}
	s = ah << (uint(10-i(u(ai)>>16)) % 32)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(bX+q)), 0, 4))) = s
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = s + bZ
	aj = q + 4
	if aj != 144 {
		q = aj
		r = r + 8
		goto k
	}
	ak = 0
	*I(p.Add(a, v(u(l0))+32)) = ak
	al = 1
	am = i(*H(p.Add(a, v(u(b))+1804)))
	if am != 0 {
		goto n
	}
	an = al
o:
	b0 = *I(p.Add(a, v(u(l0))+8))
	t = ak
	w = an<<2 + b + 1812
p:
	ao = 1
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ap = b1 + 65535
	if u(ap) < 65536 {
		goto q
	}
	x = ao << (uint(10-i(u(ap)>>16)) % 32)
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b0+t)), 0, 4))) = x
	b2 = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = x + b2
	aq = t + 4
	if aq != 212 {
		t = aq
		w = w + 8
		goto p
	}
	ar = 0
	*I(p.Add(a, v(u(l0))+36)) = ar
	as = 1
	at = i(*H(p.Add(a, v(u(b))+1032)))
	if at != 0 {
		goto s
	}
	au = as
t:
	b3 = *I(p.Add(a, v(u(l0))+12))
	y = ar
	z = au<<2 + b + 1040
u:
	av = 1
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aw = b4 + 65535
	if u(aw) < 65536 {
		goto v
	}
	A = av << (uint(10-i(u(aw)>>16)) % 32)
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b3+y)), 0, 4))) = A
	b5 = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = A + b5
	ax = y + 4
	if ax != 128 {
		y = ax
		z = z + 8
		goto u
	}
x:
	cl = *I(p.Add(a, v(u(l0))+64))
	if cl == 2 {
		goto y
	}
	cm = *I(p.Add(a, v(u(l0))+24))
	bz = cm + 1
	bA = base.I32_clz(bz)
	if l3 == 0 {
		goto z
	}
	bB = 31 - bA
	bC = 8
	bD = bB<<(uint(bC)%32) + i(u(bz<<(uint(bC)%32))>>(uint(bB)%32))
A:
	*I(p.Add(a, v(u(l0))+40)) = bD
y:
	cn = *I(p.Add(a, v(u(l0))+28))
	bE = cn + 1
	bF = base.I32_clz(bE)
	if l3 == 0 {
		goto B
	}
	W = 31
	bG = W - bF
	c = 8
	co = *I(p.Add(a, v(u(l0))+36))
	bH = 1
	bI = co + bH
	bJ = W - base.I32_clz(bI)
	cp = *I(p.Add(a, v(u(l0))+32))
	bK = cp + bH
	bL = W - base.I32_clz(bK)
	bN = bG<<(uint(c)%32) + i(u(bE<<(uint(c)%32))>>(uint(bG)%32))
	bO = bL<<(uint(c)%32) + i(u(bK<<(uint(c)%32))>>(uint(bL)%32))
	bP = bJ<<(uint(c)%32) + i(u(bI<<(uint(c)%32))>>(uint(bJ)%32))
C:
	*I(p.Add(a, v(u(l0))+52)) = bP
	*I(p.Add(a, v(u(l0))+48)) = bO
	*I(p.Add(a, v(u(l0))+44)) = bN
	m.G0 = d + 16
	return
b:
	*I(p.Add(a, v(u(l0))+36)) = by
	goto x
c:
	if l == 2 {
		goto D
	}
	aQ = *I(p.Add(a, u(l0)))
	aR = 256
	aS = 0
	O = aQ
E:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = cd + aS
	aT = aR + -1
	if aT != 0 {
		aR = aT
		aS = P
		O = O + 4
		goto E
	}
	aU = i(u(P) >> 12)
	if u(aU) < 2 {
		a0 = P
		goto F
	}
	g = aQ
	aV = 0
	aW = 256
G:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aX = i(u(ce)>>(uint(base.I32_clz(aU)^31)%32)) + 1
	*I(p.Add(a, u(g))) = aX
	aY = aX + aV
	aZ = aW + -1
	if aZ != 0 {
		g = g + 4
		aV = aY
		aW = aZ
		goto G
	}
	a0 = aY
F:
	*I(p.Add(a, v(u(l0))+24)) = a0
D:
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = 36
	a3 = 0
	Q = a1
H:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = cf + a3
	a4 = a2 + -1
	if a4 != 0 {
		a2 = a4
		a3 = R
		Q = Q + 4
		goto H
	}
	a5 = i(u(R) >> 11)
	if u(a5) < 2 {
		bb = R
		goto I
	}
	h = a1
	a6 = 0
	a7 = 36
J:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a8 = i(u(cg)>>(uint(base.I32_clz(a5)^31)%32)) + 1
	*I(p.Add(a, u(h))) = a8
	a9 = a8 + a6
	ba = a7 + -1
	if ba != 0 {
		h = h + 4
		a6 = a9
		a7 = ba
		goto J
	}
	bb = a9
I:
	*I(p.Add(a, v(u(l0))+28)) = bb
	bc = *I(p.Add(a, v(u(l0))+8))
	bd = 53
	be = 0
	S = bc
K:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = ch + be
	bf = bd + -1
	if bf != 0 {
		bd = bf
		be = T
		S = S + 4
		goto K
	}
	bg = i(u(T) >> 11)
	if u(bg) < 2 {
		bm = T
		goto L
	}
	j = bc
	bh = 0
	bi = 53
M:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bj = i(u(ci)>>(uint(base.I32_clz(bg)^31)%32)) + 1
	*I(p.Add(a, u(j))) = bj
	bk = bj + bh
	bl = bi + -1
	if bl != 0 {
		j = j + 4
		bh = bk
		bi = bl
		goto M
	}
	bm = bk
L:
	*I(p.Add(a, v(u(l0))+32)) = bm
	bn = *I(p.Add(a, v(u(l0))+12))
	bo = 32
	bp = 0
	U = bn
N:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = cj + bp
	bq = bo + -1
	if bq != 0 {
		bo = bq
		bp = V
		U = U + 4
		goto N
	}
	br = i(u(V) >> 11)
	if u(br) < 2 {
		bx = V
		goto O
	}
	k = bn
	bs = 0
	bt = 32
P:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bu = i(u(ck)>>(uint(base.I32_clz(br)^31)%32)) + 1
	*I(p.Add(a, u(k))) = bu
	bv = bu + bs
	bw = bt + -1
	if bw != 0 {
		k = k + 4
		bs = bv
		bt = bw
		goto P
	}
	bx = bv
O:
	by = bx
	goto b
e:
	if l == 2 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 255
	f = *I(p.Add(a, u(l0)))
	C = d + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ay = D<<2 + 4
	if ay == 0 {
		goto R
	}
	base.MemoryFill(m, f, i(0), ay)
R:
	if l2 == 0 {
		goto S
	}
	E = l1
T:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	az = f + b6<<2
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = 1
	*I(p.Add(a, u(az))) = b7 + aA
	aB = E + aA
	if u(aB) < u(l1+l2) {
		E = aB
		goto T
	}
	aC = D + 1
	F = f + D<<2
U:
	G = aC + -1
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if b8 == 0 {
		aC = G
		F = F + -4
		goto U
	}
	*I(p.Add(a, u(C))) = G
	J = f
	K = 0
	aD = -1
V:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if u(K) < u(aE) {
		goto W
	}
	aF = K
X:
	aG = aD + 1
	if G != aG {
		J = J + 4
		K = aF
		aD = aG
		goto V
	}
Y:
	b9 = *I(p.Add(a, u(l0)))
	aH = 0
	L = aH
	aI = aH
Z:
	aJ = b9 + L
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = i(u(aK)>>8) + base.B2i32(aK != 0)
	*I(p.Add(a, u(aJ))) = aL
	aM = aL + aI
	aN = L + 4
	if aN != 1024 {
		L = aN
		aI = aM
		goto Z
	}
	*I(p.Add(a, v(u(l0))+24)) = aM
Q:
	ca = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, ca, i(14729920), i(144))
	*I(p.Add(a, v(u(l0))+28)) = 40
	cb = *I(p.Add(a, v(u(l0))+8))
	N = 0
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(cb+N)), 0, 4))) = 1
	aO = N + 4
	if aO != 212 {
		N = aO
		goto aa
	}
	aP = 53
	*I(p.Add(a, v(u(l0))+32)) = aP
	cc = *I(p.Add(a, v(u(l0))+12))
	base.MemoryCopy(m, cc, i(14730064), i(128))
	by = aP
	goto b
a:
	o = 1
	goto h
i:
	ag = ae << (uint(af+-1) % 32)
	goto j
l:
	s = ah
	goto m
n:
	an = al << (uint(am+-1) % 32)
	goto o
q:
	x = ao
	goto r
s:
	au = as << (uint(at+-1) % 32)
	goto t
v:
	A = av
	goto w
S:
	*I(p.Add(a, u(C))) = 0
	goto Y
W:
	aF = aE
	goto X
z:
	bD = 7936 - bA<<8
	goto A
B:
	X = 7936
	Y = 8
	cq = *I(p.Add(a, v(u(l0))+36))
	bM = 1
	cr = *I(p.Add(a, v(u(l0))+32))
	bN = X - bF<<(uint(Y)%32)
	bO = X - base.I32_clz(cr+bM)<<(uint(Y)%32)
	bP = X - base.I32_clz(cq+bM)<<(uint(Y)%32)
	goto C
}
