package p164

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p163"
	"sync/atomic"
	p "unsafe"
)

func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, l, W, X, e, Y, Z, A, aa, ab, ac, C, ad, ae, D, af i
	var ag, d, ah, f, E, ai, aj, F, ak, al, g, h, G, am, an, ao i
	var n, ap, H, c, aq, ar, as, J, at, au, K, o, q, r, s, av i
	var aw, L, ax, ay, t, az, aA, aB, w, aC, x, N, O, P, y, aD i
	var Q, aE, aF, aG, aH, R, S, j, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, T, aV, aW, z, aX, k, aY, aZ, a0, U, a1 i
	var a2, b i
	V = m.G0
	l = V - 16
	m.G0 = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if W != 0 {
		goto i
	}
	e = 1
j:
	Y = *I(p.Add(a, v(u(l0))+60))
	if Y == 0 {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	if A == 0 {
		goto k
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, aa, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	ac = *I(p.Add(a, v(u(l0))+2284))
	if ac == 4 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+136)) = 1
l:
	C = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 116, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 1))))
	if ae&8 != 0 {
		goto c
	}
	D = *I(p.Add(a, u(C)))
	if D < 772 {
		goto c
	}
	if D == 65536 {
		goto c
	}
	af = Fn947(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	b = 0
b:
	m.G0 = l + 16
	return b
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 4)))
	e = base.B2i32(X == 0)
	goto j
c:
	d = *I(p.Add(a, v(u(l0))+12))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	if f&8 != 0 {
		g = d
		h = f
		goto e
	}
	E = *I(p.Add(a, u(d)))
	if E < 772 {
		g = d
		h = f
		goto e
	}
	if E == 65536 {
		g = d
		h = f
		goto e
	}
	ai = Fn619(m, l0+2312)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto m
	}
	F = *I(p.Add(a, v(u(l0))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	g = F
	h = al
e:
	if h&8 != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G < 772 {
		goto g
	}
	if G != 65536 {
		goto h
	}
g:
	am = *I(p.Add(a, v(u(l0))+296))
	if am != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 531317, 880, 483271)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 10, 154, n, n)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		b = n
		goto b
	}
a:
	return 0
f:
	k = 1
	aY = *I(p.Add(a, v(u(l0))+460))
	if aY == 0 {
		b = k
		goto b
	}
	aZ = *I(p.Add(a, v(u(l0))+592))
	if aZ == 0 {
		b = k
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 56, 4)))
	if U == 0 {
		b = k
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, a1, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = k
	goto b
m:
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 531317, 874, 483271)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 10, 182, z, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b = z
	goto b
h:
	H = 0
	*I(p.Add(a, v(u(l0))+296)) = H
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == aq {
		goto n
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 531317, 888, 483271)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 0
	Fn863(m, l0, 50, 111, J, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = H
	goto b
n:
	au = *I(p.Add(a, u(l1)))
	K = l0 + 464
	o = au
	q = K
	r = c
	s = 0
o:
	if r == 0 {
		goto p
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	L = 1
	o = o + L
	q = q + L
	r = r + -1
	s = av ^ aw | s
	goto o
q:
	if u(c) < 65 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 531317, 910, 483271)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = w
	goto b
p:
	if s&255 == 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 531317, 902, 483271)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 51, 149, t, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = t
	goto b
r:
	x = *I(p.Add(a, v(u(l0))+60))
	if c == 0 {
		goto s
	}
	if x != 0 {
		goto t
	}
	N = 820
u:
	base.MemoryCopy(m, l0+N, K, c)
s:
	if x != 0 {
		goto v
	}
	O = 884
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 4))) = c
	P = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 1))))
	if aD&8 != 0 {
		goto d
	}
	Q = *I(p.Add(a, u(P)))
	if Q < 772 {
		goto d
	}
	if Q == 65536 {
		goto d
	}
	if x == 0 {
		goto x
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if aE == 4 {
		goto d
	}
	aF = *I(p.Add(a, v(u(y))+8))
	aG = m.T0[aF].(func(*base.Module, i, i) i)(m, l0, 289)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	S = base.B2i32(aG != R)
	if S&e == R {
		b = S
		goto b
	}
	goto f
t:
	N = 752
	goto u
v:
	O = 816
	goto w
d:
	if e != 0 {
		goto f
	}
	b = 1
	goto b
x:
	j = 0
	aI = *I(p.Add(a, v(u(y))+4))
	aJ = m.T0[aI].(func(*base.Module, i, i, i, i, i) i)(m, l0, l0+1128, l0+1064, j, l+12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = j
		goto b
	}
	aL = Fn582(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = j
		goto b
	}
	aN = i(*B(p.Add(a, v(u(l0))+221)))
	if aN&32 != 0 {
		goto y
	}
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 116, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, l0, 273)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = j
		goto b
	}
y:
	aT = Fn908(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = base.B2i32(aT != 0)
	if T&e != 0 {
		goto f
	}
	b = T
	goto b
}
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, W, d, e, X, Y, Z, aa, ab, ac, n, ad, ae, h, af, ag i
	var ah, o, ai, aj, ak, al, am, q, an, w, x, ao, ap, aq, r, ar i
	var y, c, k, as, at, au, z, A, C, D, E, F, f, av, aw, ax i
	var G, H, K, L, N, O, ay, az, P, aA, aB, aC, aD, aE, Q, aF i
	var aG, aH, R, aI, aJ, aK, aL, S, aM, g, T, U, V, aN, aO, aP i
	var aQ, aR, aS, aT, s, aU, aV, aW, t, aX, b i
	var aY, aZ, a0, a1 j
	l = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = l1
	X = Fn716(m, l0, 19, 768, l2, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+36)) = e
	b = l
b:
	m.G0 = d + 16
	return b
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if Z == 0 {
		goto d
	}
	aa = *I(p.Add(a, v(u(l0))+36))
	if aa == 772 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 531317, 2367, 283102)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 70, 266, n, n)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		b = n
		goto b
	}
a:
	return 0
d:
	ae = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if h != 65536 {
		goto j
	}
	w = 9375136
k:
	x = Fn933(m, l0, d+12, d+8, d+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if x == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 531317, 2401, 283102)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 70, x, r, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = r
	goto b
e:
	b = 1
	goto b
j:
	if h == 131071 {
		goto m
	}
	af = *I(p.Add(a, v(u(l0))+36))
	if af == h {
		goto n
	}
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531317, 2375, 283102)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 70, 266, o, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = o
	goto b
m:
	w = 9375216
	goto k
n:
	aj = Fn626(m, l0, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 531317, 2386, 283102)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 80, 786691, q, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = q
	goto b
l:
	y = 0
	c = *I(p.Add(a, v(u(l0))+36))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if c == k {
		E = y
		goto f
	}
	as = *I(p.Add(a, v(u(l0))+12))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 116, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 1))))
	if au&8 != 0 {
		goto o
	}
	if c < k {
		goto p
	}
	z = 1
q:
	F = z
r:
	if F < 0 {
		goto s
	}
	f = *I(p.Add(a, v(u(d))+8))
	if c == f {
		N = 0
		goto g
	}
	av = *I(p.Add(a, v(u(l0))+12))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 1))))
	if ax&8 != 0 {
		goto t
	}
	if c < f {
		goto u
	}
	G = 1
v:
	O = G
w:
	if O < 1 {
		goto x
	}
s:
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 531317, 2407, 283102)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 70, 258, P, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = y
	goto b
x:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1992, 1))))
	if aB&128 != 0 {
		goto y
	}
	*I(p.Add(a, v(u(d))+4)) = f
y:
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 116, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 40, 1))))
	if aE&8 != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(d))+4))
	if Q <= c {
		goto c
	}
	aF = 0
	aY = *J(p.Add(a, base.MemoryEA(m, 0, 9361608, 8)))
	aZ = *J(p.Add(a, v(u(l0))+248))
	if aY != aZ {
		goto z
	}
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 531317, 2425, 283102)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	Fn863(m, l0, 47, 373, R, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = aF
	goto b
f:
	F = E
	goto r
o:
	if c == 256 {
		goto A
	}
	A = c
B:
	if k == 256 {
		goto C
	}
	C = k
D:
	if C < A {
		goto E
	}
	D = 1
F:
	E = D
	goto f
p:
	z = -1
	goto q
A:
	A = 65280
	goto B
C:
	C = 65280
	goto D
E:
	D = -1
	goto F
g:
	O = N
	goto w
t:
	if c == 256 {
		goto G
	}
	H = c
H:
	if f == 256 {
		goto I
	}
	K = f
J:
	if K < H {
		goto K
	}
	L = 1
L:
	N = L
	goto g
u:
	G = -1
	goto v
G:
	H = 65280
	goto H
I:
	K = 65280
	goto J
K:
	L = -1
	goto L
c:
	g = w
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if T == 0 {
		goto M
	}
	U = g + 12
	if c != T {
		g = U
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	if V == 0 {
		g = U
		goto h
	}
	aN = m.T0[V].(func(*base.Module) i)(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = aN
	aP = *I(p.Add(a, v(u(l0))+36))
	aQ = Fn626(m, l0, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 531317, 2448, 283102)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 80, 786691, s, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = s
	goto b
z:
	if Q != 772 {
		goto c
	}
	aJ = 0
	a0 = *J(p.Add(a, base.MemoryEA(m, 0, 9361616, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8)))
	if a0 != a1 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 531317, 2437, 283102)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 47, 373, S, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b = aJ
	goto b
M:
	*I(p.Add(a, v(u(l0))+36)) = e
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 531317, 2455, 283102)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 70, 258, t, t)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b = t
	goto b
}
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, ai, d, G, H, aj, ak, K, al, L, w, k, e, am, an, ao i
	var ap, aq, N, x, O, ar, as, at, P, au, av, aw, Q, y, ax, R i
	var ay, az, aA, h, z, o, aB, S, T, U, s, l, A, C, V, aC i
	var D, aD, aE, aF, W, X, aG, aH, aI, n, Y, aJ, E, F, aK, aL i
	var Z, aM, aN, aO, aa, aP, ab, aQ, c, ac, ad, g, aR, aS, ae, aT i
	var aU, aV, t, af, aW, aX, aY, ag, aZ, a0, a1, a2, a3, f, a4, a5 i
	var a6, a7, ah, a8, a9, ba, q i
	var bb j
	_, _, _ = aC, aT, aY
	r = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = r
	if l0 == r {
		q = r
		goto e
	}
	if l1 == 0 {
		q = r
		goto e
	}
	G = 0
	H = 1
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aj != 104 {
		w = G
		k = H
		goto g
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if ak != 101 {
		w = G
		k = H
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	al = base.B2i32(K&255 != 120)
	if K&255 != 120 {
		goto j
	}
	L = 3
k:
	w = L
	k = al
g:
	e = Fn3819(m, l1, l2+w)
	a = m.M
	if l5 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = base.B2i32(e != 0)
l:
	if e == 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	switch am + -1 {
	case 0, 1:
		goto m
	default:
		c = 0
	case 3:
		goto n
	case 4:
		goto o
	}
d:
	ac = 1
	if u(ac) < u(c) {
		goto p
	}
	ad = ac
q:
	g = Fn3731(m, ad, 521911, 325)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	if c != 0 {
		goto r
	}
	f = 0
c:
	bb = *J(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = -1
	*I(p.Add(a, v(u(l0))+12)) = f
	*I(p.Add(a, v(u(l0))+8)) = g
	*J(p.Add(a, u(l0))) = bb
	a4 = *I(p.Add(a, v(u(d))+8))
	Fn1363(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = 1
e:
	m.G0 = d + 16
	return q
j:
	L = 0
	goto k
b:
	a9 = *I(p.Add(a, v(u(d))+8))
	Fn1363(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = 0
	goto e
s:
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 521911, 122, 55881)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ah = 0
	Fn2574(m, 15, 103, ah, ah)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
t:
	aQ = Fn9478(m, l3)
	a = m.M
	c = aQ + 1
	goto d
o:
	if k != 0 {
		c = l4
		goto d
	}
	ab = Fn9478(m, l3)
	a = m.M
	if ab&1 != 0 {
		goto s
	}
	c = i(u(ab) >> 1)
	goto d
n:
	if k != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 521911, 112, 55881)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 15, 524550, aa, aa)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
m:
	if k != 0 {
		goto u
	}
	an = Fn2845(m, d+8, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = an
v:
	if N == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(d))+8))
	if x == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(e))+4))
	if O != 2 {
		Q = O
		y = x
		goto h
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if base.B2i32(ar != 0) == 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 521911, 60, 55881)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 15, 122, P, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
u:
	ap = Fn2848(m, d+8, l3)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		N = ap
		goto v
	}
a:
	return 0
h:
	if Q != 1 {
		h = y
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	R = *I(p.Add(a, v(u(d))+8))
	if base.B2i32(ax != 0) == 0 {
		h = R
		goto i
	}
	ay = Fn1485(m, R, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(d))+8))
	h = aA
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	o = z + -1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aB&4 == 0 {
		goto x
	}
	S = *I(p.Add(a, v(u(h))+8))
	T = 0
	if T < S {
		goto y
	}
	U = T
z:
	s = 0
	l = s
	A = s
	C = s
	V = s
A:
	if U == l {
		goto B
	}
	aC = base.B2i32(o == l)
	if o == l {
		goto C
	}
	D = V
D:
	aD = *I(p.Add(a, u(h)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+A)), 0, 4)))
	aF = Fn1357(m, aE)
	a = m.M
	if o == l {
		goto E
	}
	W = 0
F:
	l = l + 1
	A = A + 4
	C = (D^-1)&32 + C + W
	V = D
	goto A
w:
	av = *I(p.Add(a, v(u(e))+4))
	aw = *I(p.Add(a, v(u(d))+8))
	Q = av
	y = aw
	goto h
f:
	if n&7 != 0 {
		goto G
	}
	Y = n + 8
H:
	aJ = *I(p.Add(a, v(u(e))+4))
	if aJ == 1 {
		goto I
	}
	E = n
J:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if F != 0 {
		goto K
	}
	c = i(u(E+7) >> 3)
	goto d
x:
	if z != 0 {
		goto L
	}
	n = 0
	goto f
y:
	U = S
	goto z
B:
	if z != 0 {
		goto M
	}
	X = 0
N:
	n = X
	goto f
C:
	D = -1
	goto D
E:
	W = aF
	goto F
M:
	X = C
	goto N
L:
	aG = *I(p.Add(a, u(h)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+o<<2)), 0, 4)))
	aI = Fn1357(m, aH)
	a = m.M
	n = aI + o<<5
	goto f
G:
	Y = n
	goto H
I:
	E = Y
	goto J
K:
	if u(E) <= u(F<<3) {
		c = F
		goto d
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 521911, 102, 55881)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 15, 116, Z, Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
p:
	ad = c
	goto q
r:
	aS = *I(p.Add(a, v(u(e))+4))
	switch aS + -1 {
	case 0, 1:
		goto O
	default:
		f = c
		goto c
	case 3:
		goto P
	case 4:
	}
	if k != 0 {
		goto Q
	}
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ag
	aZ = Fn3755(m, g, c, d+12, l3, 58)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		f = c
		goto c
	}
	a1 = *I(p.Add(a, v(u(d))+8))
	Fn1363(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn3734(m, g, 521911, 332)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = ag
	goto e
P:
	aY = Fn9466(m, g, l3, c)
	a = m.M
	f = c + -1
	goto c
O:
	ae = *I(p.Add(a, v(u(d))+8))
	aT = Fn1382(m, ae, g, c)
	a = m.M
	aU = *I(p.Add(a, v(u(e))+4))
	if aU != 1 {
		f = c
		goto c
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	if base.B2i32(aV != 0) == 0 {
		f = c
		goto c
	}
	t = 0
R:
	if c == t {
		f = c
		goto c
	}
	af = g + t
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	aX = aW ^ -1
	*B(p.Add(a, u(af))) = b(aX)
	t = t + 1
	goto R
Q:
	if c == 0 {
		f = c
		goto c
	}
	base.MemoryCopy(m, g, l3, c)
	f = c
	goto c
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, P, c, f, w, n, Q, o, x, R, T, y, U, g, V, W i
	var X, Y, Z, z, aa, A, C, ab, q, ac, k, ad, ae, af, D, ag i
	var ah, E, F, e, G, H, J, h, j, ai, aj, K, r, L, s, ak i
	var N, t, O, al, am, an, ao, ap, aq, ar, as, d i
	_ = ae
	l = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(l)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if l2&64 == l {
		g = l
		goto h
	}
	w = -1
	if f&-9 == 258 {
		goto i
	}
	n = f
j:
	if 30 < u(n) {
		o = 1426752
		goto k
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 9583328, 4)))
	o = Q
k:
	x = Fn9478(m, o)
	a = m.M
	R = m.T0[l0].(func(*base.Module, i, i, i) i)(m, l1, o, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		d = w
		goto b
	}
	y = m.T0[l0].(func(*base.Module, i, i, i) i)(m, l1, 1028868, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y == 0 {
		d = w
		goto b
	}
	g = x + base.B2i32(y != 0)
h:
	if l2&128 != 0 {
		goto d
	}
	if l2&32 != 0 {
		h = 1
		goto e
	}
	if 29 < u(f+-1) {
		goto f
	}
	if i(1)<<(uint(f)%32)&706998271 != 0 {
		goto f
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 9583456, 1))))
	h = V
e:
	j = -1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	aj = *I(p.Add(a, u(l3)))
	if h != 0 {
		goto l
	}
	K = 1
m:
	if l2&16 != 0 {
		goto n
	}
	r = h
o:
	L = l2 & 1039
	s = Fn4279(m, ai, aj, r, L, c+3, l0, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if s < 0 {
		d = j
		goto b
	}
	if 2147483645-g < s {
		d = j
		goto b
	}
	N = s + g
	t = i(*B(p.Add(a, v(u(c))+3)))
	if t != 0 {
		goto p
	}
	O = N
q:
	if l1 == 0 {
		goto g
	}
	if t == 0 {
		goto r
	}
	al = m.T0[l0].(func(*base.Module, i, i, i) i)(m, l1, 1500790, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		d = j
		goto b
	}
r:
	an = *I(p.Add(a, v(u(l3))+8))
	ao = *I(p.Add(a, u(l3)))
	ap = Fn4279(m, an, ao, r, L, 0, l0, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap < 0 {
		d = j
		goto b
	}
	if t == 0 {
		goto g
	}
	ar = m.T0[l0].(func(*base.Module, i, i, i) i)(m, l1, 1500790, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = j
		goto b
	}
g:
	d = O
b:
	m.G0 = c + 16
	return d
i:
	n = f & 10
	goto j
a:
	return 0
d:
	W = m.T0[l0].(func(*base.Module, i, i, i) i)(m, l1, 1499234, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = -1
		goto c
	}
	if l2&512 != 0 {
		goto s
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	Z = *I(p.Add(a, u(l3)))
	z = Fn4278(m, l0, l1, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = -1
	if A < z {
		goto t
	}
	C = A
u:
	e = C
c:
	G = -1
	if u(g^2147483647) < u(e) {
		goto v
	}
	H = e + g
w:
	if e < 0 {
		goto x
	}
	J = H
y:
	d = J
	goto b
f:
	if l2&256 == 0 {
		h = 1
		goto e
	}
	goto d
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	ab = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(c))+8)) = ab
	q = Fn1172(m, c+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q < 1 {
		e = -1
		goto c
	}
	k = Fn3730(m, q, 521047, 281)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if k == 0 {
		e = -1
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = k
	ae = Fn1172(m, c+8, c+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = Fn4278(m, l0, l1, k, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn3734(m, k, 521047, 286)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = -1
	if E < D {
		goto z
	}
	F = E
A:
	e = F
	goto c
t:
	C = z + 1
	goto u
z:
	F = D + 1
	goto A
v:
	H = G
	goto w
x:
	J = G
	goto y
l:
	K = h | 8
	goto m
n:
	r = K
	goto o
p:
	O = N + 2
	goto q
}
func Fn4770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, an, E, N, O, F, G, P, ao, H, r, K, c, Q, n i
	var o, q, R, L i
	var d, s, t, w, x, y, z, A, e, f, ap, aq, ar, as, at, au j
	var av, g, S, T, U, V, W, X, Y, h, Z, aa, ab, ac, ad, ae j
	var af, k, ag, ah, ai, aj, ak, al, am, C, aw, ax, ay, az j
	l = l1 + 80
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
	an = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l+D)), 0, 1))) = b(an)
	E = D + 1
	if 113 <= u(E) {
		goto c
	}
	F = E
d:
	G = 0
	P = 112 - F
	if P == G {
		goto e
	}
	base.MemoryFill(m, l+F, i(0), P)
e:
	d = *J(p.Add(a, v(u(l1))+64))
	s = 56
	t = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	*J(p.Add(a, v(u(l1))+200)) = d<<(uint(s)%64) | d&t<<(uint(w)%64) | (d&x<<(uint(y)%64) | d&z<<(uint(A)%64)) | (j(v(d)>>(uint(A)%64))&z | j(v(d)>>(uint(y)%64))&x | (j(v(d)>>(uint(w)%64))&t | j(v(d)>>(uint(s)%64))))
	e = *J(p.Add(a, v(u(l1))+72))
	*J(p.Add(a, v(u(l1))+192)) = e<<(uint(s)%64) | e&t<<(uint(w)%64) | (e&x<<(uint(y)%64) | e&z<<(uint(A)%64)) | (j(v(e)>>(uint(A)%64))&z | j(v(e)>>(uint(y)%64))&x | (j(v(e)>>(uint(w)%64))&t | j(v(e)>>(uint(s)%64))))
	Fn4771(m, l1, l, 1)
	a = m.M
	if l0 == 0 {
		L = G
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	H = base.I32_rotl(ao+-28, i(30))
	switch H {
	case 0:
		goto f
	case 1:
		goto g
	default:
		L = G
	case 5:
		goto h
	case 9:
		goto i
	}
b:
	return L
c:
	N = 0
	O = 127 - D
	if O == N {
		goto j
	}
	base.MemoryFill(m, l+E, i(0), O)
j:
	Fn4771(m, l1, l, 1)
	a = m.M
	F = N
	goto d
a:
	return 1
k:
	C = *J(p.Add(a, v(u(l1))+24))
	aw = j(v(C) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(aw)
	ax = j(v(C) >> 40)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(ax)
	R = 1
	ay = j(v(C) >> 48)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 1))) = b(ay)
	az = j(v(C) >> 56)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(az)
	L = R
	goto b
i:
	q = 0
l:
	if q == 64 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	ag = 56
	ah = 65280
	ai = 40
	aj = 16711680
	ak = 24
	al = 4278190080
	am = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = k<<(uint(ag)%64) | k&ah<<(uint(ai)%64) | (k&aj<<(uint(ak)%64) | k&al<<(uint(am)%64)) | (j(v(k)>>(uint(am)%64))&al | j(v(k)>>(uint(ak)%64))&aj | (j(v(k)>>(uint(ai)%64))&ah | j(v(k)>>(uint(ag)%64))))
	q = q + 8
	goto l
h:
	o = 0
m:
	if o == 48 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = h<<(uint(Z)%64) | h&aa<<(uint(ab)%64) | (h&ac<<(uint(ad)%64) | h&ae<<(uint(af)%64)) | (j(v(h)>>(uint(af)%64))&ae | j(v(h)>>(uint(ad)%64))&ac | (j(v(h)>>(uint(ab)%64))&aa | j(v(h)>>(uint(Z)%64))))
	o = o + 8
	goto m
g:
	n = 0
n:
	if n == 32 {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	S = 56
	T = 65280
	U = 40
	V = 16711680
	W = 24
	X = 4278190080
	Y = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = g<<(uint(S)%64) | g&T<<(uint(U)%64) | (g&V<<(uint(W)%64) | g&X<<(uint(Y)%64)) | (j(v(g)>>(uint(Y)%64))&X | j(v(g)>>(uint(W)%64))&V | (j(v(g)>>(uint(U)%64))&T | j(v(g)>>(uint(S)%64))))
	n = n + 8
	goto n
f:
	r = 0
	K = H + -3
o:
	c = l0 + r
	if K == 0 {
		goto k
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+H<<3+r)), 0, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))) = b(f)
	ap = j(v(f) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(ap)
	aq = j(v(f) >> 40)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(aq)
	Q = 1
	ar = j(v(f) >> 48)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 1))) = b(ar)
	as = j(v(f) >> 56)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(as)
	at = j(v(f) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))) = b(at)
	au = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))) = b(au)
	av = j(v(f) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(av)
	r = r + 8
	K = K + Q
	goto o
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, G, b, e, H, f, J, r, l, K, L, N, c, n, O, P i
	var Q, R, s, S, T, U, V, W, d, X, g, t, Y, w, o, Z i
	var aa, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, q, al, am, x i
	var an, ao, ap, y, aq, ar, z, as, k, at, au, av, A, aw, ax, C i
	var ay, az, aA, D, aB, aC, aD, aE, aF, aG, aH, aI, aJ, E, aK, aL i
	var aM, F, aN i
	h = 0
	G = m.G0
	b = G - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = h
	*I(p.Add(a, v(u(b))+104)) = h
	*I(p.Add(a, v(u(b))+100)) = h
	e = Fn5303(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = h
g:
	if e != 0 {
		goto h
	}
	r = -1
i:
	if r <= f {
		goto j
	}
	l = 0
	if e == l {
		c = l
		goto c
	}
	if f < 0 {
		c = l
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if K <= f {
		c = 0
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+f<<2)), 0, 4)))
	c = N
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n == 0 {
		goto k
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if O == 64 {
		goto l
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if P != 0 {
		goto m
	}
k:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 527081, 257, 323721)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 34, 153, s, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, v(u(c))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 1027729
	*I(p.Add(a, v(u(b))+12)) = U
	*I(p.Add(a, v(u(b))+8)) = 1027778
	*I(p.Add(a, v(u(b))+4)) = T
	*I(p.Add(a, u(b))) = 1027565
	Fn2568(m, 6, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	aG = *I(p.Add(a, v(u(b))+108))
	Fn1109(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(b))+104))
	Fn1151(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(b))+104)) = E
	aK = *I(p.Add(a, v(u(b))+100))
	Fn1146(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn5191(m, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = E
n:
	Fn4796(m, e, 459)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		m.G0 = b + 112
		return F
	}
a:
	return 0
o:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 527081, 267, 323721)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 34, 135, D, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, v(u(c))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1027729
	*I(p.Add(a, v(u(b))+44)) = aD
	*I(p.Add(a, v(u(b))+40)) = 1027778
	*I(p.Add(a, v(u(b))+36)) = aC
	*I(p.Add(a, v(u(b))+32)) = 1027565
	Fn2568(m, 6, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
p:
	Fn4953(m, l1, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	q = *I(p.Add(a, v(u(b))+108))
	if q != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 527081, 289, 323721)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 34, 154, x, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = J
	goto i
e:
	f = f + 1
	goto g
r:
	Fn4953(m, l1, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
m:
	ae = Fn5187(m, c, b+108, b+104, b+100)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	ag = *I(p.Add(a, u(c)))
	ah = *I(p.Add(a, v(u(c))+4))
	ai = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 1027729
	*I(p.Add(a, v(u(b))+76)) = ah
	*I(p.Add(a, v(u(b))+72)) = 1027778
	*I(p.Add(a, v(u(b))+68)) = ag
	*I(p.Add(a, v(u(b))+64)) = 1027565
	Fn2568(m, 6, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	d = Fn4952(m, l1, n+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	g = 0
	t = 1
s:
	if t == 0 {
		goto p
	}
	if d != 0 {
		goto t
	}
	w = -1
u:
	if w <= g {
		goto r
	}
	o = 0
	if d == o {
		j = o
		goto d
	}
	if g < 0 {
		j = o
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if Z <= g {
		j = 0
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	j = ab
d:
	ac = Fn5187(m, j, b+108, b+104, b+100)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = g + 1
	t = ac
	goto s
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = Y
	goto u
q:
	ao = Fn4149(m, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+100))
	if ao&-3 != 665 {
		goto f
	}
	if y == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 527081, 295, 323721)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 34, 159, z, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
f:
	k = Fn5190(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if k != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 527081, 301, 323721)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 34, 524301, A, A)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
v:
	ax = *I(p.Add(a, v(u(b))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = ax
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = y
	*I(p.Add(a, u(C))) = q
	*I(p.Add(a, v(u(b))+104)) = 0
	F = k
	goto n
}
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, C, b, D, E, F, G, l, H, J, K, L, N, n, O, P i
	var Q, o, R, S, c, T, q, r, f, U, V, g, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, s, ag, ah, ai, h, aj, ak, al, t, am i
	var an, ao, ap, aq, w, ar, as, at, au, av, x, aw, ax, ay, y, az i
	var aA, aB, aC, z, aD, aE, aF, aG, aH, A, aI, aJ, aK, j, aL, aM i
	var e, d i
	k = 0
	C = m.G0
	b = C - 64
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	F = Fn1358(m, E)
	a = m.M
	G = base.I32_div_s(F+7, i(8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G
g:
	d = 1
b:
	m.G0 = b + 64
	return d
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	switch H + -1 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 528226, 1003, 225060)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 168, 461430, y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = y
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	goto g
k:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	e = aM
	goto c
h:
	aA = *I(p.Add(a, v(u(l0))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	aC = Fn1358(m, aB)
	a = m.M
	z = base.I32_div_s(aC+7, i(8))
	if u(z) <= u(l3) {
		goto l
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 528226, 1011, 225060)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = z
	*I(p.Add(a, u(b))) = l3
	Fn2574(m, 57, 106, 495614, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = k
	goto b
d:
	d = 0
	goto b
i:
	h = Fn2821(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < h {
		goto m
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 528226, 984, 225060)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 166, t, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
j:
	J = Fn7659(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = k
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	N = *I(p.Add(a, v(u(l0))+8))
	n = Fn4594(m, l5, l4, L, N, 5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < n {
		goto n
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 528226, 952, 225060)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 524292, o, o)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		d = 0
		goto b
	}
a:
	return 0
n:
	S = *I(p.Add(a, v(u(l0))+164))
	c = n + -1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+c)), 0, 1))))
	q = *I(p.Add(a, v(u(l0))+28))
	switch q + -672 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	if q == 64 {
		r = 51
		goto r
	}
	r = -1
r:
	f = r
e:
	if T == f {
		goto s
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 528226, 957, 225060)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 173, g, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = g
	goto b
s:
	X = *I(p.Add(a, v(u(l0))+20))
	Y = Fn2821(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == Y {
		goto t
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 528226, 961, 225060)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+20))
	ad = Fn2821(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
	*I(p.Add(a, v(u(b))+32)) = ad
	Fn2574(m, 57, 166, 494260, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
q:
	f = 53
	goto e
p:
	f = 54
	goto e
o:
	f = 52
	goto e
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	s = *I(p.Add(a, v(u(l0))+164))
	if l1 == s {
		e = c
		goto c
	}
	if u(c) <= u(l3) {
		goto u
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 528226, 970, 225060)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	*I(p.Add(a, v(u(b))+16)) = l3
	Fn2574(m, 57, 106, 495614, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
u:
	if c == 0 {
		e = c
		goto c
	}
	base.MemoryCopy(m, l1, s, c)
	e = c
	goto c
m:
	if u(h) <= u(l3) {
		goto v
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 528226, 988, 225060)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = h
	*I(p.Add(a, v(u(b))+48)) = l3
	Fn2574(m, 57, 106, 495614, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
v:
	aq = *I(p.Add(a, v(u(l0))+28))
	w = 0
	ar = *I(p.Add(a, v(u(l0))+8))
	as = Fn4721(m, aq, w, w, l1, b+60, l4, l5, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 < as {
		goto k
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 528226, 996, 225060)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 524292, x, x)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
l:
	aG = *I(p.Add(a, v(u(l0))+8))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	A = Fn4594(m, l5, l4, l1, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if -1 < A {
		e = A
		goto c
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 528226, 1025, 225060)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 524292, j, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = j
	goto b
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, D, e, an, ao, E, f, ap, bk, k, l, bl, aq, ar, as, at i
	var F, au, av, G, H, I, aw, J, K, L, ax, N, ay, az, O, g i
	var aA, bm, n, o, bn, aB, aC, aD, aE, P, aF, aG, aH, Q, z, q i
	var aI, h, r, bo, aJ, aK, aL, aM, R, aN, T, U, aO, V, W, X i
	var aP, Y, aQ, aR, Z, j, aS, bp, s, t, bq, aT, aU, aV, aW, aa i
	var aX, ab, aY, aZ, w, a0, ac, ad, ae, a1, a2, a3, A, a4, br, x i
	var a5, y, bs, a6, a7, a8, a9, d, af, C, bt, ba, bb, bc, bd, ag i
	var be, ah, bf, ai, aj, ak, al, am, bg, bh, bi, bj i
	_, _, _, _, _ = bl, bn, bo, bq, bs
	if l0 == l1 {
		bj = l2
		goto d
	}
	c = l1 - l0
	if c < 2 {
		goto e
	}
	D = i(u(c+-2) >> 1)
	e = D
f:
	if u(D) < u(e) {
		goto c
	}
	an = 1
	ao = e << (uint(an) % 32)
	E = ao | an
	f = l0 + E
	ap = ao + 2
	if ap < c {
		goto g
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	at = f
	F = bk
	au = E
h:
	av = l0 + e
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if base.I32_extend8_s(F) < G {
		goto c
	}
	I = at
	J = F
	L = au
	N = av
	H = I
	aw = J
	K = L
	ax = N
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(aw)
	if D < K {
		goto j
	}
	ay = 1
	az = K << (uint(ay) % 32)
	O = az | ay
	g = l0 + O
	aA = az + 2
	if aA < c {
		goto k
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aE = g
	P = bm
	aF = O
l:
	if G <= base.I32_extend8_s(P) {
		I = aE
		J = P
		L = aF
		N = H
		H = I
		aw = J
		K = L
		ax = N
		goto i
	}
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(G)
c:
	if 0 < e {
		e = e + -1
		goto f
	}
e:
	if l1 == l2 {
		aY = l1
		goto m
	}
	aG = l0 + 2
	aH = 1
	Q = l0 + aH
	z = l1
n:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aI <= q {
		goto a
	}
	*B(p.Add(a, u(z))) = b(aI)
	*B(p.Add(a, u(l0))) = b(q)
	if c < 2 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if c != 2 {
		goto o
	}
	aM = Q
	R = h
	aN = 1
p:
	if R < q {
		goto a
	}
	U = aM
	V = R
	X = aN
	Y = l0
	T = U
	aO = V
	W = X
	aP = Y
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(aO)
	if i(u(c+-2)>>(uint(aH)%32)) < W {
		goto r
	}
	aQ = 1
	aR = W << (uint(aQ) % 32)
	Z = aR | aQ
	j = l0 + Z
	aS = aR + 2
	if aS < c {
		goto s
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aW = j
	aa = bp
	aX = Z
t:
	if q <= base.I32_extend8_s(aa) {
		U = aW
		V = aa
		X = aX
		Y = T
		T = U
		aO = V
		W = X
		aP = Y
		goto q
	}
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(q)
a:
	ab = z + 1
	if ab != l2 {
		z = ab
		goto n
	}
	aY = ab
m:
	if c < 2 {
		goto u
	}
	aZ = l1
	w = c
v:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	ac = l0
	ad = 0
w:
	ae = 1
	a1 = ad << (uint(ae) % 32)
	a2 = a1 | ae
	a3 = ac + ad
	A = a3 + ae
	a4 = a1 + 2
	if a4 < w {
		goto x
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	a9 = br
	d = A
	af = a2
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(a9)
	if af <= i(u(w+-2)>>1) {
		ac = d
		ad = af
		goto w
	}
	C = aZ + -1
	if d != C {
		goto z
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(a0)
b:
	if 2 < w {
		aZ = C
		w = w + -1
		goto v
	}
u:
	bj = aY
d:
	return bj
g:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	bl = base.B2i32(k < l)
	if k < l {
		goto A
	}
	aq = f
B:
	if k < l {
		goto C
	}
	ar = E
D:
	if l < k {
		goto E
	}
	as = l
F:
	at = aq
	F = as
	au = ar
	goto h
A:
	aq = f + 1
	goto B
C:
	ar = ap
	goto D
E:
	as = k
	goto F
k:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	bn = base.B2i32(n < o)
	if n < o {
		goto G
	}
	aB = g
H:
	if n < o {
		goto I
	}
	aC = O
J:
	if o < n {
		goto K
	}
	aD = o
L:
	aE = aB
	P = aD
	aF = aC
	goto l
G:
	aB = g + 1
	goto H
I:
	aC = aA
	goto J
K:
	aD = n
	goto L
o:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	bo = base.B2i32(h < r)
	if h < r {
		goto M
	}
	aJ = 1
N:
	if h < r {
		goto O
	}
	aK = Q
P:
	if r < h {
		goto Q
	}
	aL = r
R:
	aM = aK
	R = aL
	aN = aJ
	goto p
M:
	aJ = 2
	goto N
O:
	aK = aG
	goto P
Q:
	aL = h
	goto R
s:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	bq = base.B2i32(s < t)
	if s < t {
		goto S
	}
	aT = j
T:
	if s < t {
		goto U
	}
	aU = Z
V:
	if t < s {
		goto W
	}
	aV = t
X:
	aW = aT
	aa = aV
	aX = aU
	goto t
S:
	aT = j + 1
	goto T
U:
	aU = aS
	goto V
W:
	aV = s
	goto X
x:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	a5 = a3 + 2
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	bs = base.B2i32(x < y)
	if x < y {
		goto Y
	}
	a6 = a2
Z:
	if x < y {
		goto aa
	}
	a7 = A
ab:
	if y < x {
		goto ac
	}
	a8 = y
ad:
	a9 = a8
	d = a7
	af = a6
	goto y
Y:
	a6 = a4
	goto Z
aa:
	a7 = a5
	goto ab
ac:
	a8 = x
	goto ad
z:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(bt)
	*B(p.Add(a, u(C))) = b(a0)
	ba = d - l0
	if ba+1 < 2 {
		goto b
	}
	bb = i(u(ba+-1) >> 1)
	bc = l0 + bb
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	ag = i(*S(p.Add(a, u(d))))
	if ag <= bd {
		goto b
	}
	ah = bd
	ai = d
	ak = bc
	am = bb
	be = ah
	bf = ai
	aj = ak
	al = am
ae:
	*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))) = b(be)
	if al == 0 {
		goto af
	}
	bg = i(u(al+-1) >> 1)
	bh = l0 + bg
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	if bi < ag {
		ah = bi
		ai = aj
		ak = bh
		am = bg
		be = ah
		bf = ai
		aj = ak
		al = am
		goto ae
	}
af:
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(ag)
	goto b
}
func Fn7892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, am, an, ao, q, r, s, ap, aq, t, w, ar, x, y, as, a4 i
	var at, z, A, au, av, C, D, E, aw, F, g, ax, ay, G, H, az i
	var I, h, aA, aB, J, K, aC, aD, d, L, N, aE, aF, O, P, aG i
	var Q, R, aH, a5, aI, T, U, aJ, V, j, k, e, aK, W, X, aL i
	var Y, l, aM, aN, Z, aa, n, c, aO, f, a6, aP, aQ, aR, aS, aT i
	var aU, ae, o, af, ag, ah, ai, aj, ak, aV, ab, aW, aX, aY, aZ, a0 i
	var a1, a2, al, a3, ac i
	_ = a6
	ad = 1
	switch l1 - l0 {
	case 0, 1:
		ac = ad
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if aa < Z {
		goto h
	}
	n = aa
i:
	c = i(*S(p.Add(a, u(l0))))
	if c < n {
		goto j
	}
	aO = c
k:
	*B(p.Add(a, v(u(l0))+2)) = b(aO)
	if Z < aa {
		goto l
	}
	f = aa
m:
	a6 = base.B2i32(c < f)
	if c < f {
		goto n
	}
	aP = f
o:
	*B(p.Add(a, u(l0))) = b(aP)
	if n < c {
		goto p
	}
	aQ = c
q:
	if c < f {
		goto r
	}
	aR = aQ
s:
	*B(p.Add(a, v(u(l0))+1)) = b(aR)
	aS = l0 + 3
	if aS == l1 {
		ac = ad
		goto a
	}
	aT = 0
	ae = l0 + 2
	af = aS
	ah = aT
	aj = aT
	aU = ae
	o = af
	ag = ah
	ai = aj
t:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if aV <= ak {
		a2 = ai
		goto b
	}
	ab = ag
	aW = aV
u:
	aX = l0 + ab
	*B(p.Add(a, base.MemoryEA(m, v(u(aX+3)), 0, 1))) = b(aW)
	if ab != -2 {
		goto v
	}
	a0 = l0
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(ak)
	a1 = ai + 1
	if a1 != 8 {
		a2 = a1
		goto b
	}
	return base.B2i32(o+1 == l1)
a:
	return ac
g:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if K < J {
		goto x
	}
	aC = K
y:
	*B(p.Add(a, v(u(l0))+1)) = b(aC)
	if J < K {
		goto z
	}
	aD = K
A:
	*B(p.Add(a, u(l0))) = b(aD)
	d = l1 + -1
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if N < L {
		goto B
	}
	aE = N
C:
	*B(p.Add(a, u(d))) = b(aE)
	if L < N {
		goto D
	}
	aF = N
E:
	*B(p.Add(a, v(u(l0))+3)) = b(aF)
	O = i(*S(p.Add(a, u(d))))
	P = i(*S(p.Add(a, v(u(l0))+2)))
	if P < O {
		goto F
	}
	aG = P
G:
	*B(p.Add(a, u(d))) = b(aG)
	if O < P {
		goto H
	}
	Q = P
I:
	R = i(*S(p.Add(a, v(u(l0))+3)))
	if R < Q {
		goto J
	}
	aH = R
K:
	*B(p.Add(a, v(u(l0))+3)) = b(aH)
	a5 = i(*B(p.Add(a, v(u(l0))+2)))
	if Q < R {
		goto L
	}
	aI = R
M:
	*B(p.Add(a, v(u(l0))+2)) = b(aI)
	T = i(*S(p.Add(a, v(u(l0))+1)))
	U = i(*S(p.Add(a, u(d))))
	if U < T {
		goto N
	}
	aJ = U
O:
	*B(p.Add(a, u(d))) = b(aJ)
	V = i(*S(p.Add(a, v(u(l0))+3)))
	j = i(*S(p.Add(a, u(l0))))
	if j < V {
		goto P
	}
	k = j
Q:
	if T < U {
		goto R
	}
	e = U
S:
	if e < k {
		goto T
	}
	aK = e
U:
	*B(p.Add(a, v(u(l0))+3)) = b(aK)
	W = i(*S(p.Add(a, v(u(l0))+2)))
	if V < j {
		goto V
	}
	X = j
W:
	if X < W {
		goto X
	}
	aL = W
Y:
	*B(p.Add(a, u(l0))) = b(aL)
	if k < e {
		goto Z
	}
	Y = e
aa:
	if W < X {
		goto ab
	}
	l = W
ac:
	if l < Y {
		goto ad
	}
	aM = l
ae:
	*B(p.Add(a, v(u(l0))+2)) = b(aM)
	if Y < l {
		goto af
	}
	aN = l
ag:
	*B(p.Add(a, v(u(l0))+1)) = b(aN)
	return 1
f:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if A < z {
		goto ah
	}
	au = A
ai:
	*B(p.Add(a, v(u(l0))+2)) = b(au)
	if z < A {
		goto aj
	}
	av = A
ak:
	*B(p.Add(a, u(l0))) = b(av)
	C = l1 + -1
	D = i(*S(p.Add(a, v(u(l0))+1)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if E < D {
		goto al
	}
	aw = E
am:
	*B(p.Add(a, u(C))) = b(aw)
	F = i(*S(p.Add(a, u(l0))))
	if D < E {
		goto an
	}
	g = E
ao:
	if g < F {
		goto ap
	}
	ax = g
aq:
	*B(p.Add(a, v(u(l0))+1)) = b(ax)
	if F < g {
		goto ar
	}
	ay = g
as:
	*B(p.Add(a, u(l0))) = b(ay)
	G = i(*S(p.Add(a, v(u(l0))+2)))
	H = i(*S(p.Add(a, u(C))))
	if H < G {
		goto at
	}
	az = H
au:
	*B(p.Add(a, u(C))) = b(az)
	I = i(*S(p.Add(a, v(u(l0))+1)))
	if G < H {
		goto av
	}
	h = H
aw:
	if h < I {
		goto ax
	}
	aA = h
ay:
	*B(p.Add(a, v(u(l0))+2)) = b(aA)
	if I < h {
		goto az
	}
	aB = h
aA:
	*B(p.Add(a, v(u(l0))+1)) = b(aB)
	return 1
e:
	q = l1 + -1
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if s < r {
		goto aB
	}
	ap = s
aC:
	*B(p.Add(a, u(q))) = b(ap)
	if r < s {
		goto aD
	}
	aq = s
aE:
	*B(p.Add(a, v(u(l0))+1)) = b(aq)
	t = i(*S(p.Add(a, u(q))))
	w = i(*S(p.Add(a, u(l0))))
	if w < t {
		goto aF
	}
	ar = w
aG:
	*B(p.Add(a, u(q))) = b(ar)
	if t < w {
		goto aH
	}
	x = w
aI:
	y = i(*S(p.Add(a, v(u(l0))+1)))
	if y < x {
		goto aJ
	}
	as = y
aK:
	*B(p.Add(a, v(u(l0))+1)) = b(as)
	a4 = i(*B(p.Add(a, u(l0))))
	if x < y {
		goto aL
	}
	at = y
aM:
	*B(p.Add(a, u(l0))) = b(at)
	return 1
d:
	am = l1 + -1
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ao <= an {
		ac = ad
		goto a
	}
	*B(p.Add(a, u(l0))) = b(an)
	*B(p.Add(a, u(am))) = b(ao)
	return 1
aB:
	ap = r
	goto aC
aD:
	aq = r
	goto aE
aF:
	ar = t
	goto aG
aH:
	x = t
	goto aI
aJ:
	as = x
	goto aK
aL:
	at = a4
	goto aM
ah:
	au = z
	goto ai
aj:
	av = z
	goto ak
al:
	aw = D
	goto am
an:
	g = D
	goto ao
ap:
	ax = F
	goto aq
ar:
	ay = F
	goto as
at:
	az = G
	goto au
av:
	h = G
	goto aw
ax:
	aA = I
	goto ay
az:
	aB = I
	goto aA
x:
	aC = J
	goto y
z:
	aD = J
	goto A
B:
	aE = L
	goto C
D:
	aF = L
	goto E
F:
	aG = O
	goto G
H:
	Q = O
	goto I
J:
	aH = Q
	goto K
L:
	aI = a5
	goto M
N:
	aJ = T
	goto O
P:
	k = V
	goto Q
R:
	e = T
	goto S
T:
	aK = k
	goto U
V:
	X = V
	goto W
X:
	aL = j
	goto Y
Z:
	Y = k
	goto aa
ab:
	l = X
	goto ac
ad:
	aM = Y
	goto ae
af:
	aN = e
	goto ag
h:
	n = Z
	goto i
j:
	aO = n
	goto k
l:
	f = Z
	goto m
n:
	aP = c
	goto o
p:
	aQ = n
	goto q
r:
	aR = f
	goto s
aN:
	ac = al
	goto a
b:
	al = 1
	a3 = o + al
	if a3 != l1 {
		ae = o
		af = a3
		ah = ag + al
		aj = a2
		aU = ae
		o = af
		ag = ah
		ai = aj
		goto t
	}
	goto aN
c:
	a0 = l0 + aY + 3
	goto w
v:
	aY = ab + -1
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aX+1)), 0, 1))))
	if ak < aZ {
		ab = aY
		aW = aZ
		goto u
	}
	goto c
	goto c
}
func Fn7897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, aj, ak, al, o, q, r, am, an, s, t, ao, w, x, ap, a2 i
	var aq, y, z, ar, as, A, B, C, at, D, f, au, av, E, F, aw i
	var G, g, ax, ay, H, J, az, aA, c, K, L, aB, aC, N, O, aD i
	var P, Q, aE, a3, aF, R, S, aG, T, h, j, d, aH, U, V, aI i
	var W, k, aJ, aK, X, Y, l, b, aL, e, a4, aM, aN, aO, aP, aQ i
	var aR, ac, n, ad, ae, af, ag, ah, ai, aS, Z, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, aa i
	_ = a4
	ab = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		aa = ab
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Y < X {
		goto h
	}
	l = Y
i:
	b = *I(p.Add(a, u(l0)))
	if b < l {
		goto j
	}
	aL = b
k:
	*I(p.Add(a, v(u(l0))+8)) = aL
	if X < Y {
		goto l
	}
	e = Y
m:
	a4 = base.B2i32(b < e)
	if b < e {
		goto n
	}
	aM = e
o:
	*I(p.Add(a, u(l0))) = aM
	if l < b {
		goto p
	}
	aN = b
q:
	if b < e {
		goto r
	}
	aO = aN
s:
	*I(p.Add(a, v(u(l0))+4)) = aO
	aP = l0 + 12
	if aP == l1 {
		aa = ab
		goto a
	}
	aQ = 8
	ac = l0 + aQ
	ad = aP
	af = 0
	ah = aQ
	aR = ac
	n = ad
	ae = af
	ag = ah
t:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if aS <= ai {
		aZ = ae
		goto b
	}
	Z = ag
	aT = aS
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Z+4)), 0, 4))) = aT
	if Z != 0 {
		goto v
	}
	aX = l0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = ai
	aY = ae + 1
	if aY != 8 {
		aZ = aY
		goto b
	}
	return base.B2i32(n+4 == l1)
a:
	return aa
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if J < H {
		goto x
	}
	az = J
y:
	*I(p.Add(a, v(u(l0))+4)) = az
	if H < J {
		goto z
	}
	aA = J
A:
	*I(p.Add(a, u(l0))) = aA
	c = l1 + -4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L < K {
		goto B
	}
	aB = L
C:
	*I(p.Add(a, u(c))) = aB
	if K < L {
		goto D
	}
	aC = L
E:
	*I(p.Add(a, v(u(l0))+12)) = aC
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(l0))+8))
	if O < N {
		goto F
	}
	aD = O
G:
	*I(p.Add(a, u(c))) = aD
	if N < O {
		goto H
	}
	P = O
I:
	Q = *I(p.Add(a, v(u(l0))+12))
	if Q < P {
		goto J
	}
	aE = Q
K:
	*I(p.Add(a, v(u(l0))+12)) = aE
	a3 = *I(p.Add(a, v(u(l0))+8))
	if P < Q {
		goto L
	}
	aF = Q
M:
	*I(p.Add(a, v(u(l0))+8)) = aF
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(c)))
	if S < R {
		goto N
	}
	aG = S
O:
	*I(p.Add(a, u(c))) = aG
	T = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, u(l0)))
	if h < T {
		goto P
	}
	j = h
Q:
	if R < S {
		goto R
	}
	d = S
S:
	if d < j {
		goto T
	}
	aH = d
U:
	*I(p.Add(a, v(u(l0))+12)) = aH
	U = *I(p.Add(a, v(u(l0))+8))
	if T < h {
		goto V
	}
	V = h
W:
	if V < U {
		goto X
	}
	aI = U
Y:
	*I(p.Add(a, u(l0))) = aI
	if j < d {
		goto Z
	}
	W = d
aa:
	if U < V {
		goto ab
	}
	k = U
ac:
	if k < W {
		goto ad
	}
	aJ = k
ae:
	*I(p.Add(a, v(u(l0))+8)) = aJ
	if W < k {
		goto af
	}
	aK = k
ag:
	*I(p.Add(a, v(u(l0))+4)) = aK
	return 1
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if z < y {
		goto ah
	}
	ar = z
ai:
	*I(p.Add(a, v(u(l0))+8)) = ar
	if y < z {
		goto aj
	}
	as = z
ak:
	*I(p.Add(a, u(l0))) = as
	A = l1 + -4
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C < B {
		goto al
	}
	at = C
am:
	*I(p.Add(a, u(A))) = at
	D = *I(p.Add(a, u(l0)))
	if B < C {
		goto an
	}
	f = C
ao:
	if f < D {
		goto ap
	}
	au = f
aq:
	*I(p.Add(a, v(u(l0))+4)) = au
	if D < f {
		goto ar
	}
	av = f
as:
	*I(p.Add(a, u(l0))) = av
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, u(A)))
	if F < E {
		goto at
	}
	aw = F
au:
	*I(p.Add(a, u(A))) = aw
	G = *I(p.Add(a, v(u(l0))+4))
	if E < F {
		goto av
	}
	g = F
aw:
	if g < G {
		goto ax
	}
	ax = g
ay:
	*I(p.Add(a, v(u(l0))+8)) = ax
	if G < g {
		goto az
	}
	ay = g
aA:
	*I(p.Add(a, v(u(l0))+4)) = ay
	return 1
e:
	o = l1 + -4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if r < q {
		goto aB
	}
	am = r
aC:
	*I(p.Add(a, u(o))) = am
	if q < r {
		goto aD
	}
	an = r
aE:
	*I(p.Add(a, v(u(l0))+4)) = an
	s = *I(p.Add(a, u(o)))
	t = *I(p.Add(a, u(l0)))
	if t < s {
		goto aF
	}
	ao = t
aG:
	*I(p.Add(a, u(o))) = ao
	if s < t {
		goto aH
	}
	w = t
aI:
	x = *I(p.Add(a, v(u(l0))+4))
	if x < w {
		goto aJ
	}
	ap = x
aK:
	*I(p.Add(a, v(u(l0))+4)) = ap
	a2 = *I(p.Add(a, u(l0)))
	if w < x {
		goto aL
	}
	aq = x
aM:
	*I(p.Add(a, u(l0))) = aq
	return 1
d:
	aj = l1 + -4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if al <= ak {
		aa = ab
		goto a
	}
	*I(p.Add(a, u(l0))) = ak
	*I(p.Add(a, u(aj))) = al
	return 1
aB:
	am = q
	goto aC
aD:
	an = q
	goto aE
aF:
	ao = s
	goto aG
aH:
	w = s
	goto aI
aJ:
	ap = w
	goto aK
aL:
	aq = a2
	goto aM
ah:
	ar = y
	goto ai
aj:
	as = y
	goto ak
al:
	at = B
	goto am
an:
	f = B
	goto ao
ap:
	au = D
	goto aq
ar:
	av = D
	goto as
at:
	aw = E
	goto au
av:
	g = E
	goto aw
ax:
	ax = G
	goto ay
az:
	ay = G
	goto aA
x:
	az = H
	goto y
z:
	aA = H
	goto A
B:
	aB = K
	goto C
D:
	aC = K
	goto E
F:
	aD = N
	goto G
H:
	P = N
	goto I
J:
	aE = P
	goto K
L:
	aF = a3
	goto M
N:
	aG = R
	goto O
P:
	j = T
	goto Q
R:
	d = R
	goto S
T:
	aH = j
	goto U
V:
	V = T
	goto W
X:
	aI = h
	goto Y
Z:
	W = j
	goto aa
ab:
	k = V
	goto ac
ad:
	aJ = W
	goto ae
af:
	aK = d
	goto ag
h:
	l = X
	goto i
j:
	aL = l
	goto k
l:
	e = X
	goto m
n:
	aM = b
	goto o
p:
	aN = l
	goto q
r:
	aO = e
	goto s
aN:
	aa = 1
	goto a
b:
	a0 = 4
	a1 = n + a0
	if a1 != l1 {
		ac = n
		ad = a1
		af = aZ
		ah = ag + a0
		aR = ac
		n = ad
		ae = af
		ag = ah
		goto t
	}
	goto aN
c:
	aX = aV + 4
	goto w
v:
	aU = Z + -4
	aV = aU + l0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if ai < aW {
		Z = aU
		aT = aW
		goto u
	}
	goto c
	goto c
}
func Fn7902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, aj, ak, al, o, q, r, am, an, s, t, ao, w, x, ap, a2 i
	var aq, y, z, ar, as, A, B, C, at, D, f, au, av, E, F, aw i
	var G, g, ax, ay, H, J, az, aA, c, K, L, aB, aC, N, O, aD i
	var P, Q, aE, a3, aF, R, S, aG, T, h, j, d, aH, U, V, aI i
	var W, k, aJ, aK, X, Y, l, b, aL, e, a4, aM, aN, aO, aP, aQ i
	var aR, ac, n, ad, ae, af, ag, ah, ai, aS, Z, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, aa i
	_ = a4
	ab = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		aa = ab
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(Y) < u(X) {
		goto h
	}
	l = Y
i:
	b = *I(p.Add(a, u(l0)))
	if u(b) < u(l) {
		goto j
	}
	aL = b
k:
	*I(p.Add(a, v(u(l0))+8)) = aL
	if u(X) < u(Y) {
		goto l
	}
	e = Y
m:
	a4 = base.B2i32(u(b) < u(e))
	if u(b) < u(e) {
		goto n
	}
	aM = e
o:
	*I(p.Add(a, u(l0))) = aM
	if u(l) < u(b) {
		goto p
	}
	aN = b
q:
	if u(b) < u(e) {
		goto r
	}
	aO = aN
s:
	*I(p.Add(a, v(u(l0))+4)) = aO
	aP = l0 + 12
	if aP == l1 {
		aa = ab
		goto a
	}
	aQ = 8
	ac = l0 + aQ
	ad = aP
	af = 0
	ah = aQ
	aR = ac
	n = ad
	ae = af
	ag = ah
t:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if u(aS) <= u(ai) {
		aZ = ae
		goto b
	}
	Z = ag
	aT = aS
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Z+4)), 0, 4))) = aT
	if Z != 0 {
		goto v
	}
	aX = l0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = ai
	aY = ae + 1
	if aY != 8 {
		aZ = aY
		goto b
	}
	return base.B2i32(n+4 == l1)
a:
	return aa
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(J) < u(H) {
		goto x
	}
	az = J
y:
	*I(p.Add(a, v(u(l0))+4)) = az
	if u(H) < u(J) {
		goto z
	}
	aA = J
A:
	*I(p.Add(a, u(l0))) = aA
	c = l1 + -4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(L) < u(K) {
		goto B
	}
	aB = L
C:
	*I(p.Add(a, u(c))) = aB
	if u(K) < u(L) {
		goto D
	}
	aC = L
E:
	*I(p.Add(a, v(u(l0))+12)) = aC
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(l0))+8))
	if u(O) < u(N) {
		goto F
	}
	aD = O
G:
	*I(p.Add(a, u(c))) = aD
	if u(N) < u(O) {
		goto H
	}
	P = O
I:
	Q = *I(p.Add(a, v(u(l0))+12))
	if u(Q) < u(P) {
		goto J
	}
	aE = Q
K:
	*I(p.Add(a, v(u(l0))+12)) = aE
	a3 = *I(p.Add(a, v(u(l0))+8))
	if u(P) < u(Q) {
		goto L
	}
	aF = Q
M:
	*I(p.Add(a, v(u(l0))+8)) = aF
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(c)))
	if u(S) < u(R) {
		goto N
	}
	aG = S
O:
	*I(p.Add(a, u(c))) = aG
	T = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, u(l0)))
	if u(h) < u(T) {
		goto P
	}
	j = h
Q:
	if u(R) < u(S) {
		goto R
	}
	d = S
S:
	if u(d) < u(j) {
		goto T
	}
	aH = d
U:
	*I(p.Add(a, v(u(l0))+12)) = aH
	U = *I(p.Add(a, v(u(l0))+8))
	if u(T) < u(h) {
		goto V
	}
	V = h
W:
	if u(V) < u(U) {
		goto X
	}
	aI = U
Y:
	*I(p.Add(a, u(l0))) = aI
	if u(j) < u(d) {
		goto Z
	}
	W = d
aa:
	if u(U) < u(V) {
		goto ab
	}
	k = U
ac:
	if u(k) < u(W) {
		goto ad
	}
	aJ = k
ae:
	*I(p.Add(a, v(u(l0))+8)) = aJ
	if u(W) < u(k) {
		goto af
	}
	aK = k
ag:
	*I(p.Add(a, v(u(l0))+4)) = aK
	return 1
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(z) < u(y) {
		goto ah
	}
	ar = z
ai:
	*I(p.Add(a, v(u(l0))+8)) = ar
	if u(y) < u(z) {
		goto aj
	}
	as = z
ak:
	*I(p.Add(a, u(l0))) = as
	A = l1 + -4
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(C) < u(B) {
		goto al
	}
	at = C
am:
	*I(p.Add(a, u(A))) = at
	D = *I(p.Add(a, u(l0)))
	if u(B) < u(C) {
		goto an
	}
	f = C
ao:
	if u(f) < u(D) {
		goto ap
	}
	au = f
aq:
	*I(p.Add(a, v(u(l0))+4)) = au
	if u(D) < u(f) {
		goto ar
	}
	av = f
as:
	*I(p.Add(a, u(l0))) = av
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, u(A)))
	if u(F) < u(E) {
		goto at
	}
	aw = F
au:
	*I(p.Add(a, u(A))) = aw
	G = *I(p.Add(a, v(u(l0))+4))
	if u(E) < u(F) {
		goto av
	}
	g = F
aw:
	if u(g) < u(G) {
		goto ax
	}
	ax = g
ay:
	*I(p.Add(a, v(u(l0))+8)) = ax
	if u(G) < u(g) {
		goto az
	}
	ay = g
aA:
	*I(p.Add(a, v(u(l0))+4)) = ay
	return 1
e:
	o = l1 + -4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(r) < u(q) {
		goto aB
	}
	am = r
aC:
	*I(p.Add(a, u(o))) = am
	if u(q) < u(r) {
		goto aD
	}
	an = r
aE:
	*I(p.Add(a, v(u(l0))+4)) = an
	s = *I(p.Add(a, u(o)))
	t = *I(p.Add(a, u(l0)))
	if u(t) < u(s) {
		goto aF
	}
	ao = t
aG:
	*I(p.Add(a, u(o))) = ao
	if u(s) < u(t) {
		goto aH
	}
	w = t
aI:
	x = *I(p.Add(a, v(u(l0))+4))
	if u(x) < u(w) {
		goto aJ
	}
	ap = x
aK:
	*I(p.Add(a, v(u(l0))+4)) = ap
	a2 = *I(p.Add(a, u(l0)))
	if u(w) < u(x) {
		goto aL
	}
	aq = x
aM:
	*I(p.Add(a, u(l0))) = aq
	return 1
d:
	aj = l1 + -4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(al) <= u(ak) {
		aa = ab
		goto a
	}
	*I(p.Add(a, u(l0))) = ak
	*I(p.Add(a, u(aj))) = al
	return 1
aB:
	am = q
	goto aC
aD:
	an = q
	goto aE
aF:
	ao = s
	goto aG
aH:
	w = s
	goto aI
aJ:
	ap = w
	goto aK
aL:
	aq = a2
	goto aM
ah:
	ar = y
	goto ai
aj:
	as = y
	goto ak
al:
	at = B
	goto am
an:
	f = B
	goto ao
ap:
	au = D
	goto aq
ar:
	av = D
	goto as
at:
	aw = E
	goto au
av:
	g = E
	goto aw
ax:
	ax = G
	goto ay
az:
	ay = G
	goto aA
x:
	az = H
	goto y
z:
	aA = H
	goto A
B:
	aB = K
	goto C
D:
	aC = K
	goto E
F:
	aD = N
	goto G
H:
	P = N
	goto I
J:
	aE = P
	goto K
L:
	aF = a3
	goto M
N:
	aG = R
	goto O
P:
	j = T
	goto Q
R:
	d = R
	goto S
T:
	aH = j
	goto U
V:
	V = T
	goto W
X:
	aI = h
	goto Y
Z:
	W = j
	goto aa
ab:
	k = V
	goto ac
ad:
	aJ = W
	goto ae
af:
	aK = d
	goto ag
h:
	l = X
	goto i
j:
	aL = l
	goto k
l:
	e = X
	goto m
n:
	aM = b
	goto o
p:
	aN = l
	goto q
r:
	aO = e
	goto s
aN:
	aa = 1
	goto a
b:
	a0 = 4
	a1 = n + a0
	if a1 != l1 {
		ac = n
		ad = a1
		af = aZ
		ah = ag + a0
		aR = ac
		n = ad
		ae = af
		ag = ah
		goto t
	}
	goto aN
c:
	aX = aV + 4
	goto w
v:
	aU = Z + -4
	aV = aU + l0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if u(ai) < u(aW) {
		Z = aU
		aT = aW
		goto u
	}
	goto c
	goto c
}
func Fn7907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, aj, ak, al, o, q, r, am, an, s, t, ao, w, x, ap, a2 i
	var aq, y, z, ar, as, A, B, C, at, D, f, au, av, E, F, aw i
	var G, g, ax, ay, H, J, az, aA, c, K, L, aB, aC, N, O, aD i
	var P, Q, aE, a3, aF, R, S, aG, T, h, j, d, aH, U, V, aI i
	var W, k, aJ, aK, X, Y, l, b, aL, e, a4, aM, aN, aO, aP, aQ i
	var aR, ac, n, ad, ae, af, ag, ah, ai, aS, Z, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, aa i
	_ = a4
	ab = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		aa = ab
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(Y) < u(X) {
		goto h
	}
	l = Y
i:
	b = *I(p.Add(a, u(l0)))
	if u(b) < u(l) {
		goto j
	}
	aL = b
k:
	*I(p.Add(a, v(u(l0))+8)) = aL
	if u(X) < u(Y) {
		goto l
	}
	e = Y
m:
	a4 = base.B2i32(u(b) < u(e))
	if u(b) < u(e) {
		goto n
	}
	aM = e
o:
	*I(p.Add(a, u(l0))) = aM
	if u(l) < u(b) {
		goto p
	}
	aN = b
q:
	if u(b) < u(e) {
		goto r
	}
	aO = aN
s:
	*I(p.Add(a, v(u(l0))+4)) = aO
	aP = l0 + 12
	if aP == l1 {
		aa = ab
		goto a
	}
	aQ = 8
	ac = l0 + aQ
	ad = aP
	af = 0
	ah = aQ
	aR = ac
	n = ad
	ae = af
	ag = ah
t:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if u(aS) <= u(ai) {
		aZ = ae
		goto b
	}
	Z = ag
	aT = aS
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Z+4)), 0, 4))) = aT
	if Z != 0 {
		goto v
	}
	aX = l0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = ai
	aY = ae + 1
	if aY != 8 {
		aZ = aY
		goto b
	}
	return base.B2i32(n+4 == l1)
a:
	return aa
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(J) < u(H) {
		goto x
	}
	az = J
y:
	*I(p.Add(a, v(u(l0))+4)) = az
	if u(H) < u(J) {
		goto z
	}
	aA = J
A:
	*I(p.Add(a, u(l0))) = aA
	c = l1 + -4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(L) < u(K) {
		goto B
	}
	aB = L
C:
	*I(p.Add(a, u(c))) = aB
	if u(K) < u(L) {
		goto D
	}
	aC = L
E:
	*I(p.Add(a, v(u(l0))+12)) = aC
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(l0))+8))
	if u(O) < u(N) {
		goto F
	}
	aD = O
G:
	*I(p.Add(a, u(c))) = aD
	if u(N) < u(O) {
		goto H
	}
	P = O
I:
	Q = *I(p.Add(a, v(u(l0))+12))
	if u(Q) < u(P) {
		goto J
	}
	aE = Q
K:
	*I(p.Add(a, v(u(l0))+12)) = aE
	a3 = *I(p.Add(a, v(u(l0))+8))
	if u(P) < u(Q) {
		goto L
	}
	aF = Q
M:
	*I(p.Add(a, v(u(l0))+8)) = aF
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(c)))
	if u(S) < u(R) {
		goto N
	}
	aG = S
O:
	*I(p.Add(a, u(c))) = aG
	T = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, u(l0)))
	if u(h) < u(T) {
		goto P
	}
	j = h
Q:
	if u(R) < u(S) {
		goto R
	}
	d = S
S:
	if u(d) < u(j) {
		goto T
	}
	aH = d
U:
	*I(p.Add(a, v(u(l0))+12)) = aH
	U = *I(p.Add(a, v(u(l0))+8))
	if u(T) < u(h) {
		goto V
	}
	V = h
W:
	if u(V) < u(U) {
		goto X
	}
	aI = U
Y:
	*I(p.Add(a, u(l0))) = aI
	if u(j) < u(d) {
		goto Z
	}
	W = d
aa:
	if u(U) < u(V) {
		goto ab
	}
	k = U
ac:
	if u(k) < u(W) {
		goto ad
	}
	aJ = k
ae:
	*I(p.Add(a, v(u(l0))+8)) = aJ
	if u(W) < u(k) {
		goto af
	}
	aK = k
ag:
	*I(p.Add(a, v(u(l0))+4)) = aK
	return 1
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(z) < u(y) {
		goto ah
	}
	ar = z
ai:
	*I(p.Add(a, v(u(l0))+8)) = ar
	if u(y) < u(z) {
		goto aj
	}
	as = z
ak:
	*I(p.Add(a, u(l0))) = as
	A = l1 + -4
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(C) < u(B) {
		goto al
	}
	at = C
am:
	*I(p.Add(a, u(A))) = at
	D = *I(p.Add(a, u(l0)))
	if u(B) < u(C) {
		goto an
	}
	f = C
ao:
	if u(f) < u(D) {
		goto ap
	}
	au = f
aq:
	*I(p.Add(a, v(u(l0))+4)) = au
	if u(D) < u(f) {
		goto ar
	}
	av = f
as:
	*I(p.Add(a, u(l0))) = av
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, u(A)))
	if u(F) < u(E) {
		goto at
	}
	aw = F
au:
	*I(p.Add(a, u(A))) = aw
	G = *I(p.Add(a, v(u(l0))+4))
	if u(E) < u(F) {
		goto av
	}
	g = F
aw:
	if u(g) < u(G) {
		goto ax
	}
	ax = g
ay:
	*I(p.Add(a, v(u(l0))+8)) = ax
	if u(G) < u(g) {
		goto az
	}
	ay = g
aA:
	*I(p.Add(a, v(u(l0))+4)) = ay
	return 1
e:
	o = l1 + -4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(r) < u(q) {
		goto aB
	}
	am = r
aC:
	*I(p.Add(a, u(o))) = am
	if u(q) < u(r) {
		goto aD
	}
	an = r
aE:
	*I(p.Add(a, v(u(l0))+4)) = an
	s = *I(p.Add(a, u(o)))
	t = *I(p.Add(a, u(l0)))
	if u(t) < u(s) {
		goto aF
	}
	ao = t
aG:
	*I(p.Add(a, u(o))) = ao
	if u(s) < u(t) {
		goto aH
	}
	w = t
aI:
	x = *I(p.Add(a, v(u(l0))+4))
	if u(x) < u(w) {
		goto aJ
	}
	ap = x
aK:
	*I(p.Add(a, v(u(l0))+4)) = ap
	a2 = *I(p.Add(a, u(l0)))
	if u(w) < u(x) {
		goto aL
	}
	aq = x
aM:
	*I(p.Add(a, u(l0))) = aq
	return 1
d:
	aj = l1 + -4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(al) <= u(ak) {
		aa = ab
		goto a
	}
	*I(p.Add(a, u(l0))) = ak
	*I(p.Add(a, u(aj))) = al
	return 1
aB:
	am = q
	goto aC
aD:
	an = q
	goto aE
aF:
	ao = s
	goto aG
aH:
	w = s
	goto aI
aJ:
	ap = w
	goto aK
aL:
	aq = a2
	goto aM
ah:
	ar = y
	goto ai
aj:
	as = y
	goto ak
al:
	at = B
	goto am
an:
	f = B
	goto ao
ap:
	au = D
	goto aq
ar:
	av = D
	goto as
at:
	aw = E
	goto au
av:
	g = E
	goto aw
ax:
	ax = G
	goto ay
az:
	ay = G
	goto aA
x:
	az = H
	goto y
z:
	aA = H
	goto A
B:
	aB = K
	goto C
D:
	aC = K
	goto E
F:
	aD = N
	goto G
H:
	P = N
	goto I
J:
	aE = P
	goto K
L:
	aF = a3
	goto M
N:
	aG = R
	goto O
P:
	j = T
	goto Q
R:
	d = R
	goto S
T:
	aH = j
	goto U
V:
	V = T
	goto W
X:
	aI = h
	goto Y
Z:
	W = j
	goto aa
ab:
	k = V
	goto ac
ad:
	aJ = W
	goto ae
af:
	aK = d
	goto ag
h:
	l = X
	goto i
j:
	aL = l
	goto k
l:
	e = X
	goto m
n:
	aM = b
	goto o
p:
	aN = l
	goto q
r:
	aO = e
	goto s
aN:
	aa = 1
	goto a
b:
	a0 = 4
	a1 = n + a0
	if a1 != l1 {
		ac = n
		ad = a1
		af = aZ
		ah = ag + a0
		aR = ac
		n = ad
		ae = af
		ag = ah
		goto t
	}
	goto aN
c:
	aX = aV + 4
	goto w
v:
	aU = Z + -4
	aV = aU + l0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if u(ai) < u(aW) {
		Z = aU
		aT = aW
		goto u
	}
	goto c
	goto c
}
func Fn7912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, ak, q, r, c, a3, al, am, an, ad, f, ae, af, ag, ah, ai i
	var s, ao, ap, aq, ar, as, at, au, t i
	var av, aw, w, x, ax, ay, y, z, az, A, B, aA, a4, aB, C, D j
	var aC, aD, E, F, aE, G, g, aF, aG, H, I, aH, K, h, aI, aJ j
	var L, N, aK, aL, O, P, aM, aN, Q, R, aO, S, T, aP, a5, aQ j
	var U, V, aR, W, k, l, d, aS, X, Y, aT, Z, n, aU, aV, aa j
	var ab, o, b, aW, e, aX, aY, aZ, aj, a0, a1, a2 j
	_ = a3
	ac = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		t = ac
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(ab) < v(aa) {
		goto h
	}
	o = ab
i:
	b = *J(p.Add(a, u(l0)))
	if v(b) < v(o) {
		goto j
	}
	aW = b
k:
	*J(p.Add(a, v(u(l0))+16)) = aW
	if v(aa) < v(ab) {
		goto l
	}
	e = ab
m:
	a3 = base.B2i32(v(b) < v(e))
	if v(b) < v(e) {
		goto n
	}
	aX = e
o:
	*J(p.Add(a, u(l0))) = aX
	if v(o) < v(b) {
		goto p
	}
	aY = b
q:
	if v(b) < v(e) {
		goto r
	}
	aZ = aY
s:
	*J(p.Add(a, v(u(l0))+8)) = aZ
	al = l0 + 24
	if al == l1 {
		t = ac
		goto a
	}
	am = 16
	ad = l0 + am
	ae = al
	ag = am
	ai = 0
	an = ad
	f = ae
	af = ag
	ah = ai
t:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	if v(a0) <= v(aj) {
		as = ah
		goto b
	}
	s = af
	a1 = a0
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s+8)), 0, 8))) = a1
	if s != 0 {
		goto v
	}
	aq = l0
w:
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = aj
	ar = ah + 1
	if ar != 8 {
		as = ar
		goto b
	}
	return base.B2i32(f+8 == l1)
a:
	return t
g:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(N) < v(L) {
		goto x
	}
	aK = N
y:
	*J(p.Add(a, v(u(l0))+8)) = aK
	if v(L) < v(N) {
		goto z
	}
	aL = N
A:
	*J(p.Add(a, u(l0))) = aL
	c = l1 + -8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if v(P) < v(O) {
		goto B
	}
	aM = P
C:
	*J(p.Add(a, u(c))) = aM
	if v(O) < v(P) {
		goto D
	}
	aN = P
E:
	*J(p.Add(a, v(u(l0))+24)) = aN
	Q = *J(p.Add(a, u(c)))
	R = *J(p.Add(a, v(u(l0))+16))
	if v(R) < v(Q) {
		goto F
	}
	aO = R
G:
	*J(p.Add(a, u(c))) = aO
	if v(Q) < v(R) {
		goto H
	}
	S = R
I:
	T = *J(p.Add(a, v(u(l0))+24))
	if v(T) < v(S) {
		goto J
	}
	aP = T
K:
	*J(p.Add(a, v(u(l0))+24)) = aP
	a5 = *J(p.Add(a, v(u(l0))+16))
	if v(S) < v(T) {
		goto L
	}
	aQ = T
M:
	*J(p.Add(a, v(u(l0))+16)) = aQ
	U = *J(p.Add(a, v(u(l0))+8))
	V = *J(p.Add(a, u(c)))
	if v(V) < v(U) {
		goto N
	}
	aR = V
O:
	*J(p.Add(a, u(c))) = aR
	W = *J(p.Add(a, v(u(l0))+24))
	k = *J(p.Add(a, u(l0)))
	if v(k) < v(W) {
		goto P
	}
	l = k
Q:
	if v(U) < v(V) {
		goto R
	}
	d = V
S:
	if v(d) < v(l) {
		goto T
	}
	aS = d
U:
	*J(p.Add(a, v(u(l0))+24)) = aS
	X = *J(p.Add(a, v(u(l0))+16))
	if v(W) < v(k) {
		goto V
	}
	Y = k
W:
	if v(Y) < v(X) {
		goto X
	}
	aT = X
Y:
	*J(p.Add(a, u(l0))) = aT
	if v(l) < v(d) {
		goto Z
	}
	Z = d
aa:
	if v(X) < v(Y) {
		goto ab
	}
	n = X
ac:
	if v(n) < v(Z) {
		goto ad
	}
	aU = n
ae:
	*J(p.Add(a, v(u(l0))+16)) = aU
	if v(Z) < v(n) {
		goto af
	}
	aV = n
ag:
	*J(p.Add(a, v(u(l0))+8)) = aV
	return 1
f:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(D) < v(C) {
		goto ah
	}
	aC = D
ai:
	*J(p.Add(a, v(u(l0))+16)) = aC
	if v(C) < v(D) {
		goto aj
	}
	aD = D
ak:
	*J(p.Add(a, u(l0))) = aD
	r = l1 + -8
	E = *J(p.Add(a, v(u(l0))+8))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if v(F) < v(E) {
		goto al
	}
	aE = F
am:
	*J(p.Add(a, u(r))) = aE
	G = *J(p.Add(a, u(l0)))
	if v(E) < v(F) {
		goto an
	}
	g = F
ao:
	if v(g) < v(G) {
		goto ap
	}
	aF = g
aq:
	*J(p.Add(a, v(u(l0))+8)) = aF
	if v(G) < v(g) {
		goto ar
	}
	aG = g
as:
	*J(p.Add(a, u(l0))) = aG
	H = *J(p.Add(a, v(u(l0))+16))
	I = *J(p.Add(a, u(r)))
	if v(I) < v(H) {
		goto at
	}
	aH = I
au:
	*J(p.Add(a, u(r))) = aH
	K = *J(p.Add(a, v(u(l0))+8))
	if v(H) < v(I) {
		goto av
	}
	h = I
aw:
	if v(h) < v(K) {
		goto ax
	}
	aI = h
ay:
	*J(p.Add(a, v(u(l0))+16)) = aI
	if v(K) < v(h) {
		goto az
	}
	aJ = h
aA:
	*J(p.Add(a, v(u(l0))+8)) = aJ
	return 1
e:
	q = l1 + -8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if v(x) < v(w) {
		goto aB
	}
	ax = x
aC:
	*J(p.Add(a, u(q))) = ax
	if v(w) < v(x) {
		goto aD
	}
	ay = x
aE:
	*J(p.Add(a, v(u(l0))+8)) = ay
	y = *J(p.Add(a, u(q)))
	z = *J(p.Add(a, u(l0)))
	if v(z) < v(y) {
		goto aF
	}
	az = z
aG:
	*J(p.Add(a, u(q))) = az
	if v(y) < v(z) {
		goto aH
	}
	A = z
aI:
	B = *J(p.Add(a, v(u(l0))+8))
	if v(B) < v(A) {
		goto aJ
	}
	aA = B
aK:
	*J(p.Add(a, v(u(l0))+8)) = aA
	a4 = *J(p.Add(a, u(l0)))
	if v(A) < v(B) {
		goto aL
	}
	aB = B
aM:
	*J(p.Add(a, u(l0))) = aB
	return 1
d:
	ak = l1 + -8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(aw) <= v(av) {
		t = ac
		goto a
	}
	*J(p.Add(a, u(l0))) = av
	*J(p.Add(a, u(ak))) = aw
	return 1
aB:
	ax = w
	goto aC
aD:
	ay = w
	goto aE
aF:
	az = y
	goto aG
aH:
	A = y
	goto aI
aJ:
	aA = A
	goto aK
aL:
	aB = a4
	goto aM
ah:
	aC = C
	goto ai
aj:
	aD = C
	goto ak
al:
	aE = E
	goto am
an:
	g = E
	goto ao
ap:
	aF = G
	goto aq
ar:
	aG = G
	goto as
at:
	aH = H
	goto au
av:
	h = H
	goto aw
ax:
	aI = K
	goto ay
az:
	aJ = K
	goto aA
x:
	aK = L
	goto y
z:
	aL = L
	goto A
B:
	aM = O
	goto C
D:
	aN = O
	goto E
F:
	aO = Q
	goto G
H:
	S = Q
	goto I
J:
	aP = S
	goto K
L:
	aQ = a5
	goto M
N:
	aR = U
	goto O
P:
	l = W
	goto Q
R:
	d = U
	goto S
T:
	aS = l
	goto U
V:
	Y = W
	goto W
X:
	aT = k
	goto Y
Z:
	Z = l
	goto aa
ab:
	n = Y
	goto ac
ad:
	aU = Z
	goto ae
af:
	aV = d
	goto ag
h:
	o = aa
	goto i
j:
	aW = o
	goto k
l:
	e = aa
	goto m
n:
	aX = b
	goto o
p:
	aY = o
	goto q
r:
	aZ = e
	goto s
aN:
	t = 1
	goto a
b:
	at = 8
	au = f + at
	if au != l1 {
		ad = f
		ae = au
		ag = af + at
		ai = as
		an = ad
		f = ae
		af = ag
		ah = ai
		goto t
	}
	goto aN
c:
	aq = ap + 8
	goto w
v:
	ao = s + -8
	ap = ao + l0
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	if v(aj) < v(a2) {
		s = ao
		a1 = a2
		goto u
	}
	goto c
	goto c
}
func Fn9491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, f, aC, aD, Z, aa, bo, aE, n, aF, bp, aG, aH, aI, am, o i
	var ab, y, ac, z, aJ, aK, an, A, C, D, E, aL, ao, ad, q, F i
	var G, ae, aM, aN, ap, H, K, L, N, aO, O, g, P, aP, aQ, r i
	var bq, af, s, Q, aq, ar, as, aR, aS, aT, aU, aV, at, aW, aX, aY i
	var aZ, a0, h, b, k, c, au, br, R, a1, a2, S, bs, T, a3, a4 i
	var U, bt, V, a5, a6, a7, W, bu, a8, l, d, e, bv, ag, av, bw i
	var a9, ba, bb, aw, ax, ah, t, w, ai, bc, bx, bd, X, ay, x, be i
	var bf, az, by, bg, bh, bi, aj, bj, ak, bk, aA, bz, bl, bm, Y, bA i
	var bB, aB i
	var al j
	_ = bq
	bn = m.G0
	f = bn - 1056
	m.G0 = f
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+1048)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(f+1040)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1032, 8))) = al
	*J(p.Add(a, v(u(f))+1024)) = al
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aC != 0 {
		goto m
	}
	aH = 0
n:
	aI = 1
	O = -1
	g = aH
	P = -1
	aP = aI
	aQ = aI
o:
	r = 1
	bq = base.B2i32(u(O+r) < u(P+r))
	if u(O+r) < u(P+r) {
		goto p
	}
	af = aQ
q:
	if u(O+r) < u(P+r) {
		goto r
	}
	s = O
s:
	Q = s + 1
	aq = 0
	if Q == aq {
		at = aq
		goto h
	}
	ar = l1
	as = l1 + af
	aR = Q
t:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if aS != aT {
		goto u
	}
	aU = 1
	aV = aR + -1
	if aV != 0 {
		ar = ar + aU
		as = as + aU
		aR = aV
		goto t
	}
	at = aq
h:
	if at == 0 {
		goto v
	}
	aW = g + (s ^ -1)
	if u(aW) < u(s) {
		goto w
	}
	aX = aW
x:
	aY = aX + 1
	aZ = 0
y:
	a0 = 1
	h = g | 63
	b = l0
	k = 0
	c = l0
c:
	if u(g) <= u(b-c) {
		x = b
		goto i
	}
	au = 0
	if b&3 == au {
		goto j
	}
	if h == 0 {
		goto j
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if br != 0 {
		goto z
	}
	t = b
	w = h
b:
	ai = t
	bc = w
A:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bx != 0 {
		goto B
	}
	X = ai
C:
	if X != 0 {
		goto D
	}
	ay = b + h
E:
	if X == 0 {
		x = ay
		goto i
	}
	if u(X-c) < u(g) {
		aB = au
		goto d
	}
	x = ay
i:
	be = 0
	bf = c + g
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf+-1)), 0, 1))))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f+1024+i(u(az)>>3)&28)), 0, 4)))
	if i(u(by)>>(uint(az)%32))&1 == be {
		b = x
		k = be
		c = bf
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f+az<<2)), 0, 4)))
	if g == bg {
		goto F
	}
	bh = g - bg
	if u(k) < u(bh) {
		goto G
	}
	bi = k
H:
	b = x
	k = 0
	c = c + bi
	goto c
d:
	m.G0 = f + 1056
	return aB
I:
	am = 1
	o = -1
	ab = am
	y = 0
	ac = am
	z = am
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o+ab)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ac)), 0, 1))))
	if aJ != aK {
		goto K
	}
	if ab != z {
		goto L
	}
	A = o
	C = 1
	D = z + y
	E = z
e:
	aL = C + D
	if u(aL) < u(n) {
		o = A
		ab = C
		y = D
		ac = aL
		z = E
		goto J
	}
	ao = 1
	ad = ao
	q = -1
	F = ao
	G = 0
	ae = ao
M:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+q+ad)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ae)), 0, 1))))
	if aM != aN {
		goto N
	}
	if ad != F {
		goto O
	}
	H = 1
	K = q
	L = F
	N = F + G
f:
	aO = H + N
	if u(aO) < u(n) {
		ad = H
		q = K
		F = L
		G = N
		ae = aO
		goto M
	}
	O = A
	g = n
	P = K
	aP = L
	aQ = E
	goto o
m:
	aD = 0
	Z = aC
	aa = aD
P:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 1))))
	if bo == 0 {
		aB = aD
		goto d
	}
	aE = 1
	n = aa + aE
	*I(p.Add(a, base.MemoryEA(m, v(u(f+Z&255<<2)), 0, 4))) = n
	aF = f + 1024 + i(u(Z)>>3)&28
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, u(aF))) = i(j(bp) | j(aE<<(uint(Z)%32)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+1+aa)), 0, 1))))
	if aG != 0 {
		Z = aG
		aa = n
		goto P
	}
	if 2 <= u(n) {
		goto I
	}
	aH = n
	goto n
K:
	if u(aJ) <= u(aK) {
		goto Q
	}
	A = o
	C = 1
	D = ac
	E = ac - o
	goto e
L:
	A = o
	C = ab + 1
	D = y
	E = z
	goto e
Q:
	an = 1
	A = y
	C = an
	D = y + an
	E = an
	goto e
N:
	if u(aN) <= u(aM) {
		goto R
	}
	H = 1
	K = q
	L = ae - q
	N = ae
	goto f
O:
	H = ad + 1
	K = q
	L = F
	N = G
	goto f
R:
	ap = 1
	H = ap
	K = G
	L = ap
	N = G + ap
	goto f
v:
	aY = af
	aZ = g - af
	goto y
p:
	af = aP
	goto q
r:
	s = P
	goto s
u:
	at = aS - aT
	goto h
w:
	aX = s
	goto x
g:
	X = 0
	goto C
a:
	if l == 0 {
		goto g
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bv == 0 {
		ax = d
		ah = e
		goto k
	}
	if u(e) < 4 {
		ax = d
		ah = e
		goto k
	}
	ag = d
	av = e
S:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	a9 = bw ^ 0
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		t = ag
		w = av
		goto b
	}
	bb = ag + 4
	aw = av + -4
	if 3 < u(aw) {
		ag = bb
		av = aw
		goto S
	}
	ax = bb
	ah = aw
k:
	if ah == 0 {
		goto g
	}
	t = ax
	w = ah
	goto b
j:
	l = base.B2i32(h != au)
	d = b
	e = h
	goto a
z:
	R = h + -1
	a1 = 0
	a2 = base.B2i32(R != a1)
	S = b + 1
	if S&3 == a1 {
		l = a2
		d = S
		e = R
		goto a
	}
	if R == 0 {
		l = a2
		d = S
		e = R
		goto a
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if bs == 0 {
		t = S
		w = R
		goto b
	}
	T = h + -2
	a3 = 0
	a4 = base.B2i32(T != a3)
	U = b + 2
	if U&3 == a3 {
		l = a4
		d = U
		e = T
		goto a
	}
	if T == 0 {
		l = a4
		d = U
		e = T
		goto a
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if bt == 0 {
		t = U
		w = T
		goto b
	}
	V = h + -3
	a5 = 0
	a6 = base.B2i32(V != a5)
	a7 = 3
	W = b + a7
	if W&a7 == a5 {
		l = a6
		d = W
		e = V
		goto a
	}
	if V == 0 {
		l = a6
		d = W
		e = V
		goto a
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bu == 0 {
		t = W
		w = V
		goto b
	}
	a8 = h + -4
	l = base.B2i32(a8 != 0)
	d = b + 4
	e = a8
	goto a
B:
	bd = bc + -1
	if bd != 0 {
		ai = ai + 1
		bc = bd
		goto A
	}
	goto g
D:
	ay = X
	goto E
F:
	if u(k) < u(Q) {
		goto T
	}
	aj = k
U:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+aj)), 0, 1))))
	if bj == 0 {
		goto V
	}
	ak = c + aj
	bk = bj
	aA = l1 + a0 + aj
W:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if bk&255 != bz {
		goto X
	}
	bl = 1
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if bm != 0 {
		ak = ak + bl
		bk = bm
		aA = aA + bl
		goto W
	}
V:
	Y = s
Y:
	if u(k) < u(Y+1) {
		goto Z
	}
	aB = c
	goto d
G:
	bi = bh
	goto H
X:
	b = x
	k = 0
	c = ak + (a0 - Q)
	goto c
T:
	aj = Q
	goto U
l:
	b = x
	k = aZ
	c = c + aY
	goto c
Z:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+Y)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 1))))
	if bA == bB {
		Y = Y + -1
		goto Y
	}
	goto l
	goto l
}
func Fn9620(m *base.Module, l0 int32) {
	a := m.M
	var an, q, r, s, ao, l, t, ap, w, x, y, aq, n, z, ar, A i
	var B, C, as, o, D, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, E, b, F, G, H, a0, J, c, K, L i
	var N, a1, O, d, P, Q, R, a2, T, e, U, V, W, a3, X, f i
	var Y, Z, aa, a4, ab, g, ac, ad, ae, a5, af, h, ag, ah, ai, a6 i
	var aj, j, ak, al, am i
	_, _, _, _, _, _, _, _, _, _, _ = an, ap, ar, au, ay, aC, aG, aK, aO, aS, aW
	an = 17697720
	q = *I(p.Add(a, base.MemoryEA(m, 17697720, 0, 4)))
	if q == 0 {
	} else {
		r = 0
		*I(p.Add(a, k[0])) = r
		*I(p.Add(a, base.MemoryEA(m, 17697720, 24, 4))) = r
		s = 18399584
		*I(p.Add(a, k[1])) = s
		*I(p.Add(a, k[2])) = s
		ao = *I(p.Add(a, k[3]))
		*I(p.Add(a, k[4])) = ao
		l = q
		for {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			Fn9058(m, l)
			a = m.M
			if t != 0 {
				l = t
				continue
			}
			break
			break
		}
	}
	ap = 17697680
	w = *I(p.Add(a, base.MemoryEA(m, 17697680, 0, 4)))
	if w == 0 {
	} else {
		x = 0
		*I(p.Add(a, k[5])) = x
		*I(p.Add(a, base.MemoryEA(m, 17697680, 24, 4))) = x
		y = 18399584
		*I(p.Add(a, k[6])) = y
		*I(p.Add(a, k[7])) = y
		aq = *I(p.Add(a, k[8]))
		*I(p.Add(a, k[9])) = aq
		n = w
		for {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			if z != 0 {
				n = z
				continue
			}
			break
			break
		}
	}
	ar = 17697640
	A = *I(p.Add(a, base.MemoryEA(m, 17697640, 0, 4)))
	if A == 0 {
	} else {
		B = 0
		*I(p.Add(a, k[10])) = B
		*I(p.Add(a, base.MemoryEA(m, 17697640, 24, 4))) = B
		C = 18399584
		*I(p.Add(a, k[11])) = C
		*I(p.Add(a, k[12])) = C
		as = *I(p.Add(a, k[13]))
		*I(p.Add(a, k[14])) = as
		o = A
		for {
			D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			Fn9058(m, o)
			a = m.M
			if D != 0 {
				o = D
				continue
			}
			break
			break
		}
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697611, 1))))
	if -1 < at {
	} else {
		au = 0
		av = *I(p.Add(a, k[15]))
		aw = *I(p.Add(a, k[16]))
		Fn9018(m, av, aw&2147483647)
		a = m.M
	}
	ax = i(*S(p.Add(a, k[17])))
	if -1 < ax {
	} else {
		ay = 0
		az = *I(p.Add(a, k[18]))
		aA = *I(p.Add(a, k[19]))
		Fn9018(m, az, aA&2147483647)
		a = m.M
	}
	aB = i(*S(p.Add(a, k[20])))
	if -1 < aB {
	} else {
		aC = 0
		aD = *I(p.Add(a, k[21]))
		aE = *I(p.Add(a, k[22]))
		Fn9018(m, aD, aE&2147483647)
		a = m.M
	}
	aF = i(*S(p.Add(a, k[23])))
	if -1 < aF {
	} else {
		aG = 0
		aH = *I(p.Add(a, k[24]))
		aI = *I(p.Add(a, k[25]))
		Fn9018(m, aH, aI&2147483647)
		a = m.M
	}
	aJ = i(*S(p.Add(a, k[26])))
	if -1 < aJ {
	} else {
		aK = 0
		aL = *I(p.Add(a, k[27]))
		aM = *I(p.Add(a, k[28]))
		Fn9018(m, aL, aM&2147483647)
		a = m.M
	}
	aN = i(*S(p.Add(a, k[29])))
	if -1 < aN {
	} else {
		aO = 0
		aP = *I(p.Add(a, k[30]))
		aQ = *I(p.Add(a, k[31]))
		Fn9018(m, aP, aQ&2147483647)
		a = m.M
	}
	aR = i(*S(p.Add(a, k[32])))
	if -1 < aR {
	} else {
		aS = 0
		aT = *I(p.Add(a, k[33]))
		aU = *I(p.Add(a, k[34]))
		Fn9018(m, aT, aU&2147483647)
		a = m.M
	}
	aV = i(*S(p.Add(a, k[35])))
	if -1 < aV {
	} else {
		aW = 0
		aX = *I(p.Add(a, k[36]))
		aY = *I(p.Add(a, k[37]))
		Fn9018(m, aX, aY&2147483647)
		a = m.M
	}
	aZ = 0
	E = *I(p.Add(a, k[38]))
	if E == aZ {
	} else {
		b = E
		for {
			F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9757(m, b+8)
			a = m.M
			Fn9058(m, b)
			a = m.M
			if F != 0 {
				b = F
				continue
			}
			break
			break
		}
	}
	G = 0
	H = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = G
	if H == G {
	} else {
		Fn9058(m, H)
		a = m.M
	}
	a0 = 0
	J = *I(p.Add(a, k[40]))
	if J == a0 {
	} else {
		c = J
		for {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9757(m, c+8)
			a = m.M
			Fn9058(m, c)
			a = m.M
			if K != 0 {
				c = K
				continue
			}
			break
			break
		}
	}
	L = 0
	N = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = L
	if N == L {
	} else {
		Fn9058(m, N)
		a = m.M
	}
	a1 = 0
	O = *I(p.Add(a, k[42]))
	if O == a1 {
	} else {
		d = O
		for {
			P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9757(m, d+8)
			a = m.M
			Fn9058(m, d)
			a = m.M
			if P != 0 {
				d = P
				continue
			}
			break
			break
		}
	}
	Q = 0
	R = *I(p.Add(a, k[43]))
	*I(p.Add(a, k[43])) = Q
	if R == Q {
	} else {
		Fn9058(m, R)
		a = m.M
	}
	a2 = 0
	T = *I(p.Add(a, k[44]))
	if T == a2 {
	} else {
		e = T
		for {
			U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9757(m, e+8)
			a = m.M
			Fn9058(m, e)
			a = m.M
			if U != 0 {
				e = U
				continue
			}
			break
			break
		}
	}
	V = 0
	W = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = V
	if W == V {
	} else {
		Fn9058(m, W)
		a = m.M
	}
	a3 = 0
	X = *I(p.Add(a, k[46]))
	if X == a3 {
	} else {
		f = X
		for {
			Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn9757(m, f+8)
			a = m.M
			Fn9058(m, f)
			a = m.M
			if Y != 0 {
				f = Y
				continue
			}
			break
			break
		}
	}
	Z = 0
	aa = *I(p.Add(a, k[47]))
	*I(p.Add(a, k[47])) = Z
	if aa == Z {
	} else {
		Fn9058(m, aa)
		a = m.M
	}
	a4 = 0
	ab = *I(p.Add(a, k[48]))
	if ab == a4 {
	} else {
		g = ab
		for {
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			Fn9758(m, g+8)
			a = m.M
			Fn9058(m, g)
			a = m.M
			if ac != 0 {
				g = ac
				continue
			}
			break
			break
		}
	}
	ad = 0
	ae = *I(p.Add(a, k[49]))
	*I(p.Add(a, k[49])) = ad
	if ae == ad {
	} else {
		Fn9058(m, ae)
		a = m.M
	}
	a5 = 0
	af = *I(p.Add(a, k[50]))
	if af == a5 {
	} else {
		h = af
		for {
			ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			Fn9758(m, h+8)
			a = m.M
			Fn9058(m, h)
			a = m.M
			if ag != 0 {
				h = ag
				continue
			}
			break
			break
		}
	}
	ah = 0
	ai = *I(p.Add(a, k[51]))
	*I(p.Add(a, k[51])) = ah
	if ai == ah {
	} else {
		Fn9058(m, ai)
		a = m.M
	}
	a6 = 0
	aj = *I(p.Add(a, k[52]))
	if aj == a6 {
	} else {
		j = aj
		for {
			ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			Fn9758(m, j+8)
			a = m.M
			Fn9058(m, j)
			a = m.M
			if ak != 0 {
				j = ak
				continue
			}
			break
			break
		}
	}
	al = 0
	am = *I(p.Add(a, k[53]))
	*I(p.Add(a, k[53])) = al
	if am == al {
	} else {
		Fn9058(m, am)
		a = m.M
	}
	return
}
func Fn9669(m *base.Module) int32 {
	a := m.M
	var G, b, w, H, c, K, L, e, x, N, f, y, O, g, h, P i
	var l, z, d, A, n, C, o, Q, q, r, R, s, t, S, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, D, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, E, aT, aU, aV, aW, aX, aY, aZ, F, a0, a1, a2, a3 i
	var a4, a5, a6 i
	var a7, a8 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, V, Z, ad, ah, ak, ao, as, aw, ay, aC, aG, aI, aM, aQ, aV
	_, _ = a2, a5
	G = m.G0
	b = G - 16
	m.G0 = b
	w = Fn52417(m, 17820756, 15056640)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	c = Fn9626(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	x = Fn64572(m, L, 65536, e, e)
	a = m.M
	if x == e {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 1
f:
	N = *I(p.Add(a, u(c)))
	f = 0
	y = Fn64572(m, N, 2, f, f)
	a = m.M
	if y == f {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 10064
g:
	O = *I(p.Add(a, u(c)))
	g = 0
	h = Fn64572(m, O, 512, g, g)
	a = m.M
	if h == g {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 6
	*I(p.Add(a, u(h))) = 224781
h:
	P = *I(p.Add(a, u(c)))
	l = 0
	z = Fn64572(m, P, 128, l, l)
	a = m.M
	if z == l {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 2048
i:
	d = 26
j:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[54]))), 0, 1))))
	if A == 47 {
		goto c
	}
	if A == 92 {
		goto c
	}
	n = -1
	C = d + n
	if C != n {
		d = C
		goto j
	}
	o = n
k:
	Q = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, Q, 64, q, q)
	a = m.M
	if r == q {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 25 - o
	*I(p.Add(a, u(r))) = o + 517038
l:
	R = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, R, 256, s, s)
	a = m.M
	if t == s {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 29
	*I(p.Add(a, u(t))) = 85883
m:
	S = Fn9627(m, c, 10064, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto n
	}
	a5 = Fn9629(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return w
e:
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, 318303, 17697880)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, k[55]))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, 138314, 17697884)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, k[55]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, 235790, 23988056)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *I(p.Add(a, k[55]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = D
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, 275229, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, 227156)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, 223222)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, k[55]))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, 223222, 17697876)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = 0
	az = *I(p.Add(a, k[56]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4))) = az
	aA = *I(p.Add(a, u(b)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, 223096)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, k[55]))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i) i)(m, 223096, 17697872)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = 0
	aJ = *I(p.Add(a, k[57]))
	*I(p.Add(a, k[58])) = aJ
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, 218575)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *I(p.Add(a, k[55]))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, 218575, 17697868)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aY = 0
	aZ = *I(p.Add(a, k[59]))
	*I(p.Add(a, k[60])) = aZ
	F = *I(p.Add(a, u(b)))
	if F == aY {
		goto d
	}
	a0 = *I(p.Add(a, v(u(b))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto o
	}
	goto d
a:
	return 0
c:
	o = d
	goto k
n:
	U = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn9629(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
b:
	aS = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if E == 0 {
		goto p
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, E)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, c, O, P, Q, R, S, f, T, U, V, W, X, Y, Z, aa i
	var q, ab, ac, ad, ae, af, ag, ah, ai, aj, r, s, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, d, a3, a4, h, g, t, a5 i
	var w, k, x, l, a6, a7, a8, a9, y, z, A, ba, bb, C, D, E i
	var bc, n, bd, e, be, F, bf, G, H, bg, bh, bi, bj, bk, o i
	var K, bl, L j
	N = m.G0
	c = N - 48
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 116, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	f = base.B2i32(Q == 3) & (S ^ 1)
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 2 {
		q = 0
		goto h
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 672, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = base.B2i32(Z == 53)
h:
	if l5&f != 1 {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if ab != 0 {
		goto b
	}
i:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 116, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 2 {
		goto j
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 672, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 54 {
		goto b
	}
j:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if r&12 != 0 {
		goto k
	}
	s = 0
	if (base.B2i32(r&32 == s)|f)&1 == s {
		goto d
	}
e:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 116, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 2 {
		goto l
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 672, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 21 {
		goto c
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 672, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 43 {
		goto c
	}
l:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 116, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 16 {
		goto m
	}
c:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = K
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 228, 4)))
	*J(p.Add(a, v(u(c))+8)) = K
	aD = m.T0[aC].(func(*base.Module, i, i, i, i) i)(m, l0, l1, c+8, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
n:
	o = 1
f:
	m.G0 = c + 48
	return o
a:
	return 0
b:
	o = 0
	goto f
m:
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 188, 4)))
	bl = m.T0[aG].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if bl&-2305843009213693953 == 0 {
		goto b
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 116, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 13 {
		goto o
	}
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 664, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 1 {
		goto b
	}
o:
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 116, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 15 {
		goto p
	}
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 672, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto b
	}
	aY = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 676, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
p:
	a2 = i(*B(p.Add(a, v(u(l0))+109)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	a4 = *I(p.Add(a, v(u(l3))+4))
	h = a3 - a4
	if h == 0 {
		goto g
	}
	g = d
	t = h
q:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if a5 != l0 {
		goto r
	}
	k = g
s:
	if k != 0 {
		goto t
	}
	x = d + h<<2
u:
	l = x - d
	a6 = *I(p.Add(a, v(u(l3))+8))
	a7 = *I(p.Add(a, v(u(l3))+4))
	if l>>2 != a6-a7 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l0
	Fn13114(m, l3, c+36)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 1
	*B(p.Add(a, v(u(l0))+109)) = b(a9)
v:
	if f == 0 {
		goto w
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	z = *I(p.Add(a, v(u(l0))+188))
	if y == z {
		goto x
	}
	A = y
y:
	C = z
	D = A
z:
	E = Fn9798(m, 164)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if E == 0 {
		goto n
	}
	n = 0
	bd = *I(p.Add(a, v(u(l0))+56))
	e = Fn13049(m, E, C+256, d+l, n, n, bd, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4))) = D
	*I(p.Add(a, u(e))) = 9936312
	*B(p.Add(a, v(u(e))+109)) = b(a2)
	if l4 != 0 {
		G = l4
		goto A
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if F == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = e
B:
	bf = *I(p.Add(a, v(u(l0))+172))
	G = bf
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = e
	H = 1
	bg = i(*B(p.Add(a, v(u(l0))+108)))
	if bg != H {
		goto b
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = L
	bh = *I(p.Add(a, u(l0)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 228, 4)))
	*J(p.Add(a, v(u(c))+16)) = L
	bj = m.T0[bi].(func(*base.Module, i, i, i, i) i)(m, l0, l1, c+16, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		o = H
		goto f
	}
	goto b
d:
	ak = i(*B(p.Add(a, v(u(l0))+108)))
	if (q|ak)&1 == 0 {
		goto c
	}
	goto e
k:
	if f != 0 {
		goto e
	}
	goto d
g:
	k = 0
	goto s
r:
	w = t + -1
	if w != 0 {
		g = g + 4
		t = w
		goto q
	}
	goto g
t:
	x = k
	goto u
w:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 76, 4)))
	C = bb
	D = 0
	goto z
x:
	A = 0
	goto y
}
func Fn15146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, c, e, W, X, f, Y, y, Z, aa, ab, ac, ad, h, ae, af i
	var ag, z, A, C, d, D, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var E, ar, as, at, au, av, F, aw, ax, ay, az, o, q, G, H, aA i
	var K, L, N, aB, r, aC, l, n, s, O, P, Q, R, T, aD, t i
	var U, w, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, g, aP, aQ i
	var aR, aS, x, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1 j
	V = m.G0
	c = V - 1152
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 480, 4)))
	f = Fn9782(m, c+1136, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+v(k[61])))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 836, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 840, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 824, 4)))
	ac = Fn15645(m, e, ab, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	h = l1 & (ac ^ -1)
	if h != 0 {
		goto i
	}
	x = 0
e:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aT {
		goto j
	}
	aU = *I(p.Add(a, u(f)))
	aV = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
j:
	m.G0 = c + 1152
	return x
c:
	return 0
b:
	aP = i(*B(p.Add(a, v(u(c))+1132)))
	if aP != 1 {
		x = g
		goto e
	}
	*I(p.Add(a, v(u(c))+64)) = 9969724
	aQ = *I(p.Add(a, v(u(c))+1124))
	Fn15035(m, aQ+776, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto k
	}
	x = g
	goto e
d:
	aL = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aM {
		goto l
	}
	aN = *I(p.Add(a, u(f)))
	aO = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
i:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 1))) = b(ae)
	*I(p.Add(a, v(u(c))+1128)) = 1
	*I(p.Add(a, v(u(c))+1124)) = l0
	af = Fn15792(m, c+1124, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto m
	}
	g = 1
	goto b
a:
	aG = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 1))))
	if aH != 1 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = 9969724
	aI = *I(p.Add(a, v(u(c))+1124))
	Fn15035(m, aI+776, c+1148)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto d
m:
	z = e + 564
	A = e + 100
	if l3 != 0 {
		goto p
	}
	C = 17822436
q:
	d = l2
r:
	if d == 0 {
		g = 0
		goto b
	}
	if aa == Z {
		goto s
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l3 == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+1116)) = D
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 480, 4)))
	*I(p.Add(a, v(u(c))+1120)) = ah
	ai = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+1108)) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4)))
	*I(p.Add(a, v(u(c))+1112)) = aj
	aW = *J(p.Add(a, v(u(c))+1116))
	*J(p.Add(a, v(u(c))+40)) = aW
	aX = *J(p.Add(a, v(u(c))+1108))
	*J(p.Add(a, v(u(c))+32)) = aX
	ak = Fn15652(m, e, c+40, c+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = ak
u:
	ar = *I(p.Add(a, v(u(d))+452))
	o = ar | E
v:
	*I(p.Add(a, v(u(d))+452)) = o
	q = o
w:
	if q&h == h {
		goto x
	}
	G = 1
	if l4 != 0 {
		g = G
		goto b
	}
	H = *I(p.Add(a, v(u(d))+12))
	aA = *I(p.Add(a, v(u(d))+16))
	K = 0
	*I(p.Add(a, v(u(c))+24)) = K
	*I(p.Add(a, v(u(c))+20)) = aA
	*I(p.Add(a, v(u(c))+16)) = 1409169
	L = c + 64
	N = 16
	aB = m.G0
	r = aB - N
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = c + N
	if H == K {
		T = L
		goto f
	}
	aC = *I(p.Add(a, v(u(r))+12))
	l = L
	n = H
	s = aC
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(O)
	if O == 0 {
		goto y
	}
	P = 1
	l = l + P
	n = n + P
	goto g
p:
	C = 17822432
	goto q
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	at = *I(p.Add(a, v(u(e))+40))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	F = Fn15147(m, as, z, at, au, A, av, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if F != 0 {
		goto z
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 4)))
	q = ax
	goto w
t:
	*I(p.Add(a, v(u(c))+1100)) = D
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 480, 4)))
	*I(p.Add(a, v(u(c))+1104)) = am
	an = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+1092)) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4)))
	*I(p.Add(a, v(u(c))+1096)) = ao
	aY = *J(p.Add(a, v(u(c))+1100))
	*J(p.Add(a, v(u(c))+56)) = aY
	aZ = *J(p.Add(a, v(u(c))+1092))
	*J(p.Add(a, v(u(c))+48)) = aZ
	ap = Fn15653(m, e, c+56, c+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = ap
	goto u
z:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	o = ay | az
	goto v
x:
	aF = *I(p.Add(a, v(u(d))+4))
	d = aF
	goto r
A:
	t = h & (q ^ -1)
	if t&262144 == 0 {
		goto B
	}
	w = 372824
h:
	*I(p.Add(a, v(u(c))+8)) = z
	*I(p.Add(a, v(u(c))+4)) = A
	*I(p.Add(a, u(c))) = w
	*I(p.Add(a, v(u(c))+12)) = c + 64
	Fn52178(m, 1370, 0, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = G
	goto b
f:
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(aD)
	goto A
C:
	T = l
	goto f
y:
	Q = s + 4
	*I(p.Add(a, v(u(r))+12)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if R != 0 {
		n = R
		s = Q
		goto g
	}
	goto C
B:
	if t&16777216 != 0 {
		w = 394126
		goto h
	}
	if t&1024 != 0 {
		goto D
	}
	U = 9359917
E:
	w = U
	goto h
D:
	U = 83657
	goto E
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ac, c, ad, n, ae, A, af, ag, ah, ai, aj, ak, al, d, am, o i
	var C, O, s, P, an, Q, q, R, ao, D, ap, T, e, aq, ar, as i
	var at, au, av, aw, ax, U, ay, az, aA, V, aB, aC, E, f, aD, W i
	var aE, aF, aG, aH, aI, aJ, F, aK, aL, aM, aN, aO, aP, aQ, aR, g i
	var aS, aT, aU, aV, aW, G, t, K, r, L, aX, w, aY, x, aZ, X i
	var a0, Y, Z, a1, y, aa, ab, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, l, bd, be, bf, bg, bh, z, bi, bj, bk, bl, N i
	var bm, bn, bo, bp, bq j
	_ = aZ
	ac = m.G0
	c = ac - 224
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = l7 & (ad ^ -1)
	if n != 0 {
		goto i
	}
	N = 0
c:
	m.G0 = c + 224
	return N
i:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(ae)
	A = 1
	*I(p.Add(a, v(u(c))+216)) = A
	*I(p.Add(a, v(u(c))+212)) = l0
	af = Fn15792(m, c+212, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		z = A
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 840, 4)))
	ai = *I(p.Add(a, v(u(l6))+836))
	if ah == ai {
		goto j
	}
	*I(p.Add(a, v(u(c))+204)) = l2
	aj = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, v(u(c))+196)) = l3
	*I(p.Add(a, v(u(c))+208)) = aj
	ak = Fn9478(m, l3)
	a = m.M
	*I(p.Add(a, v(u(c))+200)) = ak
	bm = *J(p.Add(a, v(u(c))+204))
	*J(p.Add(a, v(u(c))+40)) = bm
	bn = *J(p.Add(a, v(u(c))+196))
	*J(p.Add(a, v(u(c))+32)) = bn
	Fn15654(m, c+48, l6, c+40, c+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = Fn9646(m, c+184, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto k
	}
	o = c + 56
	C = c + 60
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if O == 0 {
		goto e
	}
	s = O
	P = C
l:
	an = Fn15126(m, s+16, d)
	a = m.M
	Q = base.I32_extend8_s(an)
	if Q < 0 {
		goto m
	}
	q = s
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(Q)>>29)&4)), 0, 4)))
	if R != 0 {
		s = R
		P = q
		goto l
	}
	if q == C {
		goto e
	}
	ao = Fn15126(m, d, q+16)
	a = m.M
	if -1 < base.I32_extend8_s(ao) {
		D = q
		goto o
	}
e:
	D = C
o:
	if D == c+60 {
		goto p
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4)))
	if n&(aO^-1) == 0 {
		goto q
	}
p:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aP {
		goto r
	}
	aQ = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
r:
	g = *I(p.Add(a, v(u(c))+60))
	if g == 0 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn15122(m, o, aS)
	a = m.M
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn15122(m, o, aT)
	a = m.M
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
	if -1 < aU {
		goto s
	}
	aV = *I(p.Add(a, v(u(g))+16))
	aW = *I(p.Add(a, v(u(g))+24))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
s:
	Fn9018(m, g, 32)
	a = m.M
b:
	G = c + 48
	if n == 0 {
		ab = G
		goto t
	}
	t = n
	K = 0
	r = G
u:
	if t&1 == 0 {
		y = r
		goto f
	}
	L = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	w = aX + K
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w+11)), 0, 1))))
	aZ = base.B2i32(x < L)
	if x < L {
		goto v
	}
	X = x
w:
	if 127 <= u(r-G+X) {
		y = r
		goto f
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x < L {
		goto x
	}
	Y = w
y:
	Z = Fn9465(m, r, Y)
	a = m.M
	a1 = 8236
	*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))) = h(a1)
	y = Z + 2
f:
	aa = 1
	if u(aa) < u(t) {
		t = i(u(t) >> (uint(aa) % 32))
		K = K + 12
		r = y
		goto u
	}
	ab = y + -2
t:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(a2)
	a3 = *I(p.Add(a, v(u(l6))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = l3
	*I(p.Add(a, v(u(c))+12)) = l4
	*I(p.Add(a, v(u(c))+8)) = a3
	*I(p.Add(a, v(u(c))+4)) = l6 + 100
	*I(p.Add(a, u(c))) = c + 48
	Fn52178(m, 1143, 0, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = A
d:
	bi = i(*B(p.Add(a, v(u(c))+220)))
	if bi != 1 {
		N = z
		goto c
	}
	*I(p.Add(a, v(u(c))+48)) = 9969724
	bj = *I(p.Add(a, v(u(c))+212))
	Fn15035(m, bj+776, c+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto z
	}
	N = z
	goto c
g:
	z = 0
	goto d
q:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ba {
		goto A
	}
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
A:
	l = *I(p.Add(a, v(u(c))+60))
	if l == 0 {
		goto B
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn15122(m, o, bd)
	a = m.M
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn15122(m, o, be)
	a = m.M
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 27, 1))))
	if -1 < bf {
		goto C
	}
	bg = *I(p.Add(a, v(u(l))+16))
	bh = *I(p.Add(a, v(u(l))+24))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
C:
	Fn9018(m, l, 32)
	a = m.M
B:
	goto g
a:
	a5 = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))))
	if a6 != 1 {
		goto D
	}
	*I(p.Add(a, v(u(c))+184)) = 9969724
	a7 = *I(p.Add(a, v(u(c))+212))
	Fn15035(m, a7+776, c+184)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto E
	}
D:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
h:
	return 0
j:
	av = *I(p.Add(a, v(u(l1))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17822372, 4)))
	if av != aw {
		goto F
	}
	ax = *I(p.Add(a, u(l1)))
	E = ax
G:
	if E == 0 {
		goto b
	}
	f = Fn9782(m, c+48, l4, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = Fn15161(m, E+60, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto H
	}
	if W != 0 {
		goto I
	}
	F = 0
J:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aK {
		goto K
	}
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
K:
	if F == 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if n&(aN^-1) != 0 {
		goto b
	}
	goto g
k:
	ap = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = c + 56
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if e == 0 {
		goto L
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15122(m, T, aq)
	a = m.M
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn15122(m, T, ar)
	a = m.M
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < as {
		goto M
	}
	at = *I(p.Add(a, v(u(e))+16))
	au = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, at, au&2147483647)
	a = m.M
M:
	Fn9018(m, e, 32)
	a = m.M
L:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
m:
	q = P
	goto n
F:
	U = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	az = *I(p.Add(a, v(u(l6))+20))
	aA = *I(p.Add(a, v(u(l6))+40))
	V = Fn15137(m, ay, az, aA, l2, l6+100, l3, U, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = V
	aC = *I(p.Add(a, k[62]))
	*I(p.Add(a, v(u(l1))+4)) = aC
	E = V
	goto G
H:
	aF = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aG {
		goto N
	}
	aH = *I(p.Add(a, u(f)))
	aI = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
I:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	F = aJ
	goto J
v:
	X = aY
	goto w
x:
	Y = a0
	goto y
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16758(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, G, H, K, L, q, N, O, P, Q, R, r, S, T, s, U j
	var t j
	var c, V, w, g, W, x, y, z, X, Y, Z, aa, A, ab, ac, ad i
	var ae, af, ag, C, ah, k, ai, aj, ak, al, am, an, ao, ap, aq, d i
	var D, e, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var f, E, h, aU, n, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, F i
	_, _, _, _, _, _, _ = ad, ap, aw, aE, aS, a0, a9
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	*J(p.Add(a, v(u(l0))+232)) = o + 1
	c = *I(p.Add(a, v(u(l0))+164))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 370, 1))))
	if V == 1 {
		w = 1
		*B(p.Add(a, v(u(l0))+106)) = b(w)
		return w
	}
	g = i(*B(p.Add(a, v(u(l0))+231)))
	W = i(*B(p.Add(a, v(u(l0))+229)))
	if g == W {
		goto f
	}
	x = 1
	y = i(*B(p.Add(a, v(u(c))+61)))
	if y != x {
		goto g
	}
	G = *J(p.Add(a, v(u(c))+288))
	H = *J(p.Add(a, v(u(c))+360))
	if G == H {
		z = x
		goto h
	}
g:
	z = y ^ 1
h:
	X = i(*B(p.Add(a, v(u(c))+57)))
	if X != 1 {
		goto i
	}
	K = *J(p.Add(a, v(u(c))+296))
	if K != 1 {
		goto j
	}
	if z&g != 0 {
		goto c
	}
j:
	Y = i(*B(p.Add(a, v(u(c))+368)))
	if Y != 0 {
		goto k
	}
	Z = *I(p.Add(a, v(u(c))+24))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 128, 4)))
	if aa != 0 {
		goto l
	}
k:
	if g == 0 {
		goto c
	}
l:
	L = *J(p.Add(a, v(u(c))+288))
	if L == 0 {
		goto c
	}
b:
	bd = i(*B(p.Add(a, v(u(l0))+106)))
	if bd != 0 {
		F = 1
		goto m
	}
	be = m.G1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+384)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8964, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 72, 4)))
	F = base.B2i32(bh == 3)
m:
	return F
f:
	C = i(*B(p.Add(a, v(u(c))+57)))
	if g == 0 {
		goto n
	}
	if C&1 == 0 {
		goto o
	}
	q = *J(p.Add(a, v(u(c))+296))
	if q == 1 {
		goto d
	}
	if q < 2 {
		goto p
	}
	ah = i(*B(p.Add(a, v(u(l0))+106)))
	if ah&1 != 0 {
		goto d
	}
p:
	N = *J(p.Add(a, v(u(c))+288))
	if N == 0 {
		goto d
	}
	goto b
c:
	A = *I(p.Add(a, v(u(l0))+212))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 672, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+212))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(ag)
	goto b
i:
	if g == 0 {
		goto c
	}
	if o != 0 {
		goto b
	}
	goto c
a:
	return 0
n:
	if C&1 == 0 {
		goto e
	}
	aI = i(*B(p.Add(a, v(u(c))+368)))
	if aI != 0 {
		goto e
	}
	aJ = *I(p.Add(a, v(u(c))+24))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 128, 4)))
	if aK == 0 {
		goto e
	}
	O = *J(p.Add(a, v(u(c))+288))
	if O != 0 {
		goto b
	}
e:
	l = *I(p.Add(a, v(u(l0))+212))
	aL = *I(p.Add(a, v(u(l0))+116))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 668, 4)))
	m.T0[aO].(func(*base.Module, i, i))(m, l, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, u(l)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 672, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+212))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	h = *I(p.Add(a, v(u(l0))+164))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 61, 1))))
	if aU != 1 {
		goto q
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 360, 8)))
	r = P
r:
	if E&1 == 0 {
		goto s
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	t = S
t:
	if t < r {
		goto b
	}
	a3 = *I(p.Add(a, v(u(l0))+216))
	a4 = *I(p.Add(a, u(f)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 668, 4)))
	m.T0[a5].(func(*base.Module, i, i))(m, f, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, u(f)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 672, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l0))+212))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(bc)
	goto b
d:
	k = *I(p.Add(a, v(u(l0))+212))
	ai = *I(p.Add(a, v(u(l0))+116))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 668, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, k, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, u(k)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 672, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+212))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	e = *I(p.Add(a, v(u(l0))+216))
	if D != 0 {
		goto u
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 668, 4)))
	m.T0[as].(func(*base.Module, i, i))(m, e, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 672, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
o:
	if o != 0 {
		goto b
	}
	goto d
u:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, u(d)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 668, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, d, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 672, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+212))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(aH)
	goto b
q:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 296, 8)))
	r = Q - R + 1
	goto r
s:
	T = *J(p.Add(a, v(u(h))+288))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	if T <= s {
		t = s
		goto t
	}
	n = *I(p.Add(a, v(u(l0))+216))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 668, 4)))
	m.T0[aW].(func(*base.Module, i, i))(m, n, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, u(n)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 672, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+164))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 288, 8)))
	*J(p.Add(a, v(u(l0))+240)) = U
	goto b
}
func Fn16838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, d, ai, c, o, F, aj, q, r, ak, al, G, K, g, L, N i
	var am, an, f, ao, s, t, ap, aq, w, O, ar, as, at, P, Q, R i
	var au, av, k, x, aw, ax, S, T, U, ay, V, l, n, W, X, Y i
	var y, z, A, Z, az, aA, aB, aC, aD, aE, aF, e, aa, ab, ac, aG i
	var C, ad, aH, ae, aI, aJ, af, aK i
	var ag, D, E, aL j
	ah = l2
	d = 0
	ai = m.G0
	c = Fn12992(m, l0, l1)
	a = m.M
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ag
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+112)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(c))+208)) = h(d)
	*B(p.Add(a, v(u(c))+198)) = b(o)
	*I(p.Add(a, v(u(c))+180)) = d
	*B(p.Add(a, v(u(c))+170)) = b(d)
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+164)) = l6
	*I(p.Add(a, v(u(c))+160)) = d
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ag
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(ah)
	*I(p.Add(a, u(c))) = 9983360
	F = 0
	if l4 == F {
		q = F
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	q = aj
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = q
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 1))) = b(r)
	*I(p.Add(a, v(u(c))+244)) = r
	*I(p.Add(a, v(u(c))+240)) = 15060140
	*I(p.Add(a, v(u(c))+236)) = r
	*J(p.Add(a, v(u(c))+228)) = 0
	*I(p.Add(a, v(u(c))+224)) = l5
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	al = *I(p.Add(a, v(u(l3))+24))
	G = ak - al
	*I(p.Add(a, v(u(c))+216)) = G
	base.MemoryFill(m, c+252, i(0), i(304))
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 8))) = D
	*J(p.Add(a, v(u(c))+564)) = 2199023256064
	K = 18399584
	*I(p.Add(a, v(u(c))+560)) = K
	*I(p.Add(a, v(u(c))+556)) = K
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+580)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 8))) = D
	*B(p.Add(a, v(u(c))+592)) = b(g)
	*I(p.Add(a, v(u(c))+584)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c+604)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+612)), 0, 4))) = g
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = L
	*B(p.Add(a, v(u(c))+198)) = b(L)
	N = G + q
	*I(p.Add(a, v(u(c))+128)) = N
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, v(u(c))+616)) = f
	E = 0
	*J(p.Add(a, v(u(c))+620)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+628)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+635)), 0, 8))) = E
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	s = *I(p.Add(a, v(u(f))+4))
	t = (N<<2 + 7) & -8
	if u(ao-s) < u(t) {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = s + t
	w = s
e:
	*I(p.Add(a, v(u(c))+116)) = w
	if w == 0 {
		goto a
	}
	O = c + 616
	ar = *I(p.Add(a, v(u(c))+212))
	as = Fn16840(m, O, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+116))
	Q = *I(p.Add(a, v(u(l3))+24))
	R = *I(p.Add(a, v(u(l3))+28))
	if Q == R {
		U = P
		goto f
	}
	au = *I(p.Add(a, v(u(l3))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = Q
	x = P
g:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+av<<2+i(u(k)>>6)&67108860)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+k&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ax
	S = x + 4
	T = k + 1
	if R != T {
		k = T
		x = S
		goto g
	}
	U = S
f:
	ay = *I(p.Add(a, v(u(c))+212))
	if ay == 0 {
		goto a
	}
	V = l4 + 24
	l = U
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if n != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(c))+624))
	if W == 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+620))
	Y = W << 6
	y = Y + -64
	z = X
j:
	A = z + 64
	if y != 0 {
		goto k
	}
	Z = 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = Z
	if u(A) < u(X+Y) {
		y = y + -64
		z = A
		goto j
	}
a:
	return c
b:
	aE = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = ai
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	if aF == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+624)) = 0
m:
	e = c + 552
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aa == 0 {
		goto n
	}
	ab = 0
	*I(p.Add(a, u(e))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = ab
	ac = 18399584
	*I(p.Add(a, v(u(e))+8)) = ac
	*I(p.Add(a, v(u(e))+4)) = ac
	aG = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(e))+12)) = aG
	C = aa
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	if ad != 0 {
		C = ad
		goto o
	}
n:
	aH = i(*B(p.Add(a, v(u(c))+248)))
	if aH != 1 {
		goto p
	}
	ae = 0
	*I(p.Add(a, v(u(c))+244)) = ae
	*B(p.Add(a, v(u(c))+248)) = b(ae)
	aI = *I(p.Add(a, v(u(c))+232))
	Fn9058(m, aI)
	a = m.M
	*J(p.Add(a, v(u(c))+232)) = 0
p:
	*I(p.Add(a, u(c))) = 9948048
	aJ = i(*B(p.Add(a, v(u(c))+40)))
	if aJ != 1 {
		goto q
	}
	af = 0
	*I(p.Add(a, v(u(c))+36)) = af
	*B(p.Add(a, v(u(c))+40)) = b(af)
	aK = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aK)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
q:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	return 0
d:
	ap = Fn52150(m, f, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	w = ap
	goto e
i:
	Fn16841(m, O, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aB
	aC = *I(p.Add(a, v(u(c))+620))
	aD = *I(p.Add(a, v(u(c))+624))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+aD<<6+-52)), 0, 4))) = l
	V = n
	l = l + 4
	goto h
k:
	Z = A
	goto l
}
func Fn19817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, d, aj, F, G, K, L, ak, al, c, am, N, an, ao, O, P i
	var ap, aq, ar, Q, r, as, at, s, au, R, n, t, S, av, aw, w i
	var T, x, U, V, ax, W, ay, o, X, az, aA, aB, Y, y, aC, aD i
	var aE, Z, z, aa, aF, aG, l, A, q, C, D, aH, E, aI, ab, aJ i
	var aK, ac, aL, aM, e, aN, aO, f i
	var g, aP, aQ, ad, ae, k, aR, aS, af, ag, ah j
	ai = m.G0
	d = ai - 32
	m.G0 = d
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	G = *I(p.Add(a, v(u(l3))+24))
	if F == G {
		goto c
	}
	K = F - G
	if u(K) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aj
	L = 0
	Fn52178(m, 1582, L, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	f = L
a:
	m.G0 = d + 32
	return f
d:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 224, al, 9685386)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	switch K + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if c == 0 {
		f = c
		goto a
	}
	N = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	an = *I(p.Add(a, v(u(l3))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	O = 2
	P = *I(p.Add(a, v(u(l3))+24))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(O)%32)+i(u(P)>>6)&67108860)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+P&255<<(uint(O)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	ar = 12
	aQ = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Q = 15060140
	*I(p.Add(a, v(u(c))+44)) = Q
	r = 0
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = Q
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	as = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(as)
	at = 256
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	s = 1
	*B(p.Add(a, v(u(c))+76)) = b(s)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(s)
	*J(p.Add(a, v(u(c))+56)) = g
	au = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if au&4096 != 0 {
		goto g
	}
	R = 3
h:
	*I(p.Add(a, v(u(c))+52)) = R
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ad
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ae
	n = 1
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = n
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = aq
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(n)
	*J(p.Add(a, v(u(c))+208)) = 4636033603912859648
	*J(p.Add(a, v(u(c))+200)) = -4587338432941916160
	*J(p.Add(a, v(u(c))+192)) = 4640537203540230144
	*J(p.Add(a, v(u(c))+184)) = -4582834833314545664
	*J(p.Add(a, v(u(c))+176)) = -1
	*B(p.Add(a, v(u(c))+164)) = b(t)
	*I(p.Add(a, v(u(c))+160)) = t
	*I(p.Add(a, u(c))) = 10850112
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ae
	f = c
	goto a
b:
	return 0
f:
	if c == 0 {
		f = c
		goto a
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ah
	aF = *I(p.Add(a, v(u(l3))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aF + aG<<(uint(l)%32)
	q = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+q&E<<(uint(l)%32))), 0, 4)))
	ab = q + 1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ab)>>(uint(C)%32))&D)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+ab&E<<(uint(l)%32))), 0, 4)))
	ac = q + l
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ac)>>(uint(C)%32))&D)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+ac&E<<(uint(l)%32))), 0, 4)))
	e = Fn19406(m, c, d+16, aI, aK, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 216, 1))) = b(aO)
	*J(p.Add(a, v(u(e))+208)) = 4636033603912859648
	*J(p.Add(a, v(u(e))+200)) = -4587338432941916160
	*J(p.Add(a, v(u(e))+192)) = 4640537203540230144
	*J(p.Add(a, v(u(e))+184)) = -4582834833314545664
	*J(p.Add(a, v(u(e))+176)) = -1
	*I(p.Add(a, u(e))) = 10850112
	f = c
	goto a
e:
	if c == 0 {
		f = c
		goto a
	}
	S = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	av = *I(p.Add(a, v(u(l3))+20))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	T = av + aw<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	U = 6
	V = 67108860
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(x)>>(uint(U)%32))&V)), 0, 4)))
	W = 255
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+x&W<<(uint(w)%32))), 0, 4)))
	o = 1
	X = x + o
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(X)>>(uint(U)%32))&V)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+X&W<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aB = 12
	aS = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aB)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	Y = 15060140
	*I(p.Add(a, v(u(c))+44)) = Y
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = Y
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aC = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aC)
	aD = 256
	*H(p.Add(a, v(u(c))+96)) = h(aD)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = k
	aE = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aE&4096 != 0 {
		goto i
	}
	Z = 3
j:
	*I(p.Add(a, v(u(c))+52)) = Z
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = af
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ag
	z = 1
	*I(p.Add(a, v(u(c))+136)) = z
	*B(p.Add(a, v(u(c))+132)) = b(z)
	*I(p.Add(a, v(u(c))+128)) = 2
	aa = 0
	*I(p.Add(a, v(u(c))+112)) = aa
	*I(p.Add(a, v(u(c))+124)) = aA
	*I(p.Add(a, v(u(c))+120)) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(z)
	*J(p.Add(a, v(u(c))+208)) = 4636033603912859648
	*J(p.Add(a, v(u(c))+200)) = -4587338432941916160
	*J(p.Add(a, v(u(c))+192)) = 4640537203540230144
	*J(p.Add(a, v(u(c))+184)) = -4582834833314545664
	*J(p.Add(a, v(u(c))+176)) = -1
	*B(p.Add(a, v(u(c))+164)) = b(aa)
	*I(p.Add(a, u(c))) = 10850112
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ag
	f = c
	goto a
g:
	R = s
	goto h
i:
	Z = o
	goto j
}
func Fn20729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ab, k, ac, ad, c, ae, af, ag, ah, ai, aj, s, ak, F, t i
	var al, am, an, ao, ap, aq, ar, w, as, at, au, av, o, aw, ax, ay i
	var az, q, aA, aB, G, K, aC, r, aD, aE, aF, aG, x, aH, aI, aJ i
	var aK, L, aL, aM, aN, aO, y, aP, aQ, aR, z, aS, aT, aU, aV, aW i
	var l, aX, n, N, aY, aZ, a0, a1, a2, d, a3, a4, a5, O, a6, a7 i
	var a8, e, a9, P, Q, g, A, R, ba, bb, C, D, S, bc, E, bd i
	var T, U, V, W, X, be, Y, bf i
	var bg, Z, aa j
	_, _, _, _ = as, aP, aS, aV
	f = 0
	ab = m.G0
	k = ab - 48
	m.G0 = k
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 76, 4)))
	c = Fn20689(m, k, l1, ad, f, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+1024))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ai = Fn10178(m, ah, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		g = f
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ak = *I(p.Add(a, v(u(l1))+1024))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	if F == 0 {
		goto e
	}
	if s == 0 {
		goto e
	}
	t = 0
	Fn52178(m, 3953, t, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = t
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if A == R {
		goto g
	}
	ba = *I(p.Add(a, v(u(c))+16))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	C = A * 40
	D = A
h:
	S = base.I32_div_u_s(D, i(25))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba+bb<<2+S<<2)), 0, 4)))
	E = bc + (C - S*1000)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(E+16)), 0, 4)))
	T = 1
	U = i(u(bd) >> (uint(T) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+12)), 0, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 4))) = U
	V = D + T
	if R != V {
		C = C + 40
		D = V
		goto h
	}
g:
	W = *I(p.Add(a, u(c)))
	X = 0
	*I(p.Add(a, u(c))) = X
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Y = i(u(be) >> 1)
	*I(p.Add(a, v(u(c))+24)) = Y
	*I(p.Add(a, v(u(c))+20)) = Y
	if W == X {
		goto i
	}
	Fn20692(m, c, W)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
i:
	m.G0 = k + 48
	return g
b:
	return 0
d:
	l = *I(p.Add(a, v(u(l1))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, v(u(l))+4))
	N = aX - n
	aY = *I(p.Add(a, v(u(l1))+1024))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	if aZ != 0 {
		goto j
	}
	if u(N) < 32 {
		goto k
	}
	*I(p.Add(a, v(u(l))+4)) = n + 32
	d = n
l:
	if d == 0 {
		g = f
		goto c
	}
	a3 = *I(p.Add(a, v(u(l1))+1024))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 132, 4)))
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+18)), 0, 8))) = Z
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 1))) = b(a5)
	O = 0
	*H(p.Add(a, v(u(d))+8)) = h(O)
	*I(p.Add(a, v(u(d))+4)) = O
	*I(p.Add(a, u(d))) = 10812116
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = a4
	Q = d
m:
	g = Q
	goto c
a:
	aU = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	aV = Fn20728(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto b
e:
	if s == 0 {
		goto n
	}
	am = Fn10178(m, s, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		g = f
		goto c
	}
n:
	ao = Fn20694(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		g = f
		goto c
	}
	aq = *I(p.Add(a, v(u(l0))+28))
	if aq == 0 {
		goto f
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if ar&1 == 0 {
		goto f
	}
	w = 0
	as = Fn24115(m, l1, 3962, w, 1, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
f:
	if F == 0 {
		goto d
	}
	au = *I(p.Add(a, v(u(l1))+1024))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 64, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 1 {
		x = o
		goto o
	}
	q = o
p:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	G = 2
	K = *I(p.Add(a, v(u(q))+36))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aB<<(uint(G)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aC+K&255<<(uint(G)%32))), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 1 {
		q = r
		goto p
	}
	x = r
o:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 2 < u(aJ+-2) {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+24))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 36, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto q
	}
	y = 0
	aP = Fn24115(m, l1, 3962, y, 1, y, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
q:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if aR != 1 {
		goto d
	}
	z = 0
	aS = Fn24115(m, l1, 3962, z, 1, z, z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
j:
	if u(N) < 32 {
		goto r
	}
	*I(p.Add(a, v(u(l))+4)) = n + 32
	e = n
s:
	if e == 0 {
		g = f
		goto c
	}
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 8))) = aa
	a9 = 1
	*B(p.Add(a, v(u(e))+10)) = b(a9)
	P = 0
	*H(p.Add(a, v(u(e))+8)) = h(P)
	*I(p.Add(a, v(u(e))+4)) = P
	*I(p.Add(a, u(e))) = 10221688
	*J(p.Add(a, base.MemoryEA(m, v(u(e+18)), 0, 8))) = aa
	Q = e
	goto m
k:
	a0 = Fn52150(m, l, 32)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		d = a0
		goto l
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a6 = Fn52150(m, l, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		e = a6
		goto s
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, am, k, C, an, n, D, ao, ap, E, aq, ar, o, F, as, at i
	var G, q, r, H, K, d, L, N, g, h, O, P, e, au, s, av i
	var aw, Q, R, ax, S, t, ay, T, U, az, l, aA, aB, V, aC, aD i
	var aE, W, aF, aG, X, Y, aH, w, Z, aI, aa, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, x, aS, ab, aT, ac, ad, aU, y, aV, z, aW, ae i
	var af, aX, aY, ag, ah, A, ai, aj, ak, aZ, c i
	var a0, al j
	f = 0
	am = m.G0
	k = am - 16
	m.G0 = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	switch C + -1 {
	case 0, 2:
		goto l
	case 1:
		goto m
	default:
		c = f
	}
a:
	m.G0 = k + 16
	return c
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if aq == 0 {
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 303, 1))))
	if ar&1 == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+292))
	if o < 3 {
		goto n
	}
	F = 0
	Fn52178(m, 1564, F, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	c = 1
	goto a
m:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 302, 1))))
	if an != 1 {
		c = f
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+292))
	if n < 3 {
		goto o
	}
	D = 0
	Fn52178(m, 1564, D, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = 1
	goto a
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if E == 1 {
		goto p
	}
	if n != 0 {
		c = f
		goto a
	}
	if E == 3 {
		goto e
	}
	c = f
	goto a
b:
	return 0
e:
	*I(p.Add(a, v(u(l0))+292)) = 2
	c = f
	goto a
p:
	if n != 0 {
		c = f
		goto a
	}
	goto e
c:
	q = C
	r = 0
	H = l0
q:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if L == 0 {
		aj = q
		goto f
	}
	N = d + 12
	g = N
	h = q
	O = 0
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if au != 1 {
		goto s
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	av = *I(p.Add(a, v(u(l0))+200))
	if s != av {
		goto t
	}
	if s == 0 {
		z = h
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Q = *I(p.Add(a, v(u(l0))+244))
	S = s
	t = aw + 17
u:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ay != 1 {
		goto v
	}
	if Q == 1 {
		goto w
	}
v:
	T = S + -1
	if T == 0 {
		z = Q
		goto d
	}
	S = T
	t = t + 20
	goto u
n:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if G == 1 {
		goto x
	}
	if o != 0 {
		goto c
	}
	if G != 3 {
		goto c
	}
y:
	*I(p.Add(a, v(u(l0))+292)) = 2
	goto c
x:
	if o != 0 {
		goto c
	}
	goto y
z:
	c = 0
	goto a
f:
	ak = r + 1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if u(ak) < u(aZ) {
		q = aj
		r = ak
		H = K
		goto q
	}
	goto z
A:
	aj = A
	goto f
g:
	ai = O + 1
	if ai != L {
		g = ah
		h = A
		O = ai
		goto r
	}
	goto A
B:
	aW = *I(p.Add(a, v(u(d))+20))
	ae = aW + -1
	*I(p.Add(a, v(u(d))+20)) = ae
	af = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ae == 0 {
		ag = N
		goto C
	}
	aY = *I(p.Add(a, v(u(d))+16))
	if aY != af {
		goto D
	}
	ag = g
C:
	*I(p.Add(a, v(u(d))+16)) = ag
D:
	*I(p.Add(a, u(g))) = aX
	ah = g
	A = y
	goto g
d:
	ah = P
	A = z
	goto g
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 18, 1))))
	if aA != 0 {
		y = h
		goto h
	}
	aB = *I(p.Add(a, v(u(e))+8))
	if aB == 1 {
		goto E
	}
	V = 0
	Fn52178(m, 1653, V, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	c = 1
	goto a
t:
	R = 0
	Fn52178(m, 1653, R, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	c = 1
	goto a
w:
	U = 0
	Fn52178(m, 1566, U, U)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = 1
	goto a
h:
	aV = i(*B(p.Add(a, v(u(e))+12)))
	if aV == 1 {
		goto B
	}
	z = y
	goto d
E:
	aD = i(*B(p.Add(a, v(u(l))+16)))
	if aD != 1 {
		goto F
	}
	aE = i(*B(p.Add(a, v(u(l0))+301)))
	if aE != 1 {
		goto G
	}
	W = 0
	Fn52178(m, 1481, W, W)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	c = 1
	goto a
i:
	aU = 2
	*B(p.Add(a, v(u(l))+18)) = b(aU)
	y = ad
	goto h
j:
	*J(p.Add(a, v(u(d))+40)) = al
	ad = ac
	goto i
F:
	w = *I(p.Add(a, v(u(l))+4))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(Z)
	if Z != 1 {
		goto H
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 78, 1))))
	if aI != 1 {
		goto I
	}
	aa = 0
	Fn52178(m, 1495, aa, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = 1
	goto a
G:
	aG = *I(p.Add(a, v(u(l0))+260))
	if r == aG+-1 {
		X = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(X)
		*B(p.Add(a, v(u(l0))+301)) = b(X)
		ac = h
		al = 9223372036854775807
		goto j
	}
	Y = 0
	Fn52178(m, 1481, Y, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = 1
	goto a
k:
	if x != 1 {
		ad = x
		goto i
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 78, 1))))
	if aS != 1 {
		goto J
	}
	ab = 0
	Fn52178(m, 1566, ab, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	c = 1
	goto a
I:
	aR = 1
	*B(p.Add(a, v(u(d))+78)) = b(aR)
	x = h
	goto k
H:
	aK = *I(p.Add(a, u(w)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 84, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 2 {
		aO = *I(p.Add(a, v(u(l0))+244))
		x = aO
		goto k
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = aP
	Fn52178(m, 1697, 0, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	c = 1
	goto a
J:
	a0 = *J(p.Add(a, u(e)))
	ac = 1
	al = a0
	goto j
}
func Fn22523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int64 {
	a := m.M
	var U, n, V, c, r, s, W, X, t, Y, Z, d, aa, e, ab, ac i
	var ad, w, ae, af, ag, ah, x, y, ai, aj, z, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, A, ax, ay, az, f, C, aA, aB i
	var D, aC, E, aD, F, G, aE, o, H, aF, K, L, q, aG, aH, aI i
	var aJ, N, aK, aL, O, aM, aN, h i
	var P, aO, g, aP, Q, R, S, T, aQ, l j
	U = l7
	n = 0
	P = 0
	V = m.G0
	c = V - 8256
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 1))) = b(U)
	*I(p.Add(a, v(u(c))+548)) = l11
	*I(p.Add(a, v(u(c))+544)) = l1
	*I(p.Add(a, v(u(c))+48)) = n
	*I(p.Add(a, v(u(c))+28)) = n
	*I(p.Add(a, v(u(c))+532)) = -1
	*J(p.Add(a, v(u(c))+40)) = P
	*J(p.Add(a, v(u(c))+32)) = -4294967296
	r = c + 576
	*I(p.Add(a, v(u(c))+556)) = r
	s = c + 4416
	*I(p.Add(a, v(u(c))+552)) = s
	*I(p.Add(a, v(u(c))+20)) = s
	*I(p.Add(a, v(u(c))+24)) = r
	W = *I(p.Add(a, base.MemoryEA(m, 0, 10270504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = W
	aO = *J(p.Add(a, k[63]))
	*J(p.Add(a, v(u(c))+8)) = aO
	if l4 == n {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch X {
	case 0:
		l = P
		goto b
	default:
	case 2:
		goto g
	}
f:
	l = -1
b:
	m.G0 = c + 8256
	return l
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l2<<2)), 0, 4)))
	aa = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = 0
	*I(p.Add(a, v(u(c))+564)) = t
	*I(p.Add(a, v(u(c))+540)) = d
	*I(p.Add(a, v(u(c))+536)) = l2
	*I(p.Add(a, v(u(c))+4)) = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1476, 4)))
	ac = Fn22524(m, l4, c+4, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))) = b(ac)
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 1))) = b(w)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 328, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, e, d, 0, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if l6 == 3 {
		goto i
	}
	x = 12
j:
	if l6 == 1 {
		goto k
	}
	y = x
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(base.B2i32(ag&128 == 0))
	ai = *I(p.Add(a, u(e)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 380, 4)))
	z = m.T0[aj].(func(*base.Module, i) i)(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	al = *I(p.Add(a, u(e)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 328, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i, i) i)(m, e, d, 0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an&64 == 0 {
		goto c
	}
	if z == 0 {
		goto m
	}
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 444, 4)))
	if d == ar {
		goto c
	}
m:
	as = *I(p.Add(a, u(l8)))
	*I(p.Add(a, u(l8))) = as | 16
c:
	at = *I(p.Add(a, v(u(l0))+1024))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if au == 0 {
		goto n
	}
	av = *I(p.Add(a, u(l8)))
	*I(p.Add(a, u(l8))) = av | 8
n:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1592, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = aw
	A = 0
	*B(p.Add(a, v(u(c))+3)) = b(A)
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 100, 4)))
	g = m.T0[ay].(func(*base.Module, i, i, i, i, i, i, i, i, i) j)(m, e, d, c+8, c+20, A, l9, l8, c+3, l10)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l1)))
	if g == -1 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f+d<<3)), 376, 8))) = g
	if l5 != 0 {
		goto p
	}
	T = j(1) << (uint(base.I64_extend_i32_u(d)) % 64)
q:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
	*J(p.Add(a, v(u(f))+128)) = aQ | T
o:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	aC = *I(p.Add(a, v(u(c))+540))
	E = 112
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D+aC*E)), 32, 4)))
	F = D + d*E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if G == 0 {
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	o = aE + 18
	H = G * 24
r:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aF&128 != 0 {
		goto s
	}
	K = H + -24
	if K == 0 {
		goto d
	}
	o = o + 24
	H = K
	goto r
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
	if Y == 0 {
		goto h
	}
	goto f
a:
	return 0
i:
	x = 76
	goto j
k:
	y = 4
	goto l
p:
	C = f + d<<2
	aA = *I(p.Add(a, v(u(c))+572))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 1144, 4))) = aA + 1
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8)))
	Q = j(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	*J(p.Add(a, v(u(f))+112)) = aP | Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1656, 8)))
	if v(g) < v(R) {
		goto t
	}
	S = R
u:
	*J(p.Add(a, v(u(f))+1656)) = S
	aB = *I(p.Add(a, v(u(c))+568))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 1400, 4))) = aB
	T = Q
	goto q
t:
	S = g
	goto u
d:
	if 1 < u(aD) {
		h = 0
		goto e
	}
	q = 0
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 328, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i) i)(m, e, d, q, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI&128 != 0 {
		h = q
		goto e
	}
	N = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 160, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+d*112)), 6, 1))))
	if aL&4 != 0 {
		h = q
		goto e
	}
	O = 1
	aM = *I(p.Add(a, u(N)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 444, 4)))
	if z^O|base.B2i32(aN != d) != 0 {
		l = g
		goto b
	}
	h = O
e:
	*B(p.Add(a, u(l11))) = b(h)
	l = g
	goto b
s:
	L = 0
	*B(p.Add(a, u(l11))) = b(L)
	*B(p.Add(a, u(l12))) = b(L)
	goto d
}
func Fn22719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, ai, e, aj, ak, s, al, G, am, H, an, ao, g, c, K, ap i
	var h, aq, L, N, k, o, ar, A, t, as, at, w, au, O, av, P i
	var aw, x, ax, Q, ay, R, az, aA, aB, T, q, d, aC, U, C, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, V, aM, aN, aO, aP, aQ, W, X i
	var Y, aR, aS, aT, l, aU, n, y, Z, aa, D, aV, ab, z, ac, aW i
	var E, aX, ad, aY, ae, af i
	var aZ, a0, a1, a2 j
	var ag, ah f
	_, _, _, _ = al, au, ax, aJ
	r = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*J(p.Add(a, u(e))) = 4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	al = base.B2i32(s < r)
	if s < r {
		goto k
	}
	G = l2
l:
	am = *I(p.Add(a, v(u(l2))+4))
	if s < r {
		goto m
	}
	H = s
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[an].(func(*base.Module, i, i, i, i, i))(m, aj, G, H, e+8, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(e))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	if c != 0 {
		goto o
	}
	q = r
b:
	d = Fn52206(m, 24, 1040)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto p
	}
	if d == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	U = 0
	*I(p.Add(a, u(d))) = U
	C = d + 8
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if aD < U {
		goto r
	}
	aZ = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aZ
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = aE
s:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = aP
t:
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aQ = *I(p.Add(a, v(u(l1))+20))
	ah = base.F32_convert_i32_u(aQ + 1)
	if c == 0 {
		goto u
	}
	if base.F32_lt(base.F32_mul(ag, base.F32_convert_i32_u(c)), ah) == 0 {
		n = c
		y = q
		goto c
	}
u:
	W = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	X = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ah, ag)))
	if u(X) < u(W) {
		goto v
	}
	Y = X
w:
	Fn22730(m, l1, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto x
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto y
	}
	n = l
	y = (l + -1) & g
c:
	Z = *I(p.Add(a, u(l1)))
	aa = Z + y<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if D != 0 {
		goto z
	}
	aV = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aV
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(aa))) = l1 + 12
	ab = *I(p.Add(a, u(d)))
	if ab == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ac = n + -1
	if n&ac != 0 {
		goto A
	}
	E = z & ac
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+E<<2)), 0, 4))) = d
e:
	ad = 1
	aY = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aY + ad
	ae = d
	af = ad
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(af)
	*I(p.Add(a, u(l0))) = ae
	m.G0 = e + 16
	return
k:
	G = ak
	goto l
m:
	H = am
	goto n
a:
	return
o:
	K = base.I32_popcnt(c)
	if 1 < u(K) {
		goto C
	}
	h = (c + -1) & g
g:
	aq = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aq+h<<2)), 0, 4)))
	if L == 0 {
		q = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		q = h
		goto b
	}
	k = N
D:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if o == g {
		goto E
	}
	if 1 < u(K) {
		goto F
	}
	A = o & (c + -1)
h:
	if A == h {
		goto i
	}
	q = h
	goto b
C:
	if u(g) < u(c) {
		h = g
		goto g
	}
	ap = base.I32_rem_u_s(g, c)
	h = ap
	goto g
G:
	q = h
	goto b
i:
	T = *I(p.Add(a, u(k)))
	if T != 0 {
		k = T
		goto D
	}
	goto G
E:
	t = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	au = base.B2i32(w < t)
	if w < t {
		goto H
	}
	O = k + 8
I:
	av = *I(p.Add(a, v(u(k))+12))
	if w < t {
		goto J
	}
	P = w
K:
	aw = *I(p.Add(a, u(l2)))
	x = i(*S(p.Add(a, v(u(l2))+11)))
	ax = base.B2i32(x < 0)
	if x < 0 {
		goto L
	}
	Q = l2
M:
	ay = *I(p.Add(a, v(u(l2))+4))
	if x < 0 {
		goto N
	}
	R = x
O:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, as, O, P, Q, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		ae = k
		af = t
		goto B
	}
	goto i
F:
	if u(o) < u(c) {
		A = o
		goto h
	}
	ar = base.I32_rem_u_s(o, c)
	A = ar
	goto h
H:
	O = at
	goto I
J:
	P = av
	goto K
L:
	Q = aw
	goto M
N:
	R = ay
	goto O
d:
	aO = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
q:
	V = Fn9036(m, 4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 9706628
	Fn9040(m, V, 9706744, 3542)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto a
r:
	aF = *I(p.Add(a, u(l3)))
	aG = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, C, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		goto s
	}
	aI = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aI != 0 {
		m.ExcPending = 1
		goto d
	}
	m.G0 = e
	aJ = Fn9042(m, i(a0))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	goto t
j:
	goto a
x:
	aS = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn22728(m, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
v:
	Y = W
	goto w
y:
	if !(u(l) <= u(g)) {
		n = l
		y = g
		goto c
	}
	aU = base.I32_rem_u_s(g, l)
	n = l
	y = aU
	goto c
z:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aX
	*I(p.Add(a, u(D))) = d
	goto e
A:
	if u(z) < u(n) {
		E = z
		goto f
	}
	aW = base.I32_rem_u_s(z, n)
	E = aW
	goto f
}
func Fn22975(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, c, aX, f, aY, ai, aj, aZ, ak, s, G, a0, n, a1, a2, a3 i
	var a4, a5, K, al, t, a6, am, an, L, l, N, O, w, P, a7, a8 i
	var ao, ap, aq, ar, x, y, a9, ba, bb, as, at, au, av, aw, bc, Q i
	var z, A, bd, C, ax, be, bf, bg, R, T, V, bh, ay, bi, W, bj i
	var bk, bl, o, az, aA, bm, aB, D, X, bn, aC, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, aD, aE, aF, bx, d, E, Y, aG, aH, Z, by, aa i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, aI, aJ, bI, e, F, ab, aK i
	var aL, ac, bJ, ad, bK, bL, bM, bN, bO, ae, aM, aN, aO, aP, af, bP i
	var ag, bQ, bR, bS, bT i
	var bU, g, aQ, aR, bV, aS, q, bW, aT, bX, aU, r, bY, aV, bZ, ah j
	_, _, _, _, _ = bj, bA, bL, bP, bR
	aW = m.G0
	c = aW - 80
	m.G0 = c
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aX != 0 {
		goto i
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if 2147483640 <= u(f) {
		goto f
	}
	aY = *I(p.Add(a, u(l2)))
	if u(f) < 11 {
		goto j
	}
	ai = f | 7
	aj = Fn9012(m, ai+1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ai + -2147483647
	*I(p.Add(a, v(u(c))+56)) = aj
	*I(p.Add(a, v(u(c))+60)) = f
	s = aj
k:
	if f == 0 {
		G = s
		goto g
	}
	base.MemoryCopy(m, s, aY, f)
	G = s
g:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+f)), 0, 1))) = b(a0)
	n = Fn22976(m, c+56)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto l
	}
	bE = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < bE {
		goto m
	}
	bF = *I(p.Add(a, v(u(c))+56))
	bG = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 1))))
	if bH&128 == 0 {
		goto o
	}
	aU = 0
	*J(p.Add(a, v(u(c))+8)) = aU
	*J(p.Add(a, v(u(c))+48)) = aU
	aI = c + 8
	aJ = 0
	bI = m.G0
	e = bI - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = n
	*B(p.Add(a, v(u(l0))+12)) = b(aJ)
	*B(p.Add(a, v(u(l0))+4)) = b(aJ)
	*I(p.Add(a, u(l0))) = 1
	F = l0 + 16
	r = *J(p.Add(a, v(u(n))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if ab != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+236)) = 0
	aK = base.I32_wrap_i64(j(v(r) >> 32))
	aL = 217
	if u(aK) < u(aL) {
		goto q
	}
	ac = aL
r:
	bJ = Fn9482(m, F, base.I32_wrap_i64(r), ac)
	a = m.M
	ad = bJ + ac
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(bK)
	if v(r) < 936302870528 {
		goto c
	}
	bL = 0
	bM = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ad+-3)), 0, 2))) = h(bM)
	bN = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+-1)), 0, 1))) = b(bN)
c:
	m.G0 = e + 32
b:
	m.G0 = c + 80
	return
s:
	bu = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < bu {
		goto t
	}
	bv = *I(p.Add(a, v(u(c))+56))
	bw = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
t:
	aS = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+40)) = aS
	*J(p.Add(a, v(u(c))+16)) = aS
	aD = 16
	aE = c + aD
	aF = 0
	bx = m.G0
	d = bx - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = aC
	*B(p.Add(a, v(u(l0))+12)) = b(aF)
	*B(p.Add(a, v(u(l0))+4)) = b(aF)
	*I(p.Add(a, u(l0))) = 1
	E = l0 + aD
	q = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	if Y != 0 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+236)) = 0
	aG = base.I32_wrap_i64(j(v(q) >> 32))
	aH = 217
	if u(aG) < u(aH) {
		goto v
	}
	Z = aH
w:
	by = Fn9482(m, E, base.I32_wrap_i64(q), Z)
	a = m.M
	aa = by + Z
	bz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(bz)
	if v(q) < 936302870528 {
		goto d
	}
	bA = 0
	bB = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aa+-3)), 0, 2))) = h(bB)
	bC = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+-1)), 0, 1))) = b(bC)
d:
	m.G0 = d + 32
	goto b
f:
	Fn9654(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	K = *I(p.Add(a, v(u(l2))+4))
	al = *I(p.Add(a, u(l2)))
	t = -32
x:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[64]))), 0, 4)))
	if K != a6 {
		goto y
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[65]))), 0, 4)))
	if K != 0 {
		goto z
	}
	as = 0
A:
	if as == 0 {
		goto B
	}
y:
	at = t + 8
	if at != 0 {
		t = at
		goto x
	}
	aQ = *J(p.Add(a, u(l1)))
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(au)
	*B(p.Add(a, v(u(l0))+4)) = b(au)
	*I(p.Add(a, u(l0))) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = g
	*J(p.Add(a, v(u(c))+32)) = aQ
	*J(p.Add(a, v(u(c))+24)) = g
	av = c + 32
	aw = c + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	z = 385
	if u(Q) < u(z) {
		goto C
	}
	A = z
D:
	bd = Fn9482(m, l0+16, bc, A)
	a = m.M
	C = bd + A
	if u(z) < u(Q) {
		goto E
	}
	ax = z - A
	if 2 < u(ax) {
		goto F
	}
E:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(be)
	W = C
G:
	bj = 0
	bk = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(W+-3)), 0, 2))) = h(bk)
	bl = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W+-1)), 0, 1))) = b(bl)
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4))) = 0
	goto b
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))) = b(f)
	ak = c + 56
	if f == 0 {
		G = ak
		goto g
	}
	s = ak
	goto k
a:
	return
l:
	a2 = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < a3 {
		goto I
	}
	a4 = *I(p.Add(a, v(u(c))+56))
	a5 = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
B:
	if 9223372002495037440 <= v(g) {
		goto f
	}
	aR = j(v(g) >> 32)
	o = base.I32_wrap_i64(aR)
	if v(g) < 47244640256 {
		goto J
	}
	az = o | 7
	aA = Fn9012(m, az+1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = az + -2147483647
	*I(p.Add(a, v(u(c))+56)) = aA
	*I(p.Add(a, v(u(c))+60)) = o
	D = aA
K:
	if o == 0 {
		X = D
		goto h
	}
	base.MemoryCopy(m, D, base.I32_wrap_i64(g), o)
	X = D
h:
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X+o)), 0, 1))) = b(bn)
	aC = Fn22976(m, c+56)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto L
	}
	goto s
z:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if an == 0 {
		ar = am
		goto M
	}
	L = al + 1
	l = am
	N = K + -1
	O = an
N:
	w = O & 255
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if P == 0 {
		x = l
		y = w
		goto e
	}
	if N == 0 {
		x = l
		y = w
		goto e
	}
	if O&255 == P {
		goto O
	}
	a7 = Fn9245(m, w)
	a = m.M
	a8 = Fn9245(m, P)
	a = m.M
	if a7 != a8 {
		x = l
		y = w
		goto e
	}
O:
	ao = 1
	ap = l + ao
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aq != 0 {
		L = L + ao
		l = ap
		N = N + -1
		O = aq
		goto N
	}
	ar = ap
M:
	x = ar
	y = 0
e:
	a9 = Fn9245(m, y)
	a = m.M
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	bb = Fn9245(m, ba)
	a = m.M
	as = a9 - bb
	goto A
C:
	A = Q
	goto D
F:
	bf = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(bf)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	T = ax + -1
	if u(R) < u(T) {
		goto P
	}
	V = T
Q:
	bh = Fn9482(m, C+1, bg, V)
	a = m.M
	ay = bh + V
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(bi)
	if u(R) <= u(T) {
		goto H
	}
	W = ay
	goto G
P:
	V = R
	goto Q
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))) = b(aR)
	aB = c + 56
	if v(g) < 4294967296 {
		X = aB
		goto h
	}
	D = aB
	goto K
L:
	bp = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < bq {
		goto R
	}
	br = *I(p.Add(a, v(u(c))+56))
	bs = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, br, bs&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
u:
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = u(q)
	bW = j(v(q) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = u(bW)
	aT = *J(p.Add(a, u(aE)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = aT
	*J(p.Add(a, v(u(d))+8)) = aT
	bX = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, u(d))) = bX
	Fn22965(m, E, 218, d+8, d)
	a = m.M
	if 192 < u(Y) {
		goto S
	}
	*I(p.Add(a, v(u(l0))+236)) = Y
	goto d
v:
	Z = aG
	goto w
S:
	bD = Fn9469(m, E, 46)
	a = m.M
	*I(p.Add(a, v(u(l0))+236)) = bD - E
	goto d
n:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(aM)
	*B(p.Add(a, v(u(l0))+4)) = b(aM)
	*I(p.Add(a, u(l0))) = 2
	aN = l0 + 16
	ah = *J(p.Add(a, u(l2)))
	aO = base.I32_wrap_i64(j(v(ah) >> 32))
	aP = 192
	if u(aO) < u(aP) {
		goto T
	}
	af = aP
U:
	bP = Fn9466(m, aN, base.I32_wrap_i64(ah), af)
	a = m.M
	ag = aN + af
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(bQ)
	if v(ah) < 828928688128 {
		goto V
	}
	bR = 0
	bS = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ag+-3)), 0, 2))) = h(bS)
	bT = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+-1)), 0, 1))) = b(bT)
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = 0
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
	ae = 0
	*B(p.Add(a, v(u(l0))+12)) = b(ae)
	*B(p.Add(a, v(u(l0))+4)) = b(ae)
	*I(p.Add(a, u(l0))) = ae
	goto b
p:
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = u(r)
	bY = j(v(r) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = u(bY)
	aV = *J(p.Add(a, u(aI)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aV
	*J(p.Add(a, v(u(e))+8)) = aV
	bZ = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, u(e))) = bZ
	Fn22965(m, F, 218, e+8, e)
	a = m.M
	if 192 < u(ab) {
		goto W
	}
	*I(p.Add(a, v(u(l0))+236)) = ab
	goto c
q:
	ac = aK
	goto r
W:
	bO = Fn9469(m, F, 46)
	a = m.M
	*I(p.Add(a, v(u(l0))+236)) = bO - F
	goto c
T:
	af = aO
	goto U
}
func Fn23855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aa, c, s, w, ab, ac, x, y, ad, ae, af, ag, ah, z, l, ai i
	var A, aj, ak, al, am, an, C, ao, D, ap, aq, ar, as, at, au, E i
	var av, aw, ax, ay, az, aA, F, aB, aC, G, aD, aE, t, aF, aG, aH i
	var aI, K, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, L, N, ba i
	var bb, d, bc, e, O, P, bd, q, n, Q, R, S, be, bf, bg, bh i
	var T, bi, f, bj, g, U, V, bk, r, o, W, X, Y, bl, bm, bn i
	var bo i
	var Z j
	_, _, _, _, _, _, _, _, _, _ = al, ao, ar, aF, aL, aS, aW, a0, a3, a5
	aa = m.G0
	c = aa - 16
	m.G0 = c
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 8))) = Z
	*I(p.Add(a, v(u(l0))+28)) = l5
	*I(p.Add(a, v(u(l0))+24)) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*J(p.Add(a, u(l0))) = Z
	base.MemoryFill(m, l0+116, i(0), i(425))
	base.MemoryFill(m, l0+544, i(0), i(421))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = w
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if ab != 2 {
		x = w
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	x = ac
e:
	*I(p.Add(a, v(u(l0))+20)) = x
	if l4 == 0 {
		z = s
		goto f
	}
	y = *I(p.Add(a, k[66]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, y, l4, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	ah = *I(p.Add(a, v(u(l0))+12))
	z = ah
f:
	*I(p.Add(a, v(u(l0))+24)) = z
g:
	l = *I(p.Add(a, v(u(l0))+28))
	if l == 0 {
		goto h
	}
	ai = *I(p.Add(a, k[67]))
	switch ai + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	*I(p.Add(a, v(u(l0))+32)) = l
c:
	at = *I(p.Add(a, v(u(l0))+24))
	au = *I(p.Add(a, v(u(l0))+12))
	if at != au {
		goto d
	}
	E = *I(p.Add(a, k[66]))
	av = *I(p.Add(a, v(u(l0))+28))
	aw = *I(p.Add(a, v(u(l0))+16))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, E, av, aw)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+32)) = F
	G = F
k:
	*I(p.Add(a, v(u(l0))+28)) = G
d:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 305589
	aE = *I(p.Add(a, k[68]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aD
	t = l0 + 36
	aF = Fn9423(m, t, 80, 40137, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *I(p.Add(a, k[67]))
	if aI == aH {
		goto l
	}
	K = *I(p.Add(a, k[69]))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i) i)(m, K, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 332, 4)))
	if aP != 0 {
		goto m
	}
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+16))
	aS = Fn26991(m, l0+2002, 512, aQ, aR, 9359917, 0, c+15)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l0))+24))
	aV = *I(p.Add(a, v(u(l0))+28))
	aW = Fn26991(m, l0+2515, 512, aU, aV, 9359917, 0, c+15)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(l0))+24))
	aZ = *I(p.Add(a, v(u(l0))+28))
	a0 = Fn26991(m, l0+976, 512, aY, aZ, 17708480, 0, c+15)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+24))
	a3 = Fn26991(m, l0+3028, 512, a2, t, 9359917, 3, c+15)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	a7 = *I(p.Add(a, v(u(l2))+100))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 332, 4)))
	if a9 != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+28))
	N = *I(p.Add(a, v(u(l0))+24))
	ba = *I(p.Add(a, v(u(l0))+12))
	if N != ba {
		goto o
	}
	bb = *I(p.Add(a, v(u(l0))+16))
	if L == bb {
		goto b
	}
o:
	d = l0 + 148
	bc = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(bc)
	e = 0
p:
	O = d + e
	if e == 192 {
		goto q
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(P)
	if P != 0 {
		e = e + 1
		goto p
	}
r:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	q = 0
	n = e + 8
s:
	Q = d + n
	if q == 192 {
		goto t
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	S = 1
	if R != 0 {
		q = q + S
		n = n + S
		goto s
	}
u:
	bf = n + -5
	*H(p.Add(a, u(d))) = h(bf)
	bg = i(*H(p.Add(a, v(u(d))+2)))
	bh = n - bg + -8
	*H(p.Add(a, v(u(d))+4)) = h(bh)
	*I(p.Add(a, v(u(l0))+548)) = 207
	*I(p.Add(a, v(u(l0))+544)) = 508046
	*I(p.Add(a, v(u(l0))+144)) = 0
	*J(p.Add(a, v(u(l0))+128)) = 4294967306
	T = *I(p.Add(a, v(u(l0))+24))
	bi = *I(p.Add(a, v(u(l0))+12))
	if T == bi {
		goto b
	}
	f = l0 + 572
	bj = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(bj)
	g = 0
v:
	U = f + g
	if g == 192 {
		goto w
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U+7)), 0, 1))) = b(V)
	if V != 0 {
		g = g + 1
		goto v
	}
x:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	r = 0
	o = g + 8
y:
	W = f + o
	if r == 192 {
		goto z
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[70]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		r = r + Y
		o = o + Y
		goto y
	}
A:
	bm = o + -5
	*H(p.Add(a, u(f))) = h(bm)
	bn = i(*H(p.Add(a, v(u(f))+2)))
	bo = o - bn + -8
	*H(p.Add(a, v(u(f))+4)) = h(bo)
	*I(p.Add(a, v(u(l0))+972)) = 211
	*I(p.Add(a, v(u(l0))+968)) = 508046
	*I(p.Add(a, v(u(l0))+568)) = 0
	*J(p.Add(a, v(u(l0))+552)) = 4294967296
b:
	m.G0 = c + 16
	return l0
a:
	return 0
h:
	aB = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+32)) = aB
	aC = *I(p.Add(a, v(u(l0))+16))
	G = aC
	goto k
j:
	C = l0 + 1489
	ao = Fn9465(m, C, l)
	a = m.M
	*I(p.Add(a, v(u(l0))+32)) = C
	D = *I(p.Add(a, k[69]))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, D, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
i:
	A = *I(p.Add(a, k[69]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 108, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 48, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, A, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+32)) = an
	goto c
m:
	a5 = Fn26992(m, l1, l0+3028, 513)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto n
q:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(bd)
	goto r
t:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(be)
	goto u
w:
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U+7)), 0, 1))) = b(bk)
	goto x
z:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(bl)
	goto A
}
func Fn24789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, d, q, t, ab, ac, ad, ae, af, c, ag, ah, ai, aj, ak, al i
	var am, an, w, ao, k, x, y, ap, z, aq, ar, as, A, at, au, av i
	var e, aw, C, ax, ay, l, az, aA, aB, D, aC, E, F, aD, aE, G i
	var aF, aG, aH, H, K, L, N, O, r, aI, aJ, P, aK, aL, Q, aM i
	var aN, R, aO, aP, T, aQ, aR, V, aS, aT, aU, aV, n, aW, o, aX i
	var W, aY, X, aZ, a0, a1, a2, Y, a3, f, a4, s, a5, g i
	var a6, h, a7, a8, Z j
	_, _, _, _, _, _, _, _, _ = ay, az, aB, aC, aI, aR, aS, aX, a1
	aa = m.G0
	d = aa - 96
	m.G0 = d
	q = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	ab = Fn24790(m, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		g = q
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ae = Fn24780(m, l1, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		g = q
		goto b
	}
	c = Fn24782(m, l1, l0+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c == 0 {
		g = q
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ah != 1 {
		goto f
	}
	Fn15659(m, d+92, t, 859213, 20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 1))))
	if aj != 0 {
		goto f
	}
	*I(p.Add(a, v(u(d))+80)) = 859213
	Fn52178(m, 1227, 0, d+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	g = 1
b:
	m.G0 = d + 96
	return g
a:
	return 0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if u(a4+-3) < 2 {
		g = 0
		goto b
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = Z
	s = 0
	*I(p.Add(a, v(u(f))+588)) = s
	*B(p.Add(a, v(u(f))+76)) = b(s)
	*I(p.Add(a, v(u(f))+72)) = 1
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 4)))
	*I(p.Add(a, v(u(f))+624)) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = Z
	g = s
	goto b
i:
	aP = i(*B(p.Add(a, u(e))))
	if aP&15 != 0 {
		goto j
	}
	T = 0
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if aQ == T {
		goto k
	}
j:
	aR = Fn9547(m, e, 0)
	a = m.M
k:
	V = *I(p.Add(a, v(u(l1))+1080))
	*I(p.Add(a, v(u(l1))+1080)) = c
	aS = Fn9550(m, e)
	a = m.M
	if V == 0 {
		goto l
	}
	Fn22700(m, V, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
l:
	aU = Fn22698(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = 0
	aW = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	aX = base.B2i32(o < n)
	if o < n {
		goto m
	}
	W = c
n:
	aY = *I(p.Add(a, v(u(c))+4))
	if o < n {
		goto o
	}
	X = o
p:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, j, i, i, i) i)(m, n, h, W, X, 0)
	a = m.M
	Fn22701(m, c, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(d))+92))
	if Y == 0 {
		goto c
	}
	Fn15025(m, l1+776, 2, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
f:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if al != 0 {
		goto q
	}
	am = *I(p.Add(a, u(c)))
	an = i(*S(p.Add(a, v(u(c))+11)))
	if an < 0 {
		goto r
	}
	w = c
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = w
	Fn52178(m, 3657, 0, d+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
q:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	switch x {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
	y = *I(p.Add(a, v(u(k))+4))
	N = y + x<<3
	O = y
u:
	r = O
v:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	aI = Fn24791(m, l1, a8, c, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = r + 8
	if P != N {
		r = P
		goto v
	}
	goto c
r:
	w = am
	goto s
h:
	aM = *I(p.Add(a, u(c)))
	aN = i(*S(p.Add(a, v(u(c))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = Q
	*J(p.Add(a, v(u(d))+8)) = h
	if aN < 0 {
		goto w
	}
	R = c
x:
	*I(p.Add(a, u(d))) = R
	Fn52178(m, 3661, 0, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
e:
	aK = Fn22734(m, c+20)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto i
	}
	Q = 134041
	goto h
t:
	G = 1
	aF = *I(p.Add(a, v(u(k))+4))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	aG = Fn24791(m, l1, a7, c, G)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		g = G
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if K == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(H))+4))
	N = L + K<<3
	O = L
	goto u
g:
	ap = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ap+544)), 0, 4)))
	if z != 0 {
		goto y
	}
	h = 0
z:
	aq = *I(p.Add(a, v(u(c))+12))
	if aq == 2 {
		goto A
	}
	ar = *I(p.Add(a, u(c)))
	as = i(*S(p.Add(a, v(u(c))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = 1341719
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = h
	if as < 0 {
		goto B
	}
	A = c
C:
	*I(p.Add(a, v(u(d))+32)) = A
	Fn52178(m, 3661, 0, d+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
y:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 504, 8)))
	h = a6
	goto z
A:
	au = Fn22698(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = l1 + 3128
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aw&15 != 0 {
		goto D
	}
	C = 0
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if ax == C {
		goto E
	}
D:
	ay = Fn9547(m, e, 0)
	a = m.M
E:
	l = *I(p.Add(a, v(u(l1))+1080))
	if l != 0 {
		goto F
	}
	az = Fn9550(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = 0
	goto e
B:
	A = ar
	goto C
F:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aA < 0 {
		goto G
	}
	aB = Fn9550(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = 0
	F = l
H:
	aD = Fn22711(m, au, l1, F, 2, d+92, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto e
	}
	Q = 1239310
	goto h
G:
	D = *I(p.Add(a, u(l)))
	aC = Fn9550(m, e)
	a = m.M
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = E
	if D == E {
		goto e
	}
	F = D
	goto H
w:
	R = aM
	goto x
m:
	W = aW
	goto n
o:
	X = aY
	goto p
}
func Fn25259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, c, L, N, O, P, Q, j, R, S, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, k, l, aB i
	var d, n, aC, aD, o, aE, aF, q, r, aG, e, s, aH, aI, t, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, w, x, aV, f, y i
	var aW, aX, z, A, C, aY, g, D, aZ, a0, E, F, G, a1, h, H i
	var a2, a3, J, a4, a5, a6, a7 i
	_ = O
	K = m.G0
	b = K - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 18 < u(c) {
		goto d
	}
	if i(1)<<(uint(c)%32)&266869 != 0 {
		goto c
	}
d:
	if c == 42 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = l0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = Fn25260(m, N, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, u(l0))))
	switch Q + -13 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	case 12:
		goto h
	case 13:
		goto i
	case 14:
		goto j
	case 15:
		goto k
	case 16:
		goto l
	case 17:
		goto m
	case 18:
		goto n
	case 19:
		goto o
	case 20:
		goto p
	case 21:
		goto q
	case 22:
		goto r
	case 23:
		goto s
	case 24:
		goto t
	case 25:
		goto u
	case 26:
		goto v
	case 27:
		goto w
	case 28:
		goto x
	case 29:
		goto y
	case 30:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	}
b:
	m.G0 = b + 16
	return
B:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, a6, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
A:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, a4, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto b
	}
	a1 = *I(p.Add(a, v(u(F))+4))
	h = a1
	H = G << 2
C:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25259(m, a2, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = H + -4
	if J != 0 {
		h = h + 4
		H = J
		goto C
	}
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(A))+4))
	g = aY
	D = C << 2
D:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25259(m, aZ, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = D + -4
	if E != 0 {
		g = g + 4
		D = E
		goto D
	}
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(w))+4))
	f = aV
	y = x << 2
E:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25259(m, aW, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = y + -4
	if z != 0 {
		f = f + 4
		y = z
		goto E
	}
	goto b
z:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, aT, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
y:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25259(m, aR, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, aP, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, aN, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, aL, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, aJ, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(q))+4))
	e = aG
	s = r << 3
F:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25261(m, aH, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	t = s + -8
	if t != 0 {
		e = e + 8
		s = t
		goto F
	}
	goto b
s:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, aE, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
r:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, az, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if l == 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(k))+4))
	d = aB
	n = l * 36
G:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn25261(m, aC, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = n + -36
	if o != 0 {
		d = d + 36
		n = o
		goto G
	}
	goto b
q:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, ax, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
p:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, av, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, ar, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn25259(m, at, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
n:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, ap, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, an, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, al, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, ah, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25259(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25259(m, af, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, Z, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25259(m, ab, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25259(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25259(m, X, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = l0
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if R != 1 {
		goto b
	}
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	Fn18667(m, T, j)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
}
func Fn25261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, c, L, N, O, P, Q, j, R, S, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, k, l, aB i
	var d, n, aC, aD, o, aE, aF, q, r, aG, e, s, aH, aI, t, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, w, x, aV, f, y i
	var aW, aX, z, A, C, aY, g, D, aZ, a0, E, F, G, a1, h, H i
	var a2, a3, J, a4, a5, a6, a7 i
	_ = O
	K = m.G0
	b = K - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 18 < u(c) {
		goto d
	}
	if i(1)<<(uint(c)%32)&266869 != 0 {
		goto c
	}
d:
	if c == 42 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = l0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = Fn25260(m, N, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, u(l0))))
	switch Q + -13 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	case 12:
		goto h
	case 13:
		goto i
	case 14:
		goto j
	case 15:
		goto k
	case 16:
		goto l
	case 17:
		goto m
	case 18:
		goto n
	case 19:
		goto o
	case 20:
		goto p
	case 21:
		goto q
	case 22:
		goto r
	case 23:
		goto s
	case 24:
		goto t
	case 25:
		goto u
	case 26:
		goto v
	case 27:
		goto w
	case 28:
		goto x
	case 29:
		goto y
	case 30:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	}
b:
	m.G0 = b + 16
	return
B:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, a6, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
A:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, a4, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto b
	}
	a1 = *I(p.Add(a, v(u(F))+4))
	h = a1
	H = G << 2
C:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25261(m, a2, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = H + -4
	if J != 0 {
		h = h + 4
		H = J
		goto C
	}
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(A))+4))
	g = aY
	D = C << 2
D:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25261(m, aZ, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = D + -4
	if E != 0 {
		g = g + 4
		D = E
		goto D
	}
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(w))+4))
	f = aV
	y = x << 2
E:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25261(m, aW, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = y + -4
	if z != 0 {
		f = f + 4
		y = z
		goto E
	}
	goto b
z:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, aT, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
y:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25261(m, aR, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, aP, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, aN, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, aL, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, aJ, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(q))+4))
	e = aG
	s = r << 3
F:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25261(m, aH, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	t = s + -8
	if t != 0 {
		e = e + 8
		s = t
		goto F
	}
	goto b
s:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, aE, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
r:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, az, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if l == 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(k))+4))
	d = aB
	n = l * 36
G:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn25261(m, aC, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = n + -36
	if o != 0 {
		d = d + 36
		n = o
		goto G
	}
	goto b
q:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, ax, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
p:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, av, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, ar, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn25261(m, at, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
n:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, ap, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, an, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, al, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, ah, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25261(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25261(m, af, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, Z, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25261(m, ab, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25261(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn25261(m, X, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4))) = l0
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if R != 1 {
		goto b
	}
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	Fn18667(m, T, j)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
}
func Fn25721(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var s, Q, b, t, R, T, f, V, g, c, w, W, X, Y, Z, aa i
	var ab, ac, ad, l, ae, af, x, ag, h, ah, ai, y, aj, ak, n, al i
	var am, an, ao, k, ap, z, aq, ar, as, at, au, A, av, aw, ax, ay i
	var az, aA, C, aB, E, aC, aD, o, F, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, G, H, K, aP, aQ, aR, aS, aT, L, aU, aV, aW i
	var aX, aY, aZ, a0, a1, N, a2, a3, a4 i
	var q, r, a5, e, O, P d
	var a6, a7, a8, a9 j
	_, _, _, _ = Z, an, aI, aL
	s = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == s {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if R == 0 {
		goto f
	}
	Fn20658(m, b+32, l1, 0, 104251, 128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
f:
	f = l0
	q = d(1)
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 300, 4)))
	if c == 0 {
		P = q
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	w = *I(p.Add(a, u(l1)))
	if w == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if W == 0 {
		goto d
	}
	Fn20658(m, b+16, l1, 1, 0, 128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = i(*B(p.Add(a, v(u(b))+16)))
	if Y&1 == 0 {
		goto d
	}
	a6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 372, 4))))
	Z = Fn20667(m, b+16, 1499119, a6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	ac = *I(p.Add(a, v(u(c))+72))
	if ab != ac {
		goto n
	}
	ad = i(*B(p.Add(a, v(u(b))+16)))
	if ad&1 != 0 {
		goto g
	}
h:
	e = d(1)
c:
	aw = i(*B(p.Add(a, v(u(b))+16)))
	if aw&1 != 0 {
		goto o
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	if ax != 0 {
		goto i
	}
p:
	H = f
	K = 0
q:
	aP = i(*B(p.Add(a, v(u(b))+16)))
	if aP&1 == 0 {
		goto r
	}
	aQ = *I(p.Add(a, v(u(b))+20))
	aR = *I(p.Add(a, v(u(b))+24))
	aS = i(*B(p.Add(a, v(u(b))+18)))
	aT = i(*B(p.Add(a, v(u(b))+17)))
	if aT != 0 {
		goto s
	}
	L = 2
t:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 10214465, 1))))
	Fn20663(m, aQ, aR, aS, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto u
	}
r:
	O = base.F64_mul(q, e)
	if K != 0 {
		f = H
		q = O
		goto l
	}
	P = O
m:
	aX = i(*B(p.Add(a, v(u(b))+32)))
	if aX&1 == 0 {
		goto v
	}
	aY = *I(p.Add(a, v(u(b))+36))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	a0 = i(*B(p.Add(a, v(u(b))+34)))
	a1 = i(*B(p.Add(a, v(u(b))+33)))
	if a1 != 0 {
		goto w
	}
	N = 2
x:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 10214465, 1))))
	Fn20663(m, aY, aZ, a0, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto y
	}
v:
	m.G0 = b + 64
	return P
b:
	return d(0)
i:
	aN = *I(p.Add(a, u(c)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 524, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 112, 4)))
	H = G
	K = base.B2i32(G != 0)
	goto q
j:
	if E&255 == 0 {
		goto p
	}
	goto i
e:
	aK = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn10058(m, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto b
a:
	aH = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = Fn10058(m, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto e
z:
	h = *I(p.Add(a, v(u(f))+116))
	if h == -2 {
		goto A
	}
	if l&1 != 0 {
		goto B
	}
	ah = *I(p.Add(a, v(u(c))+12))
	k = ah + h*88
k:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aq = *I(p.Add(a, v(u(c))+76))
	if u(h) <= u(aq) {
		e = r
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	if 3 < u(ar) {
		e = r
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(k+-88)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 24, 8)))
	e = base.F64_mul(r, a5)
	goto c
g:
	af = *I(p.Add(a, v(u(b))+20))
	x = 0
	Fn20661(m, af, 413792, 369366, 4, x, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
n:
	l = i(*B(p.Add(a, v(u(b))+16)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 1))))
	if ae != 0 {
		goto z
	}
	if l&1 == 0 {
		goto h
	}
	goto g
A:
	if l&1 == 0 {
		goto C
	}
	au = *I(p.Add(a, v(u(b))+20))
	A = 0
	Fn20661(m, au, 84038, 369366, 4, A, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
C:
	a7 = *J(p.Add(a, v(u(c))+200))
	e = base.F64_convert_i64_u(a7)
	goto c
B:
	ai = *I(p.Add(a, v(u(b))+20))
	y = 0
	Fn20661(m, ai, 414289, 369366, 4, y, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+12))
	n = ak + h*88
	al = i(*B(p.Add(a, v(u(b))+16)))
	if al&1 == 0 {
		k = n
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	an = Fn20670(m, b+16, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = n
	goto k
o:
	*D(p.Add(a, u(b))) = e
	ay = Fn9423(m, b+50, 14, 356818, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(b))+20))
	C = 0
	Fn20661(m, aA, 56915, b+50, ay, C, C)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	aC = i(*B(p.Add(a, v(u(b))+16)))
	if aC&1 == 0 {
		goto j
	}
	aD = *I(p.Add(a, v(u(b))+20))
	o = 0
	F = base.B2i32(E&255 == o) << 3
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 10214256, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 10214260, 4)))
	Fn20661(m, aD, 420186, aE, aF, o, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto j
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = 3
	goto t
y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = 3
	goto x
}
func Fn25843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	a := m.M
	var aq, b, z, e, ar, as, A, B, at, au, av, C, E, F, n, aw i
	var G, o, H, K, f, ax, ay, L, N, az, aA, aB, O, P, Q, R i
	var q, aC, S, r, T, c, U, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, V, aO, W, X, Y, Z, aP, aa, s, t, ab, ac, ad, ae i
	var g, af, ag, w, h, ah, ai, x, aj, ak, k, aQ, al, l, aR, am j
	var an, ao, y, ap, aS, aT j
	aq = m.G0
	b = aq - 160
	m.G0 = b
	z = 1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = base.I32_wrap_i64(g)
	if e&z != 0 {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = A << 6
	if B == 0 {
		C = z
		E = A
		goto g
	}
	Fn19048(m, b+136, as, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, v(u(b))+136))
	C = av
	E = au
g:
	F = E<<3 | 4
	if F == 0 {
		goto c
	}
	base.MemoryCopy(m, C, e, F)
c:
	n = b + 136
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 332, 4)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if af&1 == 0 {
		goto h
	}
	o = 1
	H = G + o
	if H != 64 {
		goto i
	}
	ag = j(-1) << (uint(base.I64_extend_i32_u(o)) % 64)
j:
	*J(p.Add(a, u(n))) = af & (ag ^ -1)
k:
	w = *J(p.Add(a, v(u(b))+136))
	*J(p.Add(a, v(u(b))+136)) = 1
	K = 1
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = base.I32_wrap_i64(h)
	if f&K != 0 {
		goto l
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	*J(p.Add(a, v(u(b))+128)) = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = L << 6
	if N == 0 {
		O = L
		P = K
		goto m
	}
	Fn19048(m, b+128, ay, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, u(f)))
	aB = *I(p.Add(a, v(u(b))+128))
	O = aA
	P = aB
m:
	Q = O<<3 | 4
	if Q == 0 {
		goto d
	}
	base.MemoryCopy(m, P, f, Q)
d:
	R = 0
	q = b + 128
	aC = *I(p.Add(a, v(u(l0))+40))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 332, 4)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if ah&1 == 0 {
		goto n
	}
	r = 1
	T = S + r
	if T != 64 {
		goto o
	}
	ai = j(-1) << (uint(base.I64_extend_i32_u(r)) % 64)
p:
	*J(p.Add(a, u(q))) = ah & (ai ^ -1)
q:
	x = *J(p.Add(a, v(u(b))+128))
	aj = 1
	*J(p.Add(a, v(u(b))+128)) = aj
	c = R
e:
	*J(p.Add(a, v(u(b))+112)) = g
	*J(p.Add(a, v(u(b))+120)) = 0
	*J(p.Add(a, v(u(b))+104)) = h
	*J(p.Add(a, v(u(b))+64)) = g
	*J(p.Add(a, v(u(b))+56)) = h
	U = c & 1
	Fn25807(m, l0, l1, b+64, b+56, U, l6, b+120)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if base.F64_ge(l4, d(0)) == 0 {
		goto r
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 56, 8))) = l4
r:
	ak = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+96)) = ak
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*J(p.Add(a, v(u(b))+48)) = ak
	aG = Fn26021(m, aF, aE, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l6))+4)) = aG
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 24, 8)))
	if k&1 == 0 {
		goto s
	}
	al = k | w
t:
	*J(p.Add(a, v(u(l6))+24)) = al
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 8)))
	if l&1 == 0 {
		goto u
	}
	am = l | x
v:
	*J(p.Add(a, v(u(l6))+32)) = am
	an = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+80)) = an
	ao = 0
	*J(p.Add(a, v(u(b))+72)) = ao
	*J(p.Add(a, v(u(b))+8)) = an
	*J(p.Add(a, u(b))) = ao
	if U != 0 {
		goto w
	}
	V = l5
x:
	Fn25808(m, l0, aj<<(uint(base.I64_extend_i32_u(l1))%64), b+8, b, l6, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	y = *J(p.Add(a, v(u(l6))+24))
	if y == 1 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+40))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 336, 8)))
	if ap == 1 {
		goto b
	}
	if y&1 == 0 {
		goto y
	}
	X = 1
	if (c|base.B2i32(ap&y == 1))&X == 0 {
		c = X
		goto e
	}
b:
	m.G0 = b + 160
	return
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = g
	goto c
a:
	return
h:
	Fn19051(m, n, 0, G)
	a = m.M
	goto k
i:
	ag = j(1)<<(uint(base.I64_extend_i32_u(H))%64) + j(-1)<<(uint(base.I64_extend_i32_u(o))%64)
	goto j
l:
	*J(p.Add(a, v(u(b))+128)) = h
	goto d
n:
	Fn19051(m, q, R, S)
	a = m.M
	goto q
o:
	ai = j(1)<<(uint(base.I64_extend_i32_u(T))%64) + j(-1)<<(uint(base.I64_extend_i32_u(r))%64)
	goto p
s:
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = k
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = w
	Fn19049(m, b+88, aJ, b+40, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aQ = *J(p.Add(a, v(u(b))+88))
	al = aQ
	goto t
u:
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = l
	*J(p.Add(a, v(u(b))+24)) = l
	*J(p.Add(a, v(u(b))+16)) = x
	Fn19049(m, b+88, aM, b+24, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aR = *J(p.Add(a, v(u(b))+88))
	am = aR
	goto v
w:
	V = 238906
	goto x
y:
	Y = *I(p.Add(a, v(u(l6))+24))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(W))+336))
	aa = 8
	s = aP + aa
	t = Y + aa
	ab = Z
z:
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if base.B2i32(aS&aT == 0) == 0 {
		goto A
	}
	ac = 8
	ad = ab + -1
	if ad == 0 {
		goto b
	}
	s = s + ac
	t = t + ac
	ab = ad
	goto z
A:
	ae = 1
	if c&ae == 0 {
		c = ae
		goto e
	}
	goto b
	goto b
}
func Fn28721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, R, c, S, T, U, V, W, l, X, Y, g, z, Z, aa, h i
	var ab, ac, ad, A, C, n, ae, af, ag, ah, ai, D, aj, ak, al, am i
	var an, ao, E, ap, e, aq, f, o, ar, F, as, at, au, av, aw, G i
	var ax, ay, H, az, s, K, aA, aB, aC, aD, k, aE, L, q, t, w i
	var N, aF, aG, aH, aI, x, O, y, aJ, P, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, d i
	var Q, aX, aY j
	_ = aB
	r = 0
	R = m.G0
	c = R - 1616
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 620, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = r
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = Q
	*J(p.Add(a, v(u(c))+560)) = Q
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l0, c+556)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 21 {
		d = r
		goto b
	}
	l = *I(p.Add(a, v(u(c))+556))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))))
	if X != 0 {
		d = r
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = Y
	aX = *J(p.Add(a, u(l)))
	*J(p.Add(a, v(u(c))+560)) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*J(p.Add(a, v(u(c))+568)) = aY
	g = 0
	if l1 == g {
		h = g
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		h = g
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	switch Z + -2 {
	case 0, 3:
		goto f
	default:
		h = g
	case 2:
		goto j
	}
c:
	if T&255 != 0 {
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, l0, 10836854, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto l
	}
	A = -1
m:
	d = A
b:
	m.G0 = c + 1616
	return d
a:
	return 0
f:
	h = 1
	goto c
j:
	aa = Fn28640(m, l1)
	a = m.M
	if aa == 0 {
		h = g
		goto c
	}
	goto f
k:
	C = *I(p.Add(a, v(u(l1))+620))
	n = Fn9478(m, C)
	a = m.M
	ae = Fn16313(m, c+592, 32, C, n, c+560, 20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto n
	}
	*I(p.Add(a, u(c))) = 441722
	*I(p.Add(a, v(u(c))+4)) = 412666
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 14842068, 4)))
	Fn28603(m, l1, 2061, 1081172, ah, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ag
	goto b
l:
	A = 0
	goto m
n:
	D = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, l0, c+592, 32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		d = D
		goto b
	}
	am = *I(p.Add(a, u(l0)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, l0, c+556)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	switch an + 1 {
	case 0:
		d = D
		goto b
	default:
	case 2:
		goto o
	}
p:
	d = 0
	goto b
g:
	d = -1
	goto b
q:
	aT = *I(p.Add(a, v(u(l1))+620))
	aU = *I(p.Add(a, v(u(l0))+4))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, l0, aT, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		d = e
		goto b
	}
	goto g
h:
	*I(p.Add(a, v(u(c))+16)) = 441722
	*I(p.Add(a, v(u(c))+20)) = 1209349
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 14842068, 4)))
	Fn28603(m, l1, 2061, 1081172, aR, c+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = aQ
	goto b
i:
	if 512 < u(f) {
		goto d
	}
	if f == 0 {
		goto r
	}
	aE = *I(p.Add(a, v(u(l1))+620))
	base.MemoryCopy(m, c+32, aE, f)
r:
	L = 0
	if n < L {
		goto s
	}
	q = c + 32
	t = L
	w = c + 560
	N = f
t:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aG = base.I32_div_u_s(t, i(20))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+aG*-20)), 0, 1))))
	aI = aF ^ aH
	*B(p.Add(a, u(q))) = b(aI)
	x = 1
	O = N + -1
	if O != 0 {
		q = q + x
		t = t + x
		w = w + x
		N = O
		goto t
	}
s:
	y = Fn3275(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 1024 < y {
		goto d
	}
	if u(y) <= u(n+42) {
		goto d
	}
	*I(p.Add(a, v(u(c))+28)) = 1024
	P = Fn28715(m, c+32, f, c+592, c+28, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if o != 0 {
		goto u
	}
	if P == 0 {
		goto v
	}
u:
	if P == 0 {
		goto e
	}
d:
	if o != 0 {
		d = e
		goto b
	}
	Fn3229(m, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = e
	goto b
o:
	E = *I(p.Add(a, v(u(c))+556))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ap == 3 {
		d = -1
		goto b
	}
	e = 0
	aq = i(*B(p.Add(a, u(E))))
	if aq != 4 {
		d = e
		goto b
	}
	f = n + 1
	if h != 0 {
		goto q
	}
	o = Fn28714(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if o != 0 {
		k = o
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 844, 4)))
	if F == 0 {
		goto h
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 29, 1))))
	if as != 1 {
		goto h
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, l0, 14842646, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		d = e
		goto b
	}
	aw = *I(p.Add(a, u(l0)))
	G = m.T0[aw].(func(*base.Module, i, i) i)(m, l0, c+556)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if G < 1 {
		d = e
		goto b
	}
	ay = *I(p.Add(a, v(u(c))+556))
	H = Fn1324(m, ay, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = 0
	K = Fn4227(m, H, s, s, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn1260(m, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if K != 0 {
		k = K
		goto i
	}
	Fn2549(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto p
e:
	aN = *I(p.Add(a, v(u(l0))+4))
	aO = m.T0[aN].(func(*base.Module, i, i, i) i)(m, l0, c+592, y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto g
	}
	d = 0
	goto b
v:
	Fn3229(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn29885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bI, b, aD, bJ, aE, bK, bL, a5, aF, bM, bN, F, aG, bO, bP, G i
	var aH, bQ, bR, H, aI, bS, bT, I, aJ, bU, bV, K, aK, bW, bX, L i
	var aL, bY, W, bZ, N, aM, b0, b1, a6, aN, b2, b3, a7, aO, b4, b5 i
	var a8, aP, b6, aQ, a9, ba, X, O, Y, b7, P, aR, b8, b9, bb, aS i
	var ca, aT, bc, bd, Z, Q, aa, cb, R, aU, cc, be, bf, bg, bh i
	var ab, ac, bi, bj, aV, bk, aW j
	var bl, cd, ce, cf, k, cg, ad, ae, ch, ci, cj, ck, l, cl, af, ag d
	var cm, cn, co, cp, n, o, cq, ah, ai, cr, cs, ct, cu, y, q, cv d
	var aj, ak, cw, cx, cy, cz, x, cA, al, am, cB, cC, cD, cE, t, cF d
	var an, ao, cG, cH, cI, cJ, c, aX, g, bm, w, bn, r, bo, bp, bq d
	var h, aY, ap, br, bs, s, cK, aq, ar, cL, cM, cN, cO, z, bt, aZ d
	var cP, S, cQ, cR, cS, T, cT, a0, e, C, cU, as, at, cV, cW, cX d
	var cY, A, a1, au, a2, a3, cZ, U, c0, c1, c2, V, c3, a4, f, E d
	var c4, av, aw, c5, c6, c7, c8, B, ax, ay, c9, bu, bv, az, bw, da d
	var bx, by, bz, bA, aA, bB, bC, aB, bD, db, bE, bF, bG, bH, aC d
	bI = m.G0
	b = bI - 80
	m.G0 = b
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
	aD = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aD)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ab
	bJ = m.G0
	aE = bJ - aD
	m.G0 = aE
	bK = Fn29441(m, l1, l3, aE+15)
	a = m.M
	m.G0 = aE + aD
	if bK == 0 {
		goto x
	}
	bL = m.G0
	a5 = 16
	aF = bL - a5
	m.G0 = aF
	bM = Fn29441(m, l2, l4, aF+15)
	a = m.M
	m.G0 = aF + a5
	if bM != 0 {
		goto l
	}
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 0
	*J(p.Add(a, v(u(b))+64)) = 4607182418800017408
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bN = m.G0
	F = bN - 16
	m.G0 = F
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto y
	}
	if u(aG) < 1045430272 {
		l = k
		goto c
	}
	cg = Fn11985(m, k, d(0), 0)
	a = m.M
	l = cg
c:
	m.G0 = F + 16
	*D(p.Add(a, v(u(b))+56)) = l
	bP = m.G0
	G = bP - 16
	m.G0 = G
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto z
	}
	if u(aH) < 1044816030 {
		n = d(1)
		goto d
	}
	cl = Fn11982(m, k, d(0))
	a = m.M
	n = cl
d:
	m.G0 = G + 16
	*D(p.Add(a, v(u(b))+48)) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bR = m.G0
	H = bR - 16
	m.G0 = H
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto A
	}
	if u(aI) < 1044816030 {
		y = d(1)
		goto e
	}
	cq = Fn11982(m, o, d(0))
	a = m.M
	y = cq
e:
	m.G0 = H + 16
	*D(p.Add(a, v(u(b))+40)) = y
	q = base.F64_sub(ce, cf)
	bT = m.G0
	I = bT - 16
	m.G0 = I
	aJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(aJ) {
		goto B
	}
	if u(aJ) < 1044816030 {
		x = d(1)
		goto f
	}
	cv = Fn11982(m, q, d(0))
	a = m.M
	x = cv
f:
	m.G0 = I + 16
	bV = m.G0
	K = bV - 16
	m.G0 = K
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto C
	}
	if u(aK) < 1045430272 {
		t = o
		goto g
	}
	cA = Fn11985(m, o, d(0), 0)
	a = m.M
	t = cA
g:
	m.G0 = K + 16
	bX = m.G0
	L = bX - 16
	m.G0 = L
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto D
	}
	if u(aL) < 1045430272 {
		c = q
		goto h
	}
	cF = Fn11985(m, q, d(0), 0)
	a = m.M
	c = cF
h:
	m.G0 = L + 16
	aX = base.F64_add(base.F64_mul(l, t), base.F64_mul(x, base.F64_mul(n, y)))
	if base.F64_lt(aX, d(-1)) != 0 {
		g = d(-1)
		goto r
	}
	if base.F64_gt(aX, d(1)) == 0 {
		g = aX
		goto r
	}
	g = d(1)
r:
	ac = base.I64_reinterpret_f64(g)
	W = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(W) < 1072693248 {
		goto E
	}
	if W+-1072693248|base.I32_wrap_i64(ac) != 0 {
		goto F
	}
	if -1 < ac {
		goto G
	}
	bm = d(3.141592653589793)
H:
	s = bm
m:
	bZ = m.G0
	N = bZ - 16
	m.G0 = N
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto I
	}
	if u(aM) < 1045430272 {
		z = s
		goto i
	}
	cK = Fn11985(m, s, d(0), 0)
	a = m.M
	z = cK
i:
	m.G0 = N + 16
	*D(p.Add(a, v(u(b))+32)) = z
	b1 = m.G0
	a6 = 16
	aN = b1 - a6
	m.G0 = aN
	b2 = Fn29441(m, b+32, b+72, aN+15)
	a = m.M
	m.G0 = aN + a6
	if b2 == 0 {
		goto J
	}
	if base.F64_ge(g, d(0)) == 0 {
		goto K
	}
	bi = 0
	*J(p.Add(a, v(u(l0))+8)) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bi
l:
	m.G0 = b + 80
	return
y:
	if !(u(aG) < 2146435072) {
		l = base.F64_sub(k, k)
		goto c
	}
	bO = Fn11984(m, k, F)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ae = *D(p.Add(a, u(F)))
	switch bO & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	ch = Fn11985(m, ae, ad, 1)
	a = m.M
	l = ch
	goto c
N:
	ck = Fn11982(m, ae, ad)
	a = m.M
	l = base.F64_neg(ck)
	goto c
M:
	cj = Fn11985(m, ae, ad, 1)
	a = m.M
	l = base.F64_neg(cj)
	goto c
L:
	ci = Fn11982(m, ae, ad)
	a = m.M
	l = ci
	goto c
z:
	if !(u(aH) < 2146435072) {
		n = base.F64_sub(k, k)
		goto d
	}
	bQ = Fn11984(m, k, G)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ag = *D(p.Add(a, u(G)))
	switch bQ & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	cm = Fn11982(m, ag, af)
	a = m.M
	n = cm
	goto d
Q:
	cp = Fn11985(m, ag, af, 1)
	a = m.M
	n = cp
	goto d
P:
	co = Fn11982(m, ag, af)
	a = m.M
	n = base.F64_neg(co)
	goto d
O:
	cn = Fn11985(m, ag, af, 1)
	a = m.M
	n = base.F64_neg(cn)
	goto d
A:
	if !(u(aI) < 2146435072) {
		y = base.F64_sub(o, o)
		goto e
	}
	bS = Fn11984(m, o, H)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ai = *D(p.Add(a, u(H)))
	switch bS & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	cr = Fn11982(m, ai, ah)
	a = m.M
	y = cr
	goto e
T:
	cu = Fn11985(m, ai, ah, 1)
	a = m.M
	y = cu
	goto e
S:
	ct = Fn11982(m, ai, ah)
	a = m.M
	y = base.F64_neg(ct)
	goto e
R:
	cs = Fn11985(m, ai, ah, 1)
	a = m.M
	y = base.F64_neg(cs)
	goto e
B:
	if !(u(aJ) < 2146435072) {
		x = base.F64_sub(q, q)
		goto f
	}
	bU = Fn11984(m, q, I)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	ak = *D(p.Add(a, u(I)))
	switch bU & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	cw = Fn11982(m, ak, aj)
	a = m.M
	x = cw
	goto f
W:
	cz = Fn11985(m, ak, aj, 1)
	a = m.M
	x = cz
	goto f
V:
	cy = Fn11982(m, ak, aj)
	a = m.M
	x = base.F64_neg(cy)
	goto f
U:
	cx = Fn11985(m, ak, aj, 1)
	a = m.M
	x = base.F64_neg(cx)
	goto f
C:
	if !(u(aK) < 2146435072) {
		t = base.F64_sub(o, o)
		goto g
	}
	bW = Fn11984(m, o, K)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	am = *D(p.Add(a, u(K)))
	switch bW & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	cB = Fn11985(m, am, al, 1)
	a = m.M
	t = cB
	goto g
Z:
	cE = Fn11982(m, am, al)
	a = m.M
	t = base.F64_neg(cE)
	goto g
Y:
	cD = Fn11985(m, am, al, 1)
	a = m.M
	t = base.F64_neg(cD)
	goto g
X:
	cC = Fn11982(m, am, al)
	a = m.M
	t = cC
	goto g
D:
	if !(u(aL) < 2146435072) {
		c = base.F64_sub(q, q)
		goto h
	}
	bY = Fn11984(m, q, L)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ao = *D(p.Add(a, u(L)))
	switch bY & 3 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	cG = Fn11985(m, ao, an, 1)
	a = m.M
	c = cG
	goto h
ac:
	cJ = Fn11982(m, ao, an)
	a = m.M
	c = base.F64_neg(cJ)
	goto h
ab:
	cI = Fn11985(m, ao, an, 1)
	a = m.M
	c = base.F64_neg(cI)
	goto h
aa:
	cH = Fn11982(m, ao, an)
	a = m.M
	c = cH
	goto h
E:
	if 1071644671 < u(W) {
		goto ad
	}
	if u(W) < 1012924417 {
		bs = d(1.5707963267948966)
		goto s
	}
	w = base.F64_mul(g, g)
	s = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(g, base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), g), d(1.5707963267948966))
	goto m
F:
	s = base.F64_div(d(0), base.F64_sub(g, g))
	goto m
G:
	bm = d(0)
	goto H
s:
	s = bs
	goto m
ad:
	if !(-1 < ac) {
		bn = d(1)
		r = base.F64_mul(base.F64_add(g, bn), d(0.5))
		bo = base.F64_sqrt(r)
		bp = base.F64_sub(d(1.5707963267948966), base.F64_add(bo, base.F64_add(base.F64_mul(bo, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bn))), d(-6.123233995736766e-17))))
		s = base.F64_add(bp, bp)
		goto m
	}
	bq = d(1)
	h = base.F64_mul(base.F64_sub(bq, g), d(0.5))
	aY = base.F64_sqrt(h)
	ap = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aY) & -4294967296)
	br = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bq)), aY), base.F64_div(base.F64_sub(h, base.F64_mul(ap, ap)), base.F64_add(aY, ap))), ap)
	bs = base.F64_add(br, br)
	goto s
I:
	if !(u(aM) < 2146435072) {
		z = base.F64_sub(s, s)
		goto i
	}
	b0 = Fn11984(m, s, N)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ar = *D(p.Add(a, u(N)))
	switch b0 & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	cL = Fn11985(m, ar, aq, 1)
	a = m.M
	z = cL
	goto i
ag:
	cO = Fn11982(m, ar, aq)
	a = m.M
	z = base.F64_neg(cO)
	goto i
af:
	cN = Fn11985(m, ar, aq, 1)
	a = m.M
	z = base.F64_neg(cN)
	goto i
ae:
	cM = Fn11982(m, ar, aq)
	a = m.M
	z = cM
	goto i
J:
	bt = base.F64_div(base.F64_sub(bl, cd), bl)
	*J(p.Add(a, v(u(b))+24)) = 0
	b5 = m.G0
	a8 = 16
	aP = b5 - a8
	m.G0 = aP
	b6 = Fn29441(m, b+40, b+72, aP+15)
	a = m.M
	m.G0 = aP + a8
	if b6 == 0 {
		goto ah
	}
	aZ = d(0)
	if base.F64_lt(t, aZ) != 0 {
		goto ai
	}
	a1 = d(0)
	au = aZ
t:
	*J(p.Add(a, v(u(b))+16)) = 0
	b9 = m.G0
	bb = 16
	aS = b9 - bb
	m.G0 = aS
	ca = Fn29441(m, b+48, b+72, aS+15)
	a = m.M
	m.G0 = aS + bb
	if ca == 0 {
		goto aj
	}
	a2 = d(0)
	if base.F64_lt(l, a2) != 0 {
		goto ak
	}
	ax = d(0)
	ay = a2
u:
	c9 = *D(p.Add(a, v(u(b))+32))
	bu = base.F64_div(s, c9)
	bv = base.F64_sub(base.F64_mul(ay, bu), au)
	*D(p.Add(a, v(u(b))+8)) = bv
	*D(p.Add(a, v(u(l0))+8)) = base.F64_sub(a1, bv)
	be = 8
	bf = l0 + be
	az = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(b+be)), 0, 8)))
	da = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if base.F64_ge(da, d(0)) == 0 {
		goto al
	}
	if base.F64_ge(bw, d(0)) == 0 {
		goto am
	}
	bx = d(0)
	if base.F64_lt(az, bx) != 0 {
		aA = bx
		goto n
	}
o:
	bB = base.F64_sub(ay, base.F64_mul(au, bu))
	*D(p.Add(a, v(u(b))+8)) = bB
	if base.F64_ge(ax, d(0)) != 0 {
		goto an
	}
	bC = d(-3.141592653589793)
ao:
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sub(base.F64_sub(bC, ax), bB)
	bg = 16
	bh = l0 + bg
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	db = *D(p.Add(a, base.MemoryEA(m, v(u(b+bg)), 0, 8)))
	if base.F64_ge(db, d(0)) == 0 {
		goto ap
	}
	if base.F64_ge(bD, d(0)) == 0 {
		goto aq
	}
	bE = d(0)
	if base.F64_lt(aB, bE) != 0 {
		aC = bE
		goto p
	}
q:
	goto l
K:
	b3 = m.G0
	a7 = 16
	aO = b3 - a7
	m.G0 = aO
	b4 = Fn29441(m, b+56, b+64, aO+15)
	a = m.M
	m.G0 = aO + a7
	if b4 == 0 {
		*J(p.Add(a, v(u(l0))+16)) = 4614256656552045848
		*J(p.Add(a, v(u(l0))+8)) = 0
		goto l
	}
	*J(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 4614256656552045848
	goto l
ah:
	cP = *D(p.Add(a, v(u(b))+40))
	S = base.F64_sub(base.F64_mul(n, base.F64_div(t, cP)), base.F64_mul(l, x))
	if base.F64_eq(S, S)&base.F64_eq(c, c) != 0 {
		goto ar
	}
	e = base.F64_add(c, S)
a:
	*D(p.Add(a, v(u(b))+24)) = e
	C = base.F64_add(e, e)
	b7 = m.G0
	P = b7 - 16
	m.G0 = P
	aR = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aR) {
		goto as
	}
	if u(aR) < 1045430272 {
		A = C
		goto j
	}
	cU = Fn11985(m, C, d(0), 0)
	a = m.M
	A = cU
j:
	m.G0 = P + 16
	a1 = e
	au = base.F64_mul(base.F64_mul(base.F64_mul(bt, d(0.5)), base.F64_mul(n, n)), A)
	goto t
ai:
	*J(p.Add(a, v(u(b))+24)) = 4614256656552045848
	a1 = d(3.141592653589793)
	au = aZ
	goto t
ar:
	bj = base.I64_reinterpret_f64(S)
	aQ = base.I32_wrap_i64(j(v(bj) >> 32))
	a9 = base.I32_wrap_i64(bj)
	if aQ+-1072693248|a9 == 0 {
		cQ = Fn11980(m, c)
		a = m.M
		e = cQ
		goto a
	}
	ba = i(u(aQ)>>30) & 2
	aV = base.I64_reinterpret_f64(c)
	X = ba | base.I32_wrap_i64(j(v(aV)>>63))
	O = base.I32_wrap_i64(j(v(aV)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aV) != 0 {
		goto at
	}
	switch X {
	default:
		a0 = c
	case 2:
		goto au
	case 3:
		goto av
	}
v:
	e = a0
	goto a
at:
	Y = aQ & 2147483647
	if Y|a9 != 0 {
		goto aw
	}
	e = base.F64_copysign(d(1.5707963267948966), c)
	goto a
av:
	e = d(-3.141592653589793)
	goto a
au:
	e = d(3.141592653589793)
	goto a
aw:
	if Y != 2146435072 {
		goto ax
	}
	if O == 2146435072 {
		cR = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826144, 8)))
		e = cR
		goto a
	}
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826176, 8)))
	a0 = cT
	goto v
ax:
	if O == 2146435072 {
		goto ay
	}
	if u(O) <= u(Y+67108864) {
		goto az
	}
ay:
	e = base.F64_copysign(d(1.5707963267948966), c)
	goto a
az:
	if ba == 0 {
		goto aA
	}
	if u(O+67108864) < u(Y) {
		T = d(0)
		goto aB
	}
aA:
	cS = Fn11980(m, base.F64_abs(base.F64_div(c, S)))
	a = m.M
	T = cS
aB:
	switch X {
	default:
		a0 = T
		goto v
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
	}
	e = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aD:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto a
aC:
	e = base.F64_neg(T)
	goto a
as:
	if !(u(aR) < 2146435072) {
		A = base.F64_sub(C, C)
		goto j
	}
	b8 = Fn11984(m, C, P)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	at = *D(p.Add(a, u(P)))
	switch b8 & 3 {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	}
	cV = Fn11985(m, at, as, 1)
	a = m.M
	A = cV
	goto j
aG:
	cY = Fn11982(m, at, as)
	a = m.M
	A = base.F64_neg(cY)
	goto j
aF:
	cX = Fn11985(m, at, as, 1)
	a = m.M
	A = base.F64_neg(cX)
	goto j
aE:
	cW = Fn11982(m, at, as)
	a = m.M
	A = cW
	goto j
aj:
	a3 = *D(p.Add(a, v(u(b))+40))
	cZ = *D(p.Add(a, v(u(b))+48))
	U = base.F64_sub(base.F64_mul(a3, base.F64_div(l, cZ)), base.F64_mul(t, x))
	if base.F64_eq(U, U)&base.F64_eq(c, c) != 0 {
		goto aH
	}
	f = base.F64_add(c, U)
b:
	*D(p.Add(a, v(u(b))+16)) = f
	E = base.F64_add(f, f)
	cb = m.G0
	R = cb - 16
	m.G0 = R
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto aI
	}
	if u(aU) < 1045430272 {
		B = E
		goto k
	}
	c4 = Fn11985(m, E, d(0), 0)
	a = m.M
	B = c4
k:
	m.G0 = R + 16
	ax = f
	ay = base.F64_mul(base.F64_mul(base.F64_mul(bt, d(0.5)), base.F64_mul(a3, a3)), B)
	goto u
ak:
	*J(p.Add(a, v(u(b))+16)) = 4614256656552045848
	ax = d(3.141592653589793)
	ay = a2
	goto u
aH:
	bk = base.I64_reinterpret_f64(U)
	aT = base.I32_wrap_i64(j(v(bk) >> 32))
	bc = base.I32_wrap_i64(bk)
	if aT+-1072693248|bc == 0 {
		c0 = Fn11980(m, c)
		a = m.M
		f = c0
		goto b
	}
	bd = i(u(aT)>>30) & 2
	aW = base.I64_reinterpret_f64(c)
	Z = bd | base.I32_wrap_i64(j(v(aW)>>63))
	Q = base.I32_wrap_i64(j(v(aW)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(aW) != 0 {
		goto aJ
	}
	switch Z {
	default:
		a4 = c
	case 2:
		goto aK
	case 3:
		goto aL
	}
w:
	f = a4
	goto b
aJ:
	aa = aT & 2147483647
	if aa|bc != 0 {
		goto aM
	}
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aL:
	f = d(-3.141592653589793)
	goto b
aK:
	f = d(3.141592653589793)
	goto b
aM:
	if aa != 2146435072 {
		goto aN
	}
	if Q == 2146435072 {
		c1 = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826144, 8)))
		f = c1
		goto b
	}
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826176, 8)))
	a4 = c3
	goto w
aN:
	if Q == 2146435072 {
		goto aO
	}
	if u(Q) <= u(aa+67108864) {
		goto aP
	}
aO:
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aP:
	if bd == 0 {
		goto aQ
	}
	if u(Q+67108864) < u(aa) {
		V = d(0)
		goto aR
	}
aQ:
	c2 = Fn11980(m, base.F64_abs(base.F64_div(c, U)))
	a = m.M
	V = c2
aR:
	switch Z {
	default:
		a4 = V
		goto w
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
	}
	f = base.F64_add(base.F64_add(V, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aT:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(V, d(-1.2246467991473532e-16)))
	goto b
aS:
	f = base.F64_neg(V)
	goto b
aI:
	if !(u(aU) < 2146435072) {
		B = base.F64_sub(E, E)
		goto k
	}
	cc = Fn11984(m, E, R)
	a = m.M
	av = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aw = *D(p.Add(a, u(R)))
	switch cc & 3 {
	default:
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	}
	c5 = Fn11985(m, aw, av, 1)
	a = m.M
	B = c5
	goto k
aW:
	c8 = Fn11982(m, aw, av)
	a = m.M
	B = base.F64_neg(c8)
	goto k
aV:
	c7 = Fn11985(m, aw, av, 1)
	a = m.M
	B = base.F64_neg(c7)
	goto k
aU:
	c6 = Fn11982(m, aw, av)
	a = m.M
	B = c6
	goto k
n:
	*D(p.Add(a, u(bf))) = aA
	goto o
al:
	if base.F64_le(bw, d(0)) == 0 {
		goto aX
	}
	bz = d(0)
	if base.F64_gt(az, bz) != 0 {
		aA = bz
		goto n
	}
	goto o
am:
	by = d(3.141592653589793)
	if base.F64_gt(az, by) != 0 {
		aA = by
		goto n
	}
	goto o
aX:
	bA = d(-3.141592653589793)
	if base.F64_lt(az, bA) == 0 {
		goto o
	}
	aA = bA
	goto n
an:
	bC = d(3.141592653589793)
	goto ao
p:
	*D(p.Add(a, u(bh))) = aC
	goto q
ap:
	if base.F64_le(bD, d(0)) == 0 {
		goto aY
	}
	bG = d(0)
	if base.F64_gt(aB, bG) != 0 {
		aC = bG
		goto p
	}
	goto q
aq:
	bF = d(3.141592653589793)
	if base.F64_gt(aB, bF) != 0 {
		aC = bF
		goto p
	}
	goto q
aY:
	bH = d(-3.141592653589793)
	if base.F64_lt(aB, bH) == 0 {
		goto q
	}
	aC = bH
	goto p
}
func Fn35910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bA, c, e, bB, f, g, s, bC, bD, ai, t, aj, bE, w, l, n i
	var ak, al, am, x, L, an, bF, V, ao, N, bG, bH, bI, ap, O, aq i
	var ar, W, as, at, bJ, au, y, av, bK, z, o, q, aw, ax, ay, A i
	var P, az, bL, X, aA, Q, bM, bN, bO, aB, R, aC, aD, Y, aE, aF i
	var Z, aa, aG, aH, aI, aJ, ab, bP, bQ, C, aK, bR, E, bS, aL, bT i
	var aM, aN, bU, ac, aO, aP, aQ, aR, aS, aT, F, aU, aV, aW, aX, aY i
	var H, bV, aZ, a0, a1, a2, bW, bX, ad, bY, bZ, ae, b0, b1, b2, b3 i
	var af, ag, a3, S, a4, a5, G, a6, h, K, a7, b4, T, b5, a8, a9 i
	var ba, b6, bb, bc, b7, bd, be, b8, bf, U, k, ah, b9, bg, ca, bh i
	var cb, bi, bj, bk, cc, r, bl i
	var cd, ce, bm, cf, cg, bn, ch, ci, bo, cj, ck, bp, cl, cm, bq, cn d
	var co, br, bs, cp, bt, bu, cq, bv, cr, cs, bw, bx, ct, by, cu, bz d
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK j
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 j
	var c1, c2, c3, c4, c5, c6, c7, c8 j
	_, _, _, _ = bV, b5, b6, b7
	bA = m.G0
	c = bA - 560
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = l5
	e = Fn30237(m, c+144, l0, l1, l3, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	if f == 100 {
		r = l5
		goto b
	}
	base.MemoryCopy(m, c, l2, i(144))
	g = e + 208
	switch f + -105 {
	case 0:
		goto s
	case 1, 2, 3:
		goto t
	case 4:
		goto u
	default:
	}
	if f == 116 {
		goto g
	}
t:
	if f != 99 {
		goto l
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if bP != 0 {
		goto v
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if bQ == 0 {
		goto h
	}
	C = e + 56
	aK = 0
	bR = m.G0
	E = bR - 16
	m.G0 = E
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	aL = *I(p.Add(a, v(u(g))+36))
	if bS*aL != -1 {
		ac = aK
		goto m
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bT != 2 {
		ac = aK
		goto m
	}
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if aL == 1 {
		goto w
	}
	aM = l0
x:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8)))
	bq = base.F64_sub(cl, cm)
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 8)))
	co = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 8)))
	br = base.F64_sub(cn, co)
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = base.F64_add(base.F64_mul(bq, bq), base.F64_mul(br, br))
	*J(p.Add(a, u(E))) = 0
	bU = Fn29370(m, E+8, E)
	a = m.M
	ac = bU
m:
	m.G0 = E + 16
	if ac != 0 {
		goto h
	}
	aO = 8
	aP = e + aO
	aQ = Fn30040(m, C)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 5
	aR = C + aQ<<4
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8)))
	*J(p.Add(a, u(c))) = cD
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(aR+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aO)), 0, 8))) = cE
	aS = 72
	aT = 56
	F = C + aQ*aT
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(F+aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 8))) = cF
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(F+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cG
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = cH
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(F+aS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 64, 8)))
	*J(p.Add(a, v(u(c))+112)) = cJ
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(F+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = cK
	aU = 1
	aV = *I(p.Add(a, v(u(g))+36))
	aW = Fn30261(m, aP)
	a = m.M
	aX = Fn30251(m, aP)
	a = m.M
	if aV == aU {
		goto y
	}
	aY = aX
z:
	H = aV * aY
	bV = base.B2i32(H == 1)
	if H == 1 {
		goto A
	}
	aZ = aU
B:
	if H != 0 {
		goto C
	}
	a0 = 4
D:
	*I(p.Add(a, v(u(c))+88)) = a0
	if H == 1 {
		goto E
	}
	a1 = 2
F:
	if H != 0 {
		goto G
	}
	a2 = 4
H:
	*I(p.Add(a, v(u(c))+32)) = a2
	if aW != 0 {
		goto I
	}
	bW = Fn30263(m, l0)
	a = m.M
	ad = bW
J:
	bs = *D(p.Add(a, u(c)))
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	bt = base.F64_sub(bs, cp)
	bu = *D(p.Add(a, v(u(c))+8))
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	bv = base.F64_sub(bu, cq)
	*D(p.Add(a, v(u(c))+80)) = base.F64_add(base.F64_mul(bt, bt), base.F64_mul(bv, bv))
	if aX != 0 {
		goto K
	}
	bY = Fn30263(m, l1)
	a = m.M
	cr = *D(p.Add(a, v(u(c))+8))
	cs = *D(p.Add(a, u(c)))
	ae = bY
	bw = cs
	bx = cr
L:
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	by = base.F64_sub(bw, ct)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	bz = base.F64_sub(bx, cu)
	*D(p.Add(a, v(u(c))+136)) = base.F64_add(base.F64_mul(by, by), base.F64_mul(bz, bz))
f:
	Fn35915(m, l5, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	r = l5
b:
	m.G0 = c + 560
	return r
a:
	return 0
e:
	cb = *I(p.Add(a, v(u(e))+56))
	if cb == 0 {
		r = l5
		goto b
	}
	bi = 72
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = c1
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = c2
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bi)), 0, 8))) = c3
	bj = 128
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = c4
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bj)), 0, 8))) = c5
	*I(p.Add(a, v(u(c))+16)) = 0
	bk = 4
	*I(p.Add(a, v(u(c))+88)) = bk
	*I(p.Add(a, v(u(c))+32)) = bk
	c6 = *J(p.Add(a, v(u(e))+64))
	*J(p.Add(a, u(c))) = c6
	c7 = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+56)) = c7
	c8 = *J(p.Add(a, v(u(e))+120))
	*J(p.Add(a, v(u(c))+112)) = c8
	goto f
h:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if b3 != 0 {
		goto M
	}
	af = 56
	ag = e + af
	a3 = 8
	S = e + a3
	a4 = Fn30040(m, ag)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 6
	a5 = ag + a4<<4
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 8)))
	*J(p.Add(a, u(c))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(a5+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a3)), 0, 8))) = cM
	G = ag + a4*af
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = cN
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(G+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cO
	a6 = 72
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(G+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 8)))
	*J(p.Add(a, v(u(c))+112)) = cQ
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(G+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cR
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(G+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = cS
	h = Fn30260(m, S)
	a = m.M
	K = Fn30261(m, S)
	a = m.M
	a7 = Fn30250(m, S)
	a = m.M
	if K != a7 {
		goto n
	}
	b4 = Fn30266(m, S)
	a = m.M
	if b4*h != -1 {
		goto N
	}
	T = 1
	b5 = base.B2i32(h == T)
	if h == T {
		goto O
	}
	a8 = T
P:
	*I(p.Add(a, v(u(c))+88)) = a8
	if h == T {
		goto Q
	}
	a9 = 2
R:
	*I(p.Add(a, v(u(c))+32)) = a9
i:
	if f != 99 {
		goto S
	}
	*I(p.Add(a, v(u(c))+16)) = 5
S:
	Fn35915(m, l5, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
T:
	bh = f + -97
	if 18 < u(bh) {
		goto U
	}
	if i(1)<<(uint(bh)%32)&262177 != 0 {
		goto e
	}
U:
	if f != 48 {
		r = l5
		goto b
	}
	goto e
l:
	switch f + -97 {
	case 0, 5:
		goto e
	case 1, 2, 3:
		r = l5
		goto b
	case 4:
		goto h
	default:
	}
	if f == 48 {
		goto e
	}
	if f == 115 {
		goto e
	}
	r = l5
	goto b
g:
	Fn30247(m, l0, l1, c, e+56, g, e+8, l3)
	a = m.M
	Fn35915(m, l5, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto l
s:
	Z = 56
	aa = e + Z
	aG = 2
	*I(p.Add(a, v(u(c))+16)) = aG
	bl = 72
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(e+bl)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, u(c))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bl)), 0, 8))) = cx
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = cz
	aH = 128
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aH)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(e+aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 64, 8)))
	*J(p.Add(a, v(u(c))+112)) = cC
	aI = c + 32
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	ab = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+base.B2i32(aJ != ab)*Z)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+base.B2i32(aJ == ab)*Z)), 0, 4))) = aG
	goto f
u:
	s = e + 56
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if bC != 1 {
		goto V
	}
	bD = m.G0
	ai = 16
	t = bD - ai
	m.G0 = t
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	bm = base.F64_sub(cd, ce)
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 8)))
	bn = base.F64_sub(cf, cg)
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.F64_add(base.F64_mul(bm, bm), base.F64_mul(bn, bn))
	*J(p.Add(a, u(t))) = 0
	bE = Fn29370(m, t+8, t)
	a = m.M
	m.G0 = t + ai
	if bE != 0 {
		goto g
	}
	w = e + 8
	Fn30249(m, c, 4, s, g)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	n = Fn30250(m, w)
	a = m.M
	if l != 0-n {
		goto W
	}
	ak = c + 32
	al = -1
	am = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+base.B2i32(n == al)*am)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+base.B2i32(n != al)*am)), 0, 4))) = 1
c:
	goto f
V:
	bJ = m.G0
	au = 16
	y = bJ - au
	m.G0 = y
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	bo = base.F64_sub(ch, ci)
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 8)))
	bp = base.F64_sub(cj, ck)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_add(base.F64_mul(bo, bo), base.F64_mul(bp, bp))
	*J(p.Add(a, u(y))) = 0
	bK = Fn29370(m, y+8, y)
	a = m.M
	m.G0 = y + au
	if bK != 0 {
		goto g
	}
	z = e + 32
	Fn30249(m, c, 4, s, g)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	q = Fn30250(m, z)
	a = m.M
	if o != 0-q {
		goto X
	}
	aw = c + 32
	ax = -1
	ay = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(aw+base.B2i32(q != ax)*ay)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aw+base.B2i32(q == ax)*ay)), 0, 4))) = 1
d:
	goto f
W:
	x = Fn30251(m, w)
	a = m.M
	L = Fn30252(m, w)
	a = m.M
	if n&l != -1 {
		goto Y
	}
	if x == 1 {
		an = 2
		*I(p.Add(a, v(u(c))+88)) = an
		*I(p.Add(a, v(u(c))+32)) = an
		bF = 1
		*B(p.Add(a, v(u(c))+20)) = b(bF)
		goto c
	}
Y:
	if l != 1 {
		goto j
	}
	if n != 1 {
		goto j
	}
	if x != -1 {
		goto j
	}
	V = 1
	*I(p.Add(a, v(u(c))+32)) = V
	*B(p.Add(a, v(u(c))+20)) = b(V)
	if L == -1 {
		goto Z
	}
	ao = 3
aa:
	*I(p.Add(a, v(u(c))+88)) = ao
	goto c
j:
	if l != n {
		goto o
	}
	if l != x {
		goto o
	}
	N = base.B2i32(x == 1) ^ base.B2i32(L == 0)
	if L*l != -1 {
		O = N
		goto p
	}
	bG = Fn30253(m, w)
	a = m.M
	bH = Fn30254(m, w)
	a = m.M
	if bG*bH != 1 {
		O = N
		goto p
	}
	bI = Fn30255(m, w)
	a = m.M
	if bI*L == -1 {
		goto ab
	}
	ap = N
ac:
	O = ap
p:
	aq = c + 32
	ar = 56
	W = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+O*ar)), 0, 4))) = W
	*B(p.Add(a, v(u(c))+20)) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+(O^W)*ar)), 0, 4))) = 2
	goto c
Z:
	ao = V
	goto aa
o:
	if n != 0 {
		goto ad
	}
	if l != x {
		goto ae
	}
	Fn30256(m, l0, l1, l3, 1, 2, c)
	a = m.M
	goto c
ab:
	ap = N ^ 1
	goto ac
ad:
	*I(p.Add(a, v(u(c))+16)) = 8
	goto c
ae:
	*I(p.Add(a, v(u(c))+88)) = 3
	as = 1
	if x == as {
		goto af
	}
	at = as
ag:
	*I(p.Add(a, v(u(c))+32)) = at
	goto c
af:
	at = 2
	goto ag
X:
	A = Fn30251(m, z)
	a = m.M
	P = Fn30252(m, z)
	a = m.M
	if q&o != -1 {
		goto ah
	}
	if A == 1 {
		az = 2
		*I(p.Add(a, v(u(c))+88)) = az
		*I(p.Add(a, v(u(c))+32)) = az
		bL = 1
		*B(p.Add(a, v(u(c))+20)) = b(bL)
		goto d
	}
ah:
	if o != 1 {
		goto k
	}
	if q != 1 {
		goto k
	}
	if A != -1 {
		goto k
	}
	X = 1
	*I(p.Add(a, v(u(c))+88)) = X
	*B(p.Add(a, v(u(c))+20)) = b(X)
	if P == -1 {
		goto ai
	}
	aA = 3
aj:
	*I(p.Add(a, v(u(c))+32)) = aA
	goto d
k:
	if o != q {
		goto q
	}
	if o != A {
		goto q
	}
	Q = base.B2i32(A == 1) ^ base.B2i32(P != 0)
	if P*o != -1 {
		R = Q
		goto r
	}
	bM = Fn30253(m, z)
	a = m.M
	bN = Fn30254(m, z)
	a = m.M
	if bM*bN != 1 {
		R = Q
		goto r
	}
	bO = Fn30255(m, z)
	a = m.M
	if bO*P == -1 {
		goto ak
	}
	aB = Q
al:
	R = aB
r:
	aC = c + 32
	aD = 56
	Y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+R*aD)), 0, 4))) = Y
	*B(p.Add(a, v(u(c))+20)) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+(R^Y)*aD)), 0, 4))) = 2
	goto d
ai:
	aA = X
	goto aj
q:
	if q != 0 {
		goto am
	}
	if o != A {
		goto an
	}
	Fn30257(m, l1, l0, l3, 1, 2, c)
	a = m.M
	goto d
ak:
	aB = Q ^ 1
	goto al
am:
	*I(p.Add(a, v(u(c))+16)) = 8
	goto d
an:
	*I(p.Add(a, v(u(c))+32)) = 3
	aE = 1
	if A == aE {
		goto ao
	}
	aF = aE
ap:
	*I(p.Add(a, v(u(c))+88)) = aF
	goto d
ao:
	aF = 2
	goto ap
v:
	Fn35914(m, l0, l1, c, c+412, e, e+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, v(u(c))+412))
	r = b1
	goto b
w:
	aM = l1
	goto x
y:
	aY = aW
	goto z
A:
	aZ = 2
	goto B
C:
	a0 = aZ
	goto D
E:
	a1 = 1
	goto F
G:
	a2 = a1
	goto H
I:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ad = bX
	goto J
K:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = bZ
	bw = bs
	bx = bu
	goto L
M:
	base.MemoryCopy(m, c+416, c, i(144))
	bf = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 4))) = bf
	*I(p.Add(a, v(u(c))+448)) = bf
	U = e + 64
	k = c + 264
	ah = 0
aq:
	b9 = *I(p.Add(a, v(u(e))+56))
	if u(b9) <= u(ah) {
		goto T
	}
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 8))) = cT
	bg = 8
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(U+bg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 8))) = cU
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+472)), 0, 8))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(k+bg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 8))) = cW
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8))) = cX
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+480)), 0, 8))) = cY
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 8))) = cZ
	*I(p.Add(a, v(u(c))+432)) = 0
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, v(u(c))+416)) = c0
	Fn35915(m, l5, c+416)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	U = U + 16
	k = k + 56
	ah = ah + 1
	goto aq
n:
	if a7*K == -1 {
		goto ar
	}
	b6 = base.B2i32(h == -1)
	if h == -1 {
		goto as
	}
	bb = 2
at:
	*I(p.Add(a, v(u(c))+88)) = bb
	if h == -1 {
		goto au
	}
	bc = 1
av:
	*I(p.Add(a, v(u(c))+32)) = bc
	goto i
N:
	if h != 0 {
		goto n
	}
	ba = 2
	Fn30256(m, l0, l1, l3, ba, ba, c)
	a = m.M
	goto i
O:
	a8 = 2
	goto P
Q:
	a9 = 1
	goto R
ar:
	b7 = base.B2i32(K == -1)
	if K == -1 {
		goto aw
	}
	bd = 2
ax:
	*I(p.Add(a, v(u(c))+88)) = bd
	if K == -1 {
		goto ay
	}
	be = 1
az:
	*I(p.Add(a, v(u(c))+32)) = be
	goto i
as:
	bb = 1
	goto at
au:
	bc = 2
	goto av
aw:
	bd = 1
	goto ax
ay:
	be = 2
	goto az
}
func Fn42639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b8, c, bE, b9, b, ca, cb, cc, cd, ce, F, cf, cg, ch, ci, cj i
	var ck, cl, cm, cn, co, G, cp, cq, cr, cs, ct, cu, H, cv, cw, cx i
	var cy, cz, cA, cB, cC, cD, K, cE, cF, cG, cH, cI, cJ, cK, cL, cM i
	var L, cN, cO, cP, cQ, cR, cS, cT, cU, cV, N, cW, cX, cY, cZ, c0 i
	var c1, c2, c3, c4, c5, c6, c7, c8, ag, bd, c9, da, ah, be, db, dc i
	var ai, bf, dd, de, aj, bg, df, dg, ak, bh, dh, di, al, bi, dj, dk i
	var am, bj, dl, dm, an, bk, dn, bl, bF, bG, aF, ao, aG, do, ap, bm i
	var dp, dq, aq, bn, dr, O, ar, bH, ds, dt, du, dv, as, bo, dw, at i
	var dx, au, bp, dy, P, av, bI, dz, aw, bq, dA, dB, ax, br, dC, dD i
	var ay, bs, dE, dF, az, bt, dG i
	var bJ, dH, e, o, g, q, dI, aH, aI, dJ, dK, dL, dM, Q, dN, aJ d
	var aK, dO, dP, dQ, dR, R, dS, aL, aM, dT, dU, dV, dW, T, dX, aN d
	var aO, dY, dZ, d0, d1, U, d2, aP, aQ, d3, d4, d5, d6, V, d7, aR d
	var aS, d8, d9, ea, eb, W, ec, aT, aU, ed, ee, ef, eg, X, bK, eh d
	var aV, aW, ei, ej, ek, el, Y, bL, z, aA, em, en, eo, aB, ep, bu d
	var h, bM, bN, bv, aC, eq, aX, aY, er, es, et, eu, Z, ev, ew, ex d
	var ey, aZ, A, B, s, bw, t, bO, bP, ez, eA, bQ, bR, bx, a0, r d
	var eB, a1, a2, eC, eD, eE, eF, f, w, bS, l, bT, af, bU, bV, aD d
	var bW, by, bX, bY, aE, eG, a3, a4, eH, eI, eJ, eK, aa, C, E, x d
	var bz, y, bZ, b0, eL, eM, b1, b2, bA, bB, b3, eN, k, n, b4, eO d
	var a5, a6, eP, eQ, eR, eS, ab, eT, a7, a8, eU, eV, eW, eX, ac, eY d
	var a9, ba, eZ, e0, e1, e2, ad, e3, bb, bc, e4, e5, e6, e7, ae d
	var e8, e9, fa, fb, fc, fd, fe, ff, b5, bC, b6, bD, b7 j
	_ = c3
	b8 = m.G0
	c = b8 - 32
	m.G0 = c
	bE = Fn9012(m, 344)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto D
	}
	b = Fn41958(m, bE, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10950456
	cb = base.AtomicLoad32_8u(m, i(0), i(18375424))
	if cb&1 != 0 {
		goto y
	}
	cc = Fn8947(m, 18375424)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto t
	}
	if cc == 0 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375416, 8))) = 4609753056924675352
	Fn8949(m, 18375424)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto t
	}
y:
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = bJ
	*D(p.Add(a, v(u(b))+296)) = base.F64_div(d(1), bJ)
	F = Fn9646(m, c+12, 543483)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn41899(m, l1, F, c+24)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto E
	}
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cm {
		goto F
	}
	cn = *I(p.Add(a, u(F)))
	co = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, cn, co&2147483647)
	a = m.M
F:
	if cg == 0 {
		goto G
	}
	G = Fn9646(m, c+12, 499123)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dH = Fn41900(m, l1, G)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto H
	}
	ds = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ds {
		goto I
	}
	dt = *I(p.Add(a, u(G)))
	du = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, dt, du&2147483647)
	a = m.M
I:
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	dv = m.G0
	as = dv - 16
	m.G0 = as
	bo = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(bo) {
		goto J
	}
	if u(bo) < 1045430272 {
		f = r
		goto c
	}
	eB = Fn11985(m, r, d(0), 0)
	a = m.M
	f = eB
c:
	m.G0 = as + 16
	bD = base.I64_reinterpret_f64(f)
	at = base.I32_wrap_i64(j(v(bD)>>32)) & 2147483647
	if u(at) < 1072693248 {
		goto K
	}
	if at+-1072693248|base.I32_wrap_i64(bD) != 0 {
		goto L
	}
	aE = base.F64_add(base.F64_mul(f, d(1.5707963267948966)), d(7.52316384526264e-37))
u:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8))) = aE
	dx = m.G0
	au = dx - 16
	m.G0 = au
	bp = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(bp) {
		goto M
	}
	if u(bp) < 1044816030 {
		aa = d(1)
		goto d
	}
	eG = Fn11982(m, r, d(0))
	a = m.M
	aa = eG
d:
	m.G0 = au + 16
	C = base.F64_div(aa, base.F64_mul(f, d(0)))
	b7 = base.I64_reinterpret_f64(C)
	P = base.I32_wrap_i64(j(v(b7)>>32)) & 2147483647
	if u(P) < 1141899264 {
		goto N
	}
	if base.F64_ne(C, C) != 0 {
		bA = C
		goto v
	}
	bB = base.F64_copysign(d(1.5707963267948966), C)
z:
	b3 = base.F64_add(dH, bB)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = b3
	eN = *D(p.Add(a, base.MemoryEA(m, 0, 18375416, 8)))
	k = b3
	n = aE
	b4 = eN
O:
	*J(p.Add(a, v(u(b))+32)) = 0
	dz = m.G0
	aw = dz - 16
	m.G0 = aw
	bq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(bq) {
		goto P
	}
	if u(bq) < 1044816030 {
		ab = d(1)
		goto e
	}
	eO = Fn11982(m, n, d(0))
	a = m.M
	ab = eO
e:
	m.G0 = aw + 16
	*D(p.Add(a, v(u(b))+320)) = ab
	*D(p.Add(a, v(u(b))+72)) = base.F64_add(b4, k)
	dB = m.G0
	ax = dB - 16
	m.G0 = ax
	br = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(br) {
		goto Q
	}
	if u(br) < 1044816030 {
		ac = d(1)
		goto f
	}
	eT = Fn11982(m, k, d(0))
	a = m.M
	ac = eT
f:
	m.G0 = ax + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 8))) = ac
	dD = m.G0
	ay = dD - 16
	m.G0 = ay
	bs = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(bs) {
		goto R
	}
	if u(bs) < 1045430272 {
		ad = n
		goto g
	}
	eY = Fn11985(m, n, d(0), 0)
	a = m.M
	ad = eY
g:
	m.G0 = ay + 16
	*D(p.Add(a, v(u(b))+312)) = ad
	dF = m.G0
	az = dF - 16
	m.G0 = az
	bt = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(bt) {
		goto S
	}
	if u(bt) < 1045430272 {
		ae = k
		goto h
	}
	e3 = Fn11985(m, k, d(0), 0)
	a = m.M
	ae = e3
h:
	m.G0 = az + 16
	*D(p.Add(a, v(u(b))+328)) = ae
	*I(p.Add(a, u(b))) = 10949992
	m.G0 = c + 32
	return b
T:
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < c5 {
		goto U
	}
	c6 = *I(p.Add(a, u(N)))
	c7 = *I(p.Add(a, v(u(N))+8))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
U:
	c8 = m.G0
	ag = c8 - 16
	m.G0 = ag
	bd = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bd) {
		goto V
	}
	if u(bd) < 1044816030 {
		Q = d(1)
		goto i
	}
	dI = Fn11982(m, e, d(0))
	a = m.M
	Q = dI
i:
	m.G0 = ag + 16
	da = m.G0
	ah = da - 16
	m.G0 = ah
	be = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(be) {
		goto W
	}
	if u(be) < 1045430272 {
		R = o
		goto j
	}
	dN = Fn11985(m, o, d(0), 0)
	a = m.M
	R = dN
j:
	m.G0 = ah + 16
	dc = m.G0
	ai = dc - 16
	m.G0 = ai
	bf = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bf) {
		goto X
	}
	if u(bf) < 1045430272 {
		T = g
		goto k
	}
	dS = Fn11985(m, g, d(0), 0)
	a = m.M
	T = dS
k:
	m.G0 = ai + 16
	de = m.G0
	aj = de - 16
	m.G0 = aj
	bg = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bg) {
		goto Y
	}
	if u(bg) < 1045430272 {
		U = e
		goto l
	}
	dX = Fn11985(m, e, d(0), 0)
	a = m.M
	U = dX
l:
	m.G0 = aj + 16
	dg = m.G0
	ak = dg - 16
	m.G0 = ak
	bh = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(bh) {
		goto Z
	}
	if u(bh) < 1044816030 {
		V = d(1)
		goto m
	}
	d2 = Fn11982(m, o, d(0))
	a = m.M
	V = d2
m:
	m.G0 = ak + 16
	di = m.G0
	al = di - 16
	m.G0 = al
	bi = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(bi) {
		goto aa
	}
	if u(bi) < 1045430272 {
		W = q
		goto n
	}
	d7 = Fn11985(m, q, d(0), 0)
	a = m.M
	W = d7
n:
	m.G0 = al + 16
	dk = m.G0
	am = dk - 16
	m.G0 = am
	bj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(bj) {
		goto ab
	}
	if u(bj) < 1044816030 {
		X = d(1)
		goto o
	}
	ec = Fn11982(m, q, d(0))
	a = m.M
	X = ec
o:
	m.G0 = am + 16
	bK = base.F64_mul(Q, R)
	dm = m.G0
	an = dm - 16
	m.G0 = an
	bk = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bk) {
		goto ac
	}
	if u(bk) < 1044816030 {
		Y = d(1)
		goto p
	}
	eh = Fn11982(m, g, d(0))
	a = m.M
	Y = eh
p:
	m.G0 = an + 16
	bL = base.F64_mul(U, V)
	z = base.F64_sub(base.F64_mul(bK, Y), base.F64_mul(X, bL))
	aA = base.F64_sub(base.F64_mul(bL, W), base.F64_mul(bK, T))
	if base.F64_eq(aA, aA)&base.F64_eq(z, z) != 0 {
		goto ad
	}
	h = base.F64_add(z, aA)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = h
	bM = *D(p.Add(a, base.MemoryEA(m, 0, 18375416, 8)))
	if base.F64_ne(g, base.F64_neg(bM)) != 0 {
		bv = h
		goto ae
	}
	bN = base.F64_neg(h)
	*D(p.Add(a, v(u(b))+328)) = bN
	bv = bN
ae:
	aC = base.F64_sub(bv, g)
	do = m.G0
	ap = do - 16
	m.G0 = ap
	bm = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aC))>>32)) & 2147483647
	if 1072243195 < u(bm) {
		goto af
	}
	if u(bm) < 1044816030 {
		Z = d(1)
		goto q
	}
	eq = Fn11982(m, aC, d(0))
	a = m.M
	Z = eq
q:
	m.G0 = ap + 16
	dq = m.G0
	aq = dq - 16
	m.G0 = aq
	bn = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bn) {
		goto ag
	}
	if u(bn) < 1044381696 {
		aZ = e
		goto w
	}
	ev = Fn11988(m, e, d(0), 0)
	a = m.M
	aZ = ev
w:
	m.G0 = aq + 16
	A = base.F64_div(base.F64_neg(Z), aZ)
	b6 = base.I64_reinterpret_f64(A)
	O = base.I32_wrap_i64(j(v(b6)>>32)) & 2147483647
	if u(O) < 1141899264 {
		goto ah
	}
	if base.F64_ne(A, A) != 0 {
		bx = A
		goto x
	}
	a0 = base.F64_copysign(d(1.5707963267948966), A)
A:
	*D(p.Add(a, v(u(b))+312)) = a0
	k = bv
	n = a0
	b4 = bM
	goto O
t:
	c4 = i(m.ExcTag)
	ff = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, bE, 344)
	a = m.M
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(ff)
		m.ExcPending = 1
	}
D:
	return 0
a:
	c2 = i(m.ExcTag)
	fe = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	c3 = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(fe)
		m.ExcPending = 1
	}
	goto t
E:
	ci = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cj {
		goto ai
	}
	ck = *I(p.Add(a, u(F)))
	cl = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto a
G:
	H = Fn9646(m, c+12, 1071258)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = Fn41900(m, l1, H)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto aj
	}
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cB {
		goto ak
	}
	cC = *I(p.Add(a, u(H)))
	cD = *I(p.Add(a, v(u(H))+8))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
ak:
	K = Fn9646(m, c+12, 1062904)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	o = Fn41900(m, l1, K)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto al
	}
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cK {
		goto am
	}
	cL = *I(p.Add(a, u(K)))
	cM = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, cL, cM&2147483647)
	a = m.M
am:
	L = Fn9646(m, c+12, 1071266)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	g = Fn41900(m, l1, L)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto an
	}
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < cT {
		goto ao
	}
	cU = *I(p.Add(a, u(L)))
	cV = *I(p.Add(a, v(u(L))+8))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
ao:
	N = Fn9646(m, c+12, 1062912)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	q = Fn41900(m, l1, N)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto ap
	}
	goto T
H:
	cr = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cs {
		goto aq
	}
	ct = *I(p.Add(a, u(G)))
	cu = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
aq:
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto a
aj:
	cx = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cy {
		goto ar
	}
	cz = *I(p.Add(a, u(H)))
	cA = *I(p.Add(a, v(u(H))+8))
	Fn9018(m, cz, cA&2147483647)
	a = m.M
ar:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto a
al:
	cG = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cH {
		goto as
	}
	cI = *I(p.Add(a, u(K)))
	cJ = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, cI, cJ&2147483647)
	a = m.M
as:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto a
an:
	cP = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < cQ {
		goto at
	}
	cR = *I(p.Add(a, u(L)))
	cS = *I(p.Add(a, v(u(L))+8))
	Fn9018(m, cR, cS&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto a
ap:
	cY = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < cZ {
		goto au
	}
	c0 = *I(p.Add(a, u(N)))
	c1 = *I(p.Add(a, v(u(N))+8))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
	goto a
V:
	if !(u(bd) < 2146435072) {
		Q = base.F64_sub(e, e)
		goto i
	}
	c9 = Fn11984(m, e, ag)
	a = m.M
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	aI = *D(p.Add(a, u(ag)))
	switch c9 & 3 {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	}
	dJ = Fn11982(m, aI, aH)
	a = m.M
	Q = dJ
	goto i
ax:
	dM = Fn11985(m, aI, aH, 1)
	a = m.M
	Q = dM
	goto i
aw:
	dL = Fn11982(m, aI, aH)
	a = m.M
	Q = base.F64_neg(dL)
	goto i
av:
	dK = Fn11985(m, aI, aH, 1)
	a = m.M
	Q = base.F64_neg(dK)
	goto i
W:
	if !(u(be) < 2146435072) {
		R = base.F64_sub(o, o)
		goto j
	}
	db = Fn11984(m, o, ah)
	a = m.M
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	aK = *D(p.Add(a, u(ah)))
	switch db & 3 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	dO = Fn11985(m, aK, aJ, 1)
	a = m.M
	R = dO
	goto j
aA:
	dR = Fn11982(m, aK, aJ)
	a = m.M
	R = base.F64_neg(dR)
	goto j
az:
	dQ = Fn11985(m, aK, aJ, 1)
	a = m.M
	R = base.F64_neg(dQ)
	goto j
ay:
	dP = Fn11982(m, aK, aJ)
	a = m.M
	R = dP
	goto j
X:
	if !(u(bf) < 2146435072) {
		T = base.F64_sub(g, g)
		goto k
	}
	dd = Fn11984(m, g, ai)
	a = m.M
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aM = *D(p.Add(a, u(ai)))
	switch dd & 3 {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	}
	dT = Fn11985(m, aM, aL, 1)
	a = m.M
	T = dT
	goto k
aD:
	dW = Fn11982(m, aM, aL)
	a = m.M
	T = base.F64_neg(dW)
	goto k
aC:
	dV = Fn11985(m, aM, aL, 1)
	a = m.M
	T = base.F64_neg(dV)
	goto k
aB:
	dU = Fn11982(m, aM, aL)
	a = m.M
	T = dU
	goto k
Y:
	if !(u(bg) < 2146435072) {
		U = base.F64_sub(e, e)
		goto l
	}
	df = Fn11984(m, e, aj)
	a = m.M
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	aO = *D(p.Add(a, u(aj)))
	switch df & 3 {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	}
	dY = Fn11985(m, aO, aN, 1)
	a = m.M
	U = dY
	goto l
aG:
	d1 = Fn11982(m, aO, aN)
	a = m.M
	U = base.F64_neg(d1)
	goto l
aF:
	d0 = Fn11985(m, aO, aN, 1)
	a = m.M
	U = base.F64_neg(d0)
	goto l
aE:
	dZ = Fn11982(m, aO, aN)
	a = m.M
	U = dZ
	goto l
Z:
	if !(u(bh) < 2146435072) {
		V = base.F64_sub(o, o)
		goto m
	}
	dh = Fn11984(m, o, ak)
	a = m.M
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aQ = *D(p.Add(a, u(ak)))
	switch dh & 3 {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	d3 = Fn11982(m, aQ, aP)
	a = m.M
	V = d3
	goto m
aJ:
	d6 = Fn11985(m, aQ, aP, 1)
	a = m.M
	V = d6
	goto m
aI:
	d5 = Fn11982(m, aQ, aP)
	a = m.M
	V = base.F64_neg(d5)
	goto m
aH:
	d4 = Fn11985(m, aQ, aP, 1)
	a = m.M
	V = base.F64_neg(d4)
	goto m
aa:
	if !(u(bi) < 2146435072) {
		W = base.F64_sub(q, q)
		goto n
	}
	dj = Fn11984(m, q, al)
	a = m.M
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	aS = *D(p.Add(a, u(al)))
	switch dj & 3 {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	}
	d8 = Fn11985(m, aS, aR, 1)
	a = m.M
	W = d8
	goto n
aM:
	eb = Fn11982(m, aS, aR)
	a = m.M
	W = base.F64_neg(eb)
	goto n
aL:
	ea = Fn11985(m, aS, aR, 1)
	a = m.M
	W = base.F64_neg(ea)
	goto n
aK:
	d9 = Fn11982(m, aS, aR)
	a = m.M
	W = d9
	goto n
ab:
	if !(u(bj) < 2146435072) {
		X = base.F64_sub(q, q)
		goto o
	}
	dl = Fn11984(m, q, am)
	a = m.M
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	aU = *D(p.Add(a, u(am)))
	switch dl & 3 {
	default:
	case 1:
		goto aN
	case 2:
		goto aO
	case 3:
		goto aP
	}
	ed = Fn11982(m, aU, aT)
	a = m.M
	X = ed
	goto o
aP:
	eg = Fn11985(m, aU, aT, 1)
	a = m.M
	X = eg
	goto o
aO:
	ef = Fn11982(m, aU, aT)
	a = m.M
	X = base.F64_neg(ef)
	goto o
aN:
	ee = Fn11985(m, aU, aT, 1)
	a = m.M
	X = base.F64_neg(ee)
	goto o
ac:
	if !(u(bk) < 2146435072) {
		Y = base.F64_sub(g, g)
		goto p
	}
	dn = Fn11984(m, g, an)
	a = m.M
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	aW = *D(p.Add(a, u(an)))
	switch dn & 3 {
	default:
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	}
	ei = Fn11982(m, aW, aV)
	a = m.M
	Y = ei
	goto p
aS:
	el = Fn11985(m, aW, aV, 1)
	a = m.M
	Y = el
	goto p
aR:
	ek = Fn11982(m, aW, aV)
	a = m.M
	Y = base.F64_neg(ek)
	goto p
aQ:
	ej = Fn11985(m, aW, aV, 1)
	a = m.M
	Y = base.F64_neg(ej)
	goto p
ad:
	b5 = base.I64_reinterpret_f64(aA)
	bl = base.I32_wrap_i64(j(v(b5) >> 32))
	bF = base.I32_wrap_i64(b5)
	if bl+-1072693248|bF == 0 {
		em = Fn11980(m, z)
		a = m.M
		h = em
		goto b
	}
	bG = i(u(bl)>>30) & 2
	bC = base.I64_reinterpret_f64(z)
	aF = bG | base.I32_wrap_i64(j(v(bC)>>63))
	ao = base.I32_wrap_i64(j(v(bC)>>32)) & 2147483647
	if ao|base.I32_wrap_i64(bC) != 0 {
		goto aT
	}
	switch aF {
	default:
		bu = z
	case 2:
		goto aU
	case 3:
		goto aV
	}
B:
	h = bu
	goto b
aT:
	aG = bl & 2147483647
	if aG|bF != 0 {
		goto aW
	}
	h = base.F64_copysign(d(1.5707963267948966), z)
	goto b
aV:
	h = d(-3.141592653589793)
	goto b
aU:
	h = d(3.141592653589793)
	goto b
aW:
	if aG != 2146435072 {
		goto aX
	}
	if ao == 2146435072 {
		en = *D(p.Add(a, base.MemoryEA(m, v(u(aF<<3)), 9826144, 8)))
		h = en
		goto b
	}
	ep = *D(p.Add(a, base.MemoryEA(m, v(u(aF<<3)), 9826176, 8)))
	bu = ep
	goto B
aX:
	if ao == 2146435072 {
		goto aY
	}
	if u(ao) <= u(aG+67108864) {
		goto aZ
	}
aY:
	h = base.F64_copysign(d(1.5707963267948966), z)
	goto b
aZ:
	if bG == 0 {
		goto a0
	}
	if u(ao+67108864) < u(aG) {
		aB = d(0)
		goto a1
	}
a0:
	eo = Fn11980(m, base.F64_abs(base.F64_div(z, aA)))
	a = m.M
	aB = eo
a1:
	switch aF {
	default:
		bu = aB
		goto B
	case 1:
		goto a2
	case 2:
		goto a3
	case 3:
	}
	h = base.F64_add(base.F64_add(aB, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
a3:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(aB, d(-1.2246467991473532e-16)))
	goto b
a2:
	h = base.F64_neg(aB)
	goto b
af:
	if !(u(bm) < 2146435072) {
		Z = base.F64_sub(aC, aC)
		goto q
	}
	dp = Fn11984(m, aC, ap)
	a = m.M
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	aY = *D(p.Add(a, u(ap)))
	switch dp & 3 {
	default:
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	}
	er = Fn11982(m, aY, aX)
	a = m.M
	Z = er
	goto q
a6:
	eu = Fn11985(m, aY, aX, 1)
	a = m.M
	Z = eu
	goto q
a5:
	et = Fn11982(m, aY, aX)
	a = m.M
	Z = base.F64_neg(et)
	goto q
a4:
	es = Fn11985(m, aY, aX, 1)
	a = m.M
	Z = base.F64_neg(es)
	goto q
ag:
	if !(u(bn) < 2146435072) {
		aZ = base.F64_sub(e, e)
		goto w
	}
	dr = Fn11984(m, e, aq)
	a = m.M
	ew = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ex = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	ey = Fn11988(m, ew, ex, dr&1)
	a = m.M
	aZ = ey
	goto w
x:
	a0 = bx
	goto A
ah:
	if 1071382527 < u(O) {
		goto a7
	}
	if 1044381696 <= u(O) {
		s = A
		ar = -1
		goto r
	}
	bx = A
	goto x
r:
	bw = base.F64_mul(s, s)
	t = base.F64_mul(bw, bw)
	bO = base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bP = base.F64_mul(bw, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(O) {
		goto a8
	}
	a0 = base.F64_sub(s, base.F64_mul(s, base.F64_add(bO, bP)))
	goto A
a7:
	B = base.F64_abs(A)
	if 1072889855 < u(O) {
		goto a9
	}
	if 1072037887 < u(O) {
		goto ba
	}
	s = base.F64_div(base.F64_add(base.F64_add(B, B), d(-1)), base.F64_add(B, d(2)))
	ar = 0
	goto r
a9:
	if 1073971199 < u(O) {
		goto bb
	}
	s = base.F64_div(base.F64_add(B, d(-1.5)), base.F64_add(base.F64_mul(B, d(1.5)), d(1)))
	ar = 2
	goto r
ba:
	s = base.F64_div(base.F64_add(B, d(-1)), base.F64_add(B, d(1)))
	ar = 1
	goto r
bb:
	s = base.F64_div(d(-1), B)
	ar = 3
	goto r
a8:
	bH = ar << 3
	ez = *D(p.Add(a, base.MemoryEA(m, v(u(bH)), 9826080, 8)))
	eA = *D(p.Add(a, base.MemoryEA(m, v(u(bH)), 9826112, 8)))
	bQ = base.F64_sub(ez, base.F64_sub(base.F64_sub(base.F64_mul(s, base.F64_add(bO, bP)), eA), s))
	if b6 < 0 {
		goto bc
	}
	bR = bQ
bd:
	bx = bR
	goto x
bc:
	bR = base.F64_neg(bQ)
	goto bd
J:
	if !(u(bo) < 2146435072) {
		f = base.F64_sub(r, r)
		goto c
	}
	dw = Fn11984(m, r, as)
	a = m.M
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 8)))
	a2 = *D(p.Add(a, u(as)))
	switch dw & 3 {
	default:
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	}
	eC = Fn11985(m, a2, a1, 1)
	a = m.M
	f = eC
	goto c
bg:
	eF = Fn11982(m, a2, a1)
	a = m.M
	f = base.F64_neg(eF)
	goto c
bf:
	eE = Fn11985(m, a2, a1, 1)
	a = m.M
	f = base.F64_neg(eE)
	goto c
be:
	eD = Fn11982(m, a2, a1)
	a = m.M
	f = eD
	goto c
K:
	if 1071644671 < u(at) {
		goto bh
	}
	if u(at+-1048576) < 1044381696 {
		bY = f
		goto C
	}
	w = base.F64_mul(f, f)
	aE = base.F64_add(base.F64_mul(f, base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), f)
	goto u
L:
	aE = base.F64_div(d(0), base.F64_sub(f, f))
	goto u
C:
	aE = bY
	goto u
bh:
	bS = d(1)
	l = base.F64_mul(base.F64_sub(bS, base.F64_abs(f)), d(0.5))
	bT = base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bS))
	af = base.F64_sqrt(l)
	if u(at) < 1072640819 {
		goto bi
	}
	bU = base.F64_add(base.F64_mul(af, bT), af)
	by = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bU, bU), d(-6.123233995736766e-17)))
bj:
	if bD < 0 {
		goto bk
	}
	bX = by
bl:
	bY = bX
	goto C
bi:
	bV = d(0.7853981633974483)
	aD = base.F64_reinterpret_i64(base.I64_reinterpret_f64(af) & -4294967296)
	bW = base.F64_div(base.F64_sub(l, base.F64_mul(aD, aD)), base.F64_add(af, aD))
	by = base.F64_add(base.F64_sub(base.F64_sub(bV, base.F64_add(aD, aD)), base.F64_sub(base.F64_mul(base.F64_add(af, af), bT), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bW, bW)))), bV)
	goto bj
bk:
	bX = base.F64_neg(by)
	goto bl
M:
	if !(u(bp) < 2146435072) {
		aa = base.F64_sub(r, r)
		goto d
	}
	dy = Fn11984(m, r, au)
	a = m.M
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	a4 = *D(p.Add(a, u(au)))
	switch dy & 3 {
	default:
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	}
	eH = Fn11982(m, a4, a3)
	a = m.M
	aa = eH
	goto d
bo:
	eK = Fn11985(m, a4, a3, 1)
	a = m.M
	aa = eK
	goto d
bn:
	eJ = Fn11982(m, a4, a3)
	a = m.M
	aa = base.F64_neg(eJ)
	goto d
bm:
	eI = Fn11985(m, a4, a3, 1)
	a = m.M
	aa = base.F64_neg(eI)
	goto d
v:
	bB = bA
	goto z
N:
	if 1071382527 < u(P) {
		goto bp
	}
	if 1044381696 <= u(P) {
		x = C
		av = -1
		goto s
	}
	bA = C
	goto v
s:
	bz = base.F64_mul(x, x)
	y = base.F64_mul(bz, bz)
	bZ = base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	b0 = base.F64_mul(bz, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(P) {
		goto bq
	}
	bB = base.F64_sub(x, base.F64_mul(x, base.F64_add(bZ, b0)))
	goto z
bp:
	E = base.F64_abs(C)
	if 1072889855 < u(P) {
		goto br
	}
	if 1072037887 < u(P) {
		goto bs
	}
	x = base.F64_div(base.F64_add(base.F64_add(E, E), d(-1)), base.F64_add(E, d(2)))
	av = 0
	goto s
br:
	if 1073971199 < u(P) {
		goto bt
	}
	x = base.F64_div(base.F64_add(E, d(-1.5)), base.F64_add(base.F64_mul(E, d(1.5)), d(1)))
	av = 2
	goto s
bs:
	x = base.F64_div(base.F64_add(E, d(-1)), base.F64_add(E, d(1)))
	av = 1
	goto s
bt:
	x = base.F64_div(d(-1), E)
	av = 3
	goto s
bq:
	bI = av << 3
	eL = *D(p.Add(a, base.MemoryEA(m, v(u(bI)), 9826080, 8)))
	eM = *D(p.Add(a, base.MemoryEA(m, v(u(bI)), 9826112, 8)))
	b1 = base.F64_sub(eL, base.F64_sub(base.F64_sub(base.F64_mul(x, base.F64_add(bZ, b0)), eM), x))
	if b7 < 0 {
		goto bu
	}
	b2 = b1
bv:
	bA = b2
	goto v
bu:
	b2 = base.F64_neg(b1)
	goto bv
P:
	if !(u(bq) < 2146435072) {
		ab = base.F64_sub(n, n)
		goto e
	}
	dA = Fn11984(m, n, aw)
	a = m.M
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	a6 = *D(p.Add(a, u(aw)))
	switch dA & 3 {
	default:
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	}
	eP = Fn11982(m, a6, a5)
	a = m.M
	ab = eP
	goto e
by:
	eS = Fn11985(m, a6, a5, 1)
	a = m.M
	ab = eS
	goto e
bx:
	eR = Fn11982(m, a6, a5)
	a = m.M
	ab = base.F64_neg(eR)
	goto e
bw:
	eQ = Fn11985(m, a6, a5, 1)
	a = m.M
	ab = base.F64_neg(eQ)
	goto e
Q:
	if !(u(br) < 2146435072) {
		ac = base.F64_sub(k, k)
		goto f
	}
	dC = Fn11984(m, k, ax)
	a = m.M
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	a8 = *D(p.Add(a, u(ax)))
	switch dC & 3 {
	default:
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	}
	eU = Fn11982(m, a8, a7)
	a = m.M
	ac = eU
	goto f
bB:
	eX = Fn11985(m, a8, a7, 1)
	a = m.M
	ac = eX
	goto f
bA:
	eW = Fn11982(m, a8, a7)
	a = m.M
	ac = base.F64_neg(eW)
	goto f
bz:
	eV = Fn11985(m, a8, a7, 1)
	a = m.M
	ac = base.F64_neg(eV)
	goto f
R:
	if !(u(bs) < 2146435072) {
		ad = base.F64_sub(n, n)
		goto g
	}
	dE = Fn11984(m, n, ay)
	a = m.M
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	ba = *D(p.Add(a, u(ay)))
	switch dE & 3 {
	default:
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		goto bE
	}
	eZ = Fn11985(m, ba, a9, 1)
	a = m.M
	ad = eZ
	goto g
bE:
	e2 = Fn11982(m, ba, a9)
	a = m.M
	ad = base.F64_neg(e2)
	goto g
bD:
	e1 = Fn11985(m, ba, a9, 1)
	a = m.M
	ad = base.F64_neg(e1)
	goto g
bC:
	e0 = Fn11982(m, ba, a9)
	a = m.M
	ad = e0
	goto g
S:
	if !(u(bt) < 2146435072) {
		ae = base.F64_sub(k, k)
		goto h
	}
	dG = Fn11984(m, k, az)
	a = m.M
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8)))
	bc = *D(p.Add(a, u(az)))
	switch dG & 3 {
	default:
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	}
	e4 = Fn11985(m, bc, bb, 1)
	a = m.M
	ae = e4
	goto h
bH:
	e7 = Fn11982(m, bc, bb)
	a = m.M
	ae = base.F64_neg(e7)
	goto h
bG:
	e6 = Fn11985(m, bc, bb, 1)
	a = m.M
	ae = base.F64_neg(e6)
	goto h
bF:
	e5 = Fn11982(m, bc, bb)
	a = m.M
	ae = e5
	goto h
}
func Fn45328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Q, R, b, T, d, U, r, V, W, s, X, Y, t, Z, aa, w i
	var ab, ac, x, ad, ae, e, af, f, ag, ah, ai, aj, ak, l, n, y i
	var al, am, an, z, o, q, A, ao, ap, aq, B, c, ar, C, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, D i
	var E, F, G, H, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, K, L, N, O, P, aY, h, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7 j
	_, _, _, _, _ = V, X, Z, ab, ad
	Q = 0
	R = m.G0
	b = R - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = l6
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l4
	*I(p.Add(a, v(u(b))+116)) = Q
	a0 = *J(p.Add(a, base.MemoryEA(m, 0, 11015824, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a0
	a1 = *J(p.Add(a, k[71]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = a1
	*J(p.Add(a, v(u(b))+108)) = 0
	a2 = *J(p.Add(a, k[72]))
	*J(p.Add(a, v(u(b))+24)) = a2
	Fn45329(m, b+108, b+24, b+48, 6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	d = Fn9646(m, b+24, 311452)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		e = b + 24
		goto a
	}
	r = d + 12
	V = Fn9646(m, r, 61394)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		e = r
		goto a
	}
	s = d + 24
	X = Fn9646(m, s, 67710)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		e = s
		goto a
	}
	t = d + 36
	Z = Fn9646(m, t, 438402)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		e = t
		goto a
	}
	w = d + 48
	ab = Fn9646(m, w, 89730)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		e = w
		goto a
	}
	x = d + 60
	ad = Fn9646(m, x, 404775)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		e = x
		goto a
	}
	*I(p.Add(a, v(u(b))+104)) = 0
	*J(p.Add(a, v(u(b))+96)) = 0
	Fn16335(m, b+96, d, d+72, 6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	o = 72
f:
	q = b + 24 + o
	A = -1
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+A)), 0, 1))))
	if A < ao {
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
g:
	B = o + -12
	if B != 0 {
		o = B
		goto f
	}
	c = Fn45330(m, b+24, l2, l3, b+124, l5, b+120, l7)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+20)) = 11015852
	*I(p.Add(a, v(u(b))+16)) = 18884
	*I(p.Add(a, v(u(b))+8)) = 18885
	C = 8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	at = *I(p.Add(a, v(u(l1))+4))
	Fn45332(m, l0, l1+C, l1+20, as, at, b+108, b+96, c, b+C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto h
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < aM {
		goto i
	}
	aN = *I(p.Add(a, v(u(c))+44))
	aO = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
i:
	aP = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < aP {
		goto j
	}
	aQ = *I(p.Add(a, v(u(c))+28))
	aR = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
j:
	aS = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aS {
		goto k
	}
	aT = *I(p.Add(a, v(u(c))+12))
	aU = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
k:
	aV = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aV {
		goto l
	}
	aW = *I(p.Add(a, u(c)))
	aX = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
l:
	*I(p.Add(a, v(u(b))+24)) = b + 96
	K = b + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		goto m
	}
	Fn14958(m, L, N)
	a = m.M
	O = *I(p.Add(a, u(K)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Fn9018(m, P, aY-P)
	a = m.M
m:
	h = *I(p.Add(a, v(u(b))+108))
	if h == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+112)) = h
	aZ = *I(p.Add(a, v(u(b))+116))
	Fn9018(m, h, aZ-h)
	a = m.M
n:
	m.G0 = b + 128
	return
c:
	return
b:
	aK = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if g == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = g
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	Fn9018(m, g, aL-g)
	a = m.M
o:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto c
a:
	af = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if b+24 == e {
		goto p
	}
	f = e + -12
q:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
	if -1 < ag {
		goto r
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
r:
	if f != b+24 {
		f = f + -12
		goto q
	}
p:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
e:
	ak = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = 72
s:
	n = b + 24 + l
	y = -1
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+y)), 0, 1))))
	if y < al {
		goto t
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	Fn9018(m, am, an&2147483647)
	a = m.M
t:
	z = l + -12
	if z != 0 {
		l = z
		goto s
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
d:
	aI = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b + 96
	D = b + 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		goto u
	}
	Fn14958(m, E, F)
	a = m.M
	G = *I(p.Add(a, u(D)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, H, aJ-H)
	a = m.M
u:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto b
h:
	av = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < aw {
		goto v
	}
	ax = *I(p.Add(a, v(u(c))+44))
	ay = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
v:
	az = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < az {
		goto w
	}
	aA = *I(p.Add(a, v(u(c))+28))
	aB = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
w:
	aC = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aC {
		goto x
	}
	aD = *I(p.Add(a, v(u(c))+12))
	aE = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
x:
	aF = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aF {
		goto y
	}
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto d
}
func Fn45465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, Y, c, K, Z, L, d, aa, ab, ac, h, ad, ae, af, ag, ah i
	var N, q, ai, aj, O, ak, e, al, am, r, P, an, s, Q, f, R i
	var t, ao, ap, aq, S, g, ar, w, x, as, at, y, T, l, U, z i
	var V, A, au, C, D, av, E, F, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, G, n, H, W, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT i
	var X, aU, aV, aW, aX, aY, aZ, a0, a1 j
	_, _, _ = ay, aB, aD
	o = 0
	X = 0
	Y = m.G0
	c = Y - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 124, 128))) = o
	*J(p.Add(a, base.MemoryEA32(m, u(c+72), 0, 8))) = X
	*I(p.Add(a, base.MemoryEA32(m, u(c+80), 0, 4))) = o
	*J(p.Add(a, v(u(c))+64)) = X
	*I(p.Add(a, v(u(c))+108)) = o
	K = Fn9012(m, 84)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	L = 0
	d = Fn45451(m, K, l1, l2, l3, L, L, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA32(m, u(d), 76, 80)))
	h = Fn45500(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aV = *J(p.Add(a, v(u(d))+48))
	*J(p.Add(a, v(u(c))+56)) = aV
	aW = *J(p.Add(a, v(u(d))+56))
	*J(p.Add(a, v(u(c))+48)) = aW
	aX = *J(p.Add(a, base.MemoryEA32(m, u(h), 1432, 1440)))
	ae = *I(p.Add(a, v(u(d))+76))
	af = *I(p.Add(a, v(u(d))+8))
	aY = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = aY
	aZ = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = aZ
	ag = Fn45044(m, ae, h, c+24, c+16, af, 2, c+124, c+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	N = 0
	q = *I(p.Add(a, v(u(c))+124))
	if ag == N {
		goto g
	}
	G = q
	n = N
	H = 0
c:
	W = *I(p.Add(a, v(u(d))+76))
	aG = i(*B(p.Add(a, base.MemoryEA32(m, u(W), 8, 9))))
	aH = Fn45046(m, W, h, G, c+64, n, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*J(p.Add(a, v(u(h))+1432)) = aX
	aJ = *I(p.Add(a, v(u(d))+76))
	Fn45501(m, aJ, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA32(m, u(aO), 4, 8)))
	m.T0[aP].(func(*base.Module, i))(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 1, 2))) = b(H)
	aR = n | aH
	*B(p.Add(a, u(l0))) = b(aR)
	aS = *I(p.Add(a, v(u(c))+68))
	if -1 < aS {
		goto i
	}
	aT = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, aT)
	a = m.M
i:
	m.G0 = c + 128
	return
a:
	aL = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = *I(p.Add(a, base.MemoryEA32(m, u(c), 68, 72)))
	if -1 < aM {
		goto j
	}
	aN = *I(p.Add(a, base.MemoryEA32(m, u(c), 72, 76)))
	Fn9058(m, aN)
	a = m.M
j:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
h:
	return
f:
	ab = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, K, 84)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
g:
	ai = *I(p.Add(a, v(u(d))+76))
	Fn45497(m, c+32, ai, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(c))+33)))
	ak = i(*B(p.Add(a, v(u(c))+32)))
	if ak != 1 {
		G = q
		n = 0
		H = O
		goto c
	}
	e = Fn9626(m, c+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	r = 0
	P = Fn64572(m, am, 65536, r, r)
	a = m.M
	if P == r {
		goto k
	}
	*J(p.Add(a, base.MemoryEA32(m, u(P), 0, 8))) = 2
k:
	an = *I(p.Add(a, u(e)))
	s = 0
	Q = Fn64572(m, an, 2, s, s)
	a = m.M
	if Q == s {
		goto l
	}
	*J(p.Add(a, base.MemoryEA32(m, u(Q), 0, 8))) = 10406
l:
	f = 0
m:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[73]))), 0, 1))))
	if R == 47 {
		goto n
	}
	if R != 92 {
		f = f + -1
		goto m
	}
n:
	t = 0
	if f != -18 {
		g = t
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[74]))), 0, 1))))
	if ao != 112 {
		g = t
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[75]))), 0, 1))))
	if ap != 108 {
		g = t
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[76]))), 0, 1))))
	if aq == 95 {
		goto o
	}
	S = 0
p:
	g = S
b:
	if g == 0 {
		goto d
	}
	ar = *I(p.Add(a, u(e)))
	w = 0
	x = Fn64572(m, ar, 512, w, w)
	a = m.M
	if x == w {
		goto d
	}
	*I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4))) = g
	as = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(x), 4, 8))) = as
d:
	at = *I(p.Add(a, u(e)))
	y = 0
	T = Fn64572(m, at, 128, y, y)
	a = m.M
	if T == y {
		goto q
	}
	*J(p.Add(a, base.MemoryEA32(m, u(T), 0, 8))) = 620
q:
	l = 34
r:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[77]))), 0, 1))))
	if U == 47 {
		goto e
	}
	if U == 92 {
		goto e
	}
	z = -1
	V = l + z
	if V != z {
		l = V
		goto r
	}
	A = z
s:
	au = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, au, 64, C, C)
	a = m.M
	if D == C {
		goto t
	}
	*I(p.Add(a, base.MemoryEA32(m, u(D), 4, 8))) = 33 - A
	*I(p.Add(a, u(D))) = A + 515140
t:
	av = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, av, 256, E, E)
	a = m.M
	if F == E {
		goto u
	}
	*I(p.Add(a, base.MemoryEA32(m, u(F), 4, 8))) = 12
	*I(p.Add(a, u(F))) = 381838
u:
	aw = *I(p.Add(a, v(u(d))+48))
	ax = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, v(u(c))+4)) = ax
	*I(p.Add(a, u(c))) = aw
	ay = Fn9627(m, e, 10406, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto v
	}
	aD = Fn9629(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+124))
	G = aF
	n = 1
	H = O
	goto c
o:
	S = 305676
	goto p
v:
	aA = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
e:
	A = l
	goto s
}
func Fn45868(m *base.Module, l0 int32) int32 {
	var ad u
	a := m.M
	var ae, af, b, ag, ah, ai, l, aj, ak, c, al, am, n, G, an, o i
	var H, d, K, q, ao, ap, aq, L, e, ar, r, s, as, at, t, N i
	var f, O, w, P, x, au, y, z, av, A, C, Q, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, D, aF, R, aG, aH, S, T, aI, W, aJ, aK i
	var aL, X, E, aM, aN, aO, Y, aP, aQ, g, aR, aS, aT, Z, F, aU i
	var aV, aW, aX, aY, aa, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, h i
	var a9, ba, ab, ac i
	var bb, bc, bd, be j
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, az, aH, aK, aP, aS, aV, aX, a2, a4, a7, a9
	ae = 0
	af = m.G0
	b = af - 32
	m.G0 = b
	ag = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708080, 1))))
	if ag != 1 {
		ab = ae
		goto h
	}
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	l = Fn23880(m, b+24, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	switch ak {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	aC = Fn45643(m, aB, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = 140001
	h = 1
c:
	a9 = Fn23882(m, l)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	ab = h
h:
	m.G0 = b + 32
	return ab
l:
	a7 = Fn9629(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	h = Q
	goto c
m:
	a6 = *I(p.Add(a, v(u(l0))+292))
	h = base.B2i32(a6 != 0)
	goto c
a:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn23882(m, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
b:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = 440022
	h = 1
	goto c
i:
	c = Fn9626(m, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	G = Fn64572(m, am, 65536, n, n)
	a = m.M
	if G == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 2
n:
	an = *I(p.Add(a, u(c)))
	o = 0
	H = Fn64572(m, an, 2, o, o)
	a = m.M
	if H == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 14054
o:
	d = 42
p:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[78]))), 0, 1))))
	if K == 47 {
		goto q
	}
	if K != 92 {
		d = d + -1
		goto p
	}
q:
	q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&17851088896 == 0 {
		e = q
		goto d
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[79]))), 0, 1))))
	if ao != 112 {
		e = q
		goto d
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[80]))), 0, 1))))
	if ap != 108 {
		e = q
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[81]))), 0, 1))))
	if aq == 95 {
		goto r
	}
	L = 0
s:
	e = L
d:
	if e == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ar, 512, r, r)
	a = m.M
	if s == r {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	as = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = as
e:
	at = *I(p.Add(a, u(c)))
	t = 0
	N = Fn64572(m, at, 128, t, t)
	a = m.M
	if N == t {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 474
t:
	f = 38
u:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[81]))), 0, 1))))
	if O == 47 {
		goto f
	}
	if O == 92 {
		goto f
	}
	w = -1
	P = f + w
	if P != w {
		f = P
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
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 37 - x
	*I(p.Add(a, u(z))) = x + 509492
w:
	av = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, av, 256, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 18
	*I(p.Add(a, u(C))) = 139695
x:
	Q = 0
	aw = Fn9627(m, c, 14054, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto y
	}
	goto l
r:
	L = 305676
	goto s
y:
	ay = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn9629(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
f:
	x = f
	goto v
k:
	aE = *I(p.Add(a, v(u(l0))+288))
	D = aE + 2700
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aF&15 != 0 {
		goto z
	}
	R = 0
	aG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(R), base.Ui32(i(10))))
	if aG == R {
		goto A
	}
z:
	aH = Fn9547(m, D, 0)
	a = m.M
A:
	S = *I(p.Add(a, v(u(l0))+288))
	T = S + 6992
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+i(k[82]))), 0, 1))))
	if aI&15 != 0 {
		goto B
	}
	W = 0
	aJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aJ == W {
		goto C
	}
B:
	aK = Fn9547(m, T, 0)
	a = m.M
C:
	aL = *I(p.Add(a, v(u(l0))+288))
	bc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aL, i(6952), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bc
	X = *I(p.Add(a, v(u(l0))+288))
	E = 0
	aM = Fn43673(m, X+1856, X+5284, E, E, E, b+8, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = 140001
D:
	aO = *I(p.Add(a, v(u(l0))+288))
	bd = *J(p.Add(a, v(u(b))+8))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aO, i(6952), 8))), v(bd))
	Y = *I(p.Add(a, v(u(l0))+288))
	aP = Fn7951(m, Y+6964, Y+5284)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+288))
	ac = g + i(k[83])
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aR != 0 {
		goto E
	}
	aS = Fn9521(m, g+7020, -1)
	a = m.M
F:
	aW = *I(p.Add(a, v(u(l0))+288))
	aX = Fn9550(m, aW+6992)
	a = m.M
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if aY != 0 {
		goto g
	}
	aa = *I(p.Add(a, v(u(l0))+288))
	aZ = Fn43631(m, aa+1856, l0+312, aa+5808, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+292)) = 343436
g:
	a1 = *I(p.Add(a, v(u(l0))+288))
	a2 = Fn9550(m, a1+2700)
	a = m.M
	goto m
E:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	if aT == 0 {
		goto G
	}
	Z = g + 7028
H:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[84]))), 0, 4)))
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4))), base.Ui32(F), base.Ui32(F+1)))
	if F != aU {
		goto H
	}
	aV = Fn9368(m, Z, 2147483647)
	a = m.M
G:
	goto F
}
func Fn51288(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, f, g, as, at, au, av, aw, L, d, c, N, O, P, ax, q i
	var r, ay, Q, R, S, T, U, az, s, V, W, X, Y, b, aA, k i
	var aB, h, l, t, Z, aC, aa, ab, aD, ac, ad, w, aE, e, aF, aG i
	var ae, x, y, aH, aI, z, A, n, af, B, C, ag, aJ, ah, ai, aj i
	var aK, aL, aM, ak, D, E, aN, aO, o, al, aP, am, aQ, aR, aS, an i
	var F, ao, G, aT, ap, H, K, aU, aV, aq i
	var aW, aX, aY, aZ j
	_ = au
	ar = m.G0
	f = ar - 48
	m.G0 = f
	g = Fn52206(m, 208, 16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if g == 0 {
		goto e
	}
	au = Fn49835(m, g, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = g
	L = l0 + 292
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if u(N) <= u(c) {
		goto g
	}
	if d != c {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+296)) = c + 4
b:
	Fn46181(m, L)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = f + 48
	if g != 0 {
		goto i
	}
	aq = 0
j:
	return aq
d:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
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
f:
	aw = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
g:
	s = (c-d)>>2 + 1
	if 1073741824 <= u(s) {
		goto k
	}
	V = N - d
	W = V >> 1
	if u(s) < u(W) {
		goto l
	}
	X = s
m:
	if u(V) < 2147483644 {
		goto n
	}
	Y = 1073741823
o:
	b = Fn46178(m, f+8, Y, 0, L)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if k != aB {
		o = k
		goto c
	}
	h = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, u(b)))
	if u(h) <= u(l) {
		goto p
	}
	t = k - h
	Z = 2
	aC = base.I32_div_s((h-l)>>(uint(Z)%32)+1, i(-2))
	aa = aC << (uint(Z) % 32)
	ab = h + aa
	if k == h {
		ac = h
		goto q
	}
	if t == 0 {
		goto r
	}
	base.MemoryCopy(m, ab, h, t)
r:
	aD = *I(p.Add(a, v(u(b))+4))
	ac = aD
q:
	*I(p.Add(a, v(u(b))+4)) = ac + aa
	o = ab + t
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = g
	al = o + 4
	*I(p.Add(a, v(u(b))+8)) = al
	aP = *I(p.Add(a, v(u(l0))+296))
	am = aP - d
	if am == 0 {
		goto s
	}
	base.MemoryCopy(m, al, d, am)
s:
	aQ = *I(p.Add(a, v(u(l0))+296))
	*I(p.Add(a, v(u(l0))+296)) = d
	aR = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = aR + (aQ - d)
	aS = *I(p.Add(a, v(u(b))+4))
	an = *I(p.Add(a, v(u(l0))+292))
	F = d - an
	ao = aS - F
	if F == 0 {
		goto t
	}
	base.MemoryCopy(m, ao, an, F)
t:
	G = *I(p.Add(a, v(u(l0))+292))
	*I(p.Add(a, v(u(b))+4)) = G
	*I(p.Add(a, v(u(l0))+292)) = ao
	aZ = *J(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = G
	aT = *I(p.Add(a, v(u(l0))+300))
	*J(p.Add(a, v(u(l0))+296)) = aZ
	*I(p.Add(a, v(u(b))+12)) = aT
	*I(p.Add(a, u(b))) = G
	ap = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, v(u(b))+8))
	if ap == H {
		goto u
	}
	*I(p.Add(a, v(u(b))+8)) = H + (ap-H+3)&-4
u:
	K = *I(p.Add(a, u(b)))
	if K == 0 {
		goto v
	}
	aU = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, K, aU-K)
	a = m.M
v:
	goto b
h:
	O = d + 4
	P = c + -4
	if u(c) <= u(P) {
		q = c
		goto w
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ax
	q = c + 4
w:
	*I(p.Add(a, v(u(l0))+296)) = q
	if c == O {
		Q = q
		goto x
	}
	r = c - O
	if r == 0 {
		goto y
	}
	base.MemoryCopy(m, c-r, d, r)
y:
	ay = *I(p.Add(a, v(u(l0))+296))
	Q = ay
x:
	R = 4
	S = f + R
	if u(S) < u(Q) {
		goto z
	}
	T = 0
A:
	if u(d) <= u(f+4) {
		goto B
	}
	U = 0
C:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(S+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = az
	goto b
z:
	T = R
	goto A
B:
	U = T
	goto C
D:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	A = *I(p.Add(a, v(u(b))+8))
	n = *I(p.Add(a, v(u(b))+4))
	if A == n {
		aj = z
		goto E
	}
	af = A - n
	B = z
	C = n
	ag = af
F:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = aJ
	ah = 4
	ai = ag + -4
	if ai != 0 {
		B = B + ah
		C = C + ah
		ag = ai
		goto F
	}
	aj = z + af
E:
	*I(p.Add(a, v(u(b))+8)) = aj
	*I(p.Add(a, v(u(e))+8)) = A
	aY = *J(p.Add(a, u(e)))
	aK = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = aK
	*I(p.Add(a, v(u(e))+4)) = n
	*J(p.Add(a, u(b))) = aY
	aL = *I(p.Add(a, v(u(b))+12))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = aM
	*I(p.Add(a, v(u(e))+12)) = aL
	ak = *I(p.Add(a, v(u(e))+4))
	D = *I(p.Add(a, v(u(e))+8))
	if ak == D {
		goto G
	}
	*I(p.Add(a, v(u(e))+8)) = D + (ak-D+3)&-4
G:
	E = *I(p.Add(a, u(e)))
	if E == 0 {
		goto H
	}
	aN = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, E, aN-E)
	a = m.M
H:
	aO = *I(p.Add(a, v(u(b))+8))
	o = aO
	goto c
k:
	Fn46180(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = W
	goto m
n:
	Y = X
	goto o
p:
	ad = 1
	if k == l {
		goto I
	}
	w = (k - l) >> (uint(ad) % 32)
J:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = Fn46178(m, f+28, w, i(u(w)>>2), aE)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto D
	}
	aG = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if ae == x {
		goto K
	}
	*I(p.Add(a, v(u(b))+8)) = x + (ae-x+3)&-4
K:
	y = *I(p.Add(a, u(b)))
	if y == 0 {
		goto L
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, y, aH-y)
	a = m.M
L:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
I:
	w = ad
	goto J
i:
	aq = g + 32
	goto j
}
func Fn51695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, d, H, K, n, L, z, N, A, O, P, Q, R, T, U i
	var o, V, C, W, D, X, Y, Z, aa, f, ab, ac, g, t, ad, ae i
	var af, ag, ah, ai, aj, ak, q, al, am, an, ao, ap, aq, ar, as, at i
	var au, h, w, av, aw, ax, ay, az, aA, aB, aC, r, aD, aE, aF, aG i
	var aH, aI, aJ, k, x, aK, aL, aM, aN, aO, aP, aQ, aR, s, aS, aT i
	var aU, aV, aW, aX, aY, aZ, E, a0, a1, a2, y, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, l, bf, bg, e, bh, bi, bj, bk, bl i
	var bm i
	var bn, bo, F, bp, bq, br, bs, bt, bu j
	_, _, _, _, _, _ = L, V, X, bd, bj, bl
	G = m.G0
	c = G - 176
	m.G0 = c
	d = Fn23158(m, c+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 187, 1))))
	L = base.B2i32(n < 0)
	if n < 0 {
		goto i
	}
	z = l0 + 176
j:
	N = *I(p.Add(a, v(u(l0))+180))
	if n < 0 {
		goto k
	}
	A = n
l:
	O = Fn9639(m, d+8, z, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(Q)
	R = Fn9639(m, O, c+12, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 199, 1))))
	V = base.B2i32(o < 0)
	if o < 0 {
		goto m
	}
	C = l0 + 188
n:
	W = *I(p.Add(a, v(u(l0))+192))
	if o < 0 {
		goto o
	}
	D = o
p:
	X = Fn9639(m, R, C, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn48762(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 1
	if Z != 0 {
		e = f
		goto b
	}
	bn = j(*I(p.Add(a, v(u(l0))+132)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if t == 0 {
		goto q
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	af = ad & (ae ^ -1)
	*B(p.Add(a, u(t))) = b(af)
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	q = ai
f:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, j, i) i)(m, q, bn, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		e = f
		goto b
	}
	ap = Fn47988(m, l1, 24, l0+152, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		e = f
		goto b
	}
	ar = Fn47988(m, l1, 25, l0+164, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		e = f
		goto b
	}
	bo = j(*I(p.Add(a, v(u(l0))+140)))
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if w == 0 {
		goto r
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	ax = av & (aw ^ -1)
	*B(p.Add(a, u(w))) = b(ax)
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 104, 4)))
	r = aA
g:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = m.T0[aE].(func(*base.Module, i, j, i) i)(m, r, bo, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		e = f
		goto b
	}
	aH = i(*B(p.Add(a, v(u(l0))+136)))
	if aH != 0 {
		goto s
	}
	F = 1
t:
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if x == 0 {
		goto u
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	aM = aK & (aL ^ -1)
	*B(p.Add(a, u(x))) = b(aM)
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 108, 4)))
	s = aP
h:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	aU = m.T0[aT].(func(*base.Module, i, j, i) i)(m, s, F, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		e = f
		goto b
	}
	bp = j(*I(p.Add(a, v(u(l0))+144)))
	aW = Fn47989(m, l1, 28, bp, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		e = f
		goto b
	}
	bq = j(*I(p.Add(a, v(u(l0))+148)))
	aY = Fn47989(m, l1, 29, bq, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		e = f
		goto b
	}
	E = 12
	Fn23159(m, c+E, d+E, c+175)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn47988(m, l1, 30, c+12, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	y = 1
	if a1 != 0 {
		l = y
		goto e
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8)))
	a3 = Fn47987(m, l1, 31, br)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	if a3 != 0 {
		l = y
		goto e
	}
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8)))
	a5 = Fn47987(m, l1, 32, bs)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if a5 != 0 {
		l = y
		goto e
	}
	a7 = Fn47990(m, l1, 33, l0+200)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	l = a7
e:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bf {
		e = l
		goto b
	}
	bg = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bg)
	a = m.M
	e = l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = 10274716
	*I(p.Add(a, u(d))) = 10274676
	*I(p.Add(a, v(u(d))+12)) = 10275044
	*I(p.Add(a, v(u(d))+8)) = 10274696
	bh = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < bh {
		goto v
	}
	bi = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, bi)
	a = m.M
v:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	bj = Fn8423(m, d+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	bl = Fn8075(m, d+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	m.G0 = c + 176
	return e
a:
	bc = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = Fn23160(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
c:
	return 0
i:
	z = K
	goto j
k:
	A = N
	goto l
m:
	C = U
	goto n
o:
	D = W
	goto p
q:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aj != 1 {
		q = g
		goto f
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(ak)
	q = g
	goto f
r:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aB != 1 {
		r = h
		goto g
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(aC)
	r = h
	goto g
s:
	F = 2
	goto t
u:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if aQ != 1 {
		s = k
		goto h
	}
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(aR)
	s = k
	goto h
d:
	a9 = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < ba {
		goto w
	}
	bb = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bb)
	a = m.M
w:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
}
func Fn52799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var x, d, y, z, e, A, C, f, D, E, g, h, F, G, H, j i
	var J, K, L, N, k, l, n, o, q, r, O, s, P, t, Q, R i
	var S, w, T, a i
	x = m.G0
	d = x - 48
	m.G0 = d
	switch l0 + -10 {
	case 0:
		a = 0
		goto a
	case 1, 6, 8, 11, 14, 15, 16, 17, 18, 19, 20, 22, 39, 40, 50, 55, 57, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 95, 96, 97, 103, 104:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 7, 98:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 12:
		goto k
	case 13:
		goto l
	case 21:
		goto m
	case 23:
		goto n
	case 24:
		goto o
	case 25:
		goto p
	case 26:
		goto q
	case 27, 30:
		goto r
	case 28, 42, 43, 102:
		goto s
	case 29:
		goto t
	case 31:
		goto u
	case 32:
		goto v
	case 33, 34:
		goto w
	case 35:
		goto x
	case 36:
		goto y
	case 37:
		goto z
	case 38, 92, 93, 94:
		goto A
	case 41:
		goto B
	case 44:
		goto C
	case 45:
		goto D
	case 46:
		goto E
	case 47:
		goto F
	case 48:
		goto G
	case 49:
		goto H
	case 51, 105:
		goto I
	case 52:
		goto J
	case 53:
		goto K
	case 54:
		goto L
	case 56:
		goto M
	case 58:
		goto N
	case 99:
		goto O
	case 100:
		goto P
	case 101:
		goto Q
	default:
	}
	if l0 == 1500 {
		goto R
	}
	if l0 == 2001 {
		goto S
	}
c:
	a = 168
a:
	m.G0 = d + 48
	return a
A:
	a = 138
	goto a
S:
	a = 209
	goto a
l:
	a = 205
	goto a
k:
	w = 0
	Fn52178(m, 3572, w, w)
	c = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	a = 203
	goto a
Q:
	a = 201
	goto a
P:
	a = 199
	goto a
M:
	a = 191
	goto a
O:
	a = 195
	goto a
N:
	a = 207
	goto a
I:
	a = 122
	goto a
v:
	a = 184
	goto a
e:
	a = 128
	goto a
E:
	a = 181
	goto a
D:
	a = 180
	goto a
z:
	a = 177
	goto a
J:
	a = 188
	goto a
G:
	a = 182
	goto a
x:
	t = 147
	if l2 == 0 {
		a = t
		goto a
	}
	Q = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4584, 4)))
	if Q == 0 {
		goto T
	}
	R = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 6325, 1))) = b(R)
T:
	S = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 6324, 1))) = b(S)
	a = t
	goto a
u:
	a = 153
	goto a
C:
	if l1&32 != 0 {
		goto U
	}
	s = 767
V:
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 32, 4))) = s
	Fn52178(m, 1709, 0, d+32)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	a = 179
	goto a
o:
	k = l1 & 32
	l = *I(p.Add(c, base.MemoryEA(m, 0, 14870640, 4)))
	if l == 65536 {
		o = 16383
		goto W
	}
	if l1&1 != 0 {
		goto X
	}
	n = -137
Y:
	o = i(u(l+n) >> 1)
W:
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 16, 4))) = o
	if k != 0 {
		goto Z
	}
	q = 768
aa:
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 24, 4))) = q
	if k != 0 {
		goto ab
	}
	r = 1535504
ac:
	*I(p.Add(c, v(u(d))+20)) = r
	Fn52179(m, 1118, 1275308, 0, d+16)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	a = 139
	goto a
w:
	a = 197
	goto a
m:
	a = 155
	goto a
n:
	a = 131
	goto a
H:
	a = 183
	goto a
K:
	a = 189
	goto a
g:
	a = 204
	goto a
f:
	a = 135
	goto a
t:
	a = 126
	goto a
s:
	a = 150
	goto a
r:
	a = 152
	goto a
q:
	a = 151
	goto a
p:
	j = 146
	if l2 == 0 {
		a = j
		goto a
	}
	J = 0
	K = i(*B(p.Add(c, base.MemoryEA(m, 0, 18426080, 1))))
	L = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4584, 4)))
	if L == J {
		goto ad
	}
	N = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 6325, 1))) = b(N)
ad:
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 6324, 1))) = b(K)
	a = j
	goto a
h:
	h = 149
	if l2 == 0 {
		a = h
		goto a
	}
	F = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4584, 4)))
	if F == 0 {
		goto ae
	}
	G = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 6325, 1))) = b(G)
ae:
	H = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 6324, 1))) = b(H)
	a = h
	goto a
R:
	a = 133
	goto a
j:
	a = 159
	goto a
y:
	a = 163
	goto a
F:
	E = *I(p.Add(c, base.MemoryEA(m, 0, 18514680, 4)))
	if E != 0 {
		goto af
	}
	g = 165
ag:
	a = g
	goto a
i:
	a = 121
	goto a
L:
	f = 0
	Fn52178(m, 1416, f, f)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	a = 158
	goto a
B:
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = 15
	Fn52178(m, 3008, 0, d)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	a = 192
	goto a
d:
	if l2 != 0 {
		e = l2
		goto ah
	}
	y = m.G1
	z = *I(p.Add(c, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	e = z
ah:
	Fn24151(m, e)
	c = m.M
	A = m.ExcPending
	if A == 0 {
		goto c
	}
b:
	return 0
af:
	g = 190
	goto ag
X:
	n = -132
	goto Y
Z:
	q = 0
	goto aa
ab:
	r = 9359917
	goto ac
U:
	s = 3072
	goto V
}
func Fn53718(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var T, d, V, q, W, y, h, X, Y, z, Z, aa, A, ab, ac, ad i
	var ae, af, ag, e, C, ah, ai, aj, ak, r, al, l, n, am, D, E i
	var s, t, F, o, c, w, G, an, f, ao, ap, H, aq, ar, as, K i
	var x, at, au, av, aw, ax, L, ay, az, aA, aB, N, aC, aD, aE, aF i
	var aG, O, aH, P, Q i
	var R, S, g, aI j
	_, _, _ = ac, ae, au
	T = m.G0
	d = T - 176
	m.G0 = d
	V = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	R = base.I64_extend_i32_u(V - q)
	S = l2 & R
	W = base.I32_div_u_s(base.I32_wrap_i64(S), q)
	y = (base.I32_wrap_i64((base.I64_extend_i32_u(W)*264+base.I64_extend_i32_u(q+-1))&R+S) + 8191) & -4096
	h = Fn53790(m, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 16
	*I(p.Add(a, u(h))) = y
	z = h + 4096
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = z
	Z = 0
	aa = i(*B(p.Add(a, base.MemoryEA(m, 0, 18406528, 1))))
	if aa == Z {
		e = z
		goto g
	}
	A = Fn52838(m, d+24, 2, 13246)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150336
	ac = Fn59015(m, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, k[85]))
	*I(p.Add(a, k[85])) = af & -257
	ag = *I(p.Add(a, v(u(l1))+4))
	e = ag
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4092)), 0, 4)))
	if C == 16 {
		goto b
	}
	if C == 32 {
		goto b
	}
	Fn58989(m, 426580, 337720, 1418)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	m.G0 = d + 176
	return Q
f:
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = P
	Q = P
	goto c
b:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[86]))), 0, 4)))
	ak = 0
	r = *I(p.Add(a, k[87]))
	al = base.I32_div_u_s(aj+-4096, r)
	l = (e + r + -1) & (ak - r)
	n = al - base.B2i32(e != l)
	*I(p.Add(a, u(l1))) = n
	if u(e+n*264) <= u(l) {
		F = l
		o = n
		goto i
	}
	am = *I(p.Add(a, k[87]))
	D = l
	E = n
j:
	s = D + am
	t = E + -1
	if u(s) < u(e+t*264) {
		D = s
		E = t
		goto j
	}
	F = s
	o = t
i:
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto k
	}
	c = e
	w = F
	G = o
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = w
	an = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 1))) = b(an)
	f = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	ap = base.I32_div_s(l0-ao, i(9120))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 1))) = b(ap)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(f))
	base.AtomicStore32_8(m, c+20, f, f)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+216, i(0), 4))), u(f))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = f
	H = c + 240
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(f)
	Fn53502(m, H, 4, 513838, 847)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 864
	*I(p.Add(a, v(u(d))+24)) = 513838
	aI = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(d))+8)) = aI
	Fn58606(m, c+112, d+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 1))) = b(as)
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = K
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8948, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = x
	if x == K {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4))) = c
m:
	*I(p.Add(a, v(u(l0))+v(k[88]))) = c
	at = *I(p.Add(a, v(u(l0))+v(k[89])))
	if at != 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+v(k[89]))) = c
n:
	au = 8952
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8952), 4)))))
	aw = av + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8952), 4))), u(aw))
	ax = *I(p.Add(a, k[87]))
	L = G + -1
	if L != 0 {
		c = c + 264
		w = w + ax
		G = L
		goto l
	}
k:
	if l3 == 0 {
		goto o
	}
	Fn8039(m, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18406532, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = l1
	aA = *I(p.Add(a, v(u(l1))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 184, 4)))
	*I(p.Add(a, v(u(d))+16)) = aB
	N = d + 16
	Fn53728(m, d+24, az, N, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn8040(m, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	Q = l1
	goto c
h:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18406532, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = l1
	aF = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	*I(p.Add(a, v(u(d))+16)) = aG
	O = d + 16
	Fn53728(m, d+24, aE, O, O)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn54128(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, c, aD, n, aE, aF, aG, o, q, aH, r, L, f, g, N i
	var O, s, t, P, aI, Q, aJ, aK, R, h, aL, aM, S, w i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, x, V, aW, W, X, Y j
	var y, aX, Z, aa, ab, ac, z, aY, ad, ae, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, af, ag, A, a8, ah, ai, C, a9, D, ba, bb, E, bc j
	var aj, ak, al, F, bd, am, an, ao, ap, G, be, aq, ar, d, H, as j
	var e, at, au, l, av, aw, ax, ay, az, K, bf, aA, aB j
	_, _ = aD, aH
	aC = m.G0
	b = aC - 48
	m.G0 = b
	c = Fn9478(m, l0)
	a = m.M
	if u(c) < 15 {
		goto e
	}
	aD = 0
	aN = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aP = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aQ = *J(p.Add(a, k[90]))
	aR = *J(p.Add(a, k[91]))
	aS = *J(p.Add(a, k[92]))
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aU = *J(p.Add(a, k[93]))
	aV = *J(p.Add(a, k[94]))
	T = 0
	x = T
	n = 14870720
	V = T
f:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(aN^aO^aP^aQ^aR^aS^aT^aU^aV)>>(uint(x)%64)))&255<<6)), 0, 8)))
	W = aW ^ V
	X = x + 8
	if X != 64 {
		x = X
		n = n + 8
		V = W
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l0+8, c+-8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = 0
	y = 0
	o = 14870720
g:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(W)>>(uint(y)%64)))&255<<6)), 0, 8)))
	Z = aX ^ Y
	aa = y + 8
	if aa != 64 {
		Y = Z
		y = aa
		o = o + 8
		goto g
	}
	ab = 0
	ac = ab
	q = 14870720
	z = ab
h:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(Z^base.I64_extend_i32_u(aF))>>(uint(z)%64)))&255<<6)), 0, 8)))
	ad = aY ^ ac
	ae = z + 8
	if ae != 64 {
		ac = ad
		q = q + 8
		z = ae
		goto h
	}
	d = ad
b:
	P = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	Fn52871(m, b+24, Q+16, b+47)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	as = 0
	e = 32
	at = j(v(d) >> (uint(e) % 64))
	au = j(v(H) >> (uint(e) % 64))
	l = 4294967295
	av = d & l
	aw = H & l
	ax = av * aw
	ay = j(v(ax)>>(uint(e)%64)) + av*au
	az = ay&l + at*aw
	*J(p.Add(a, v(u(b))+8)) = as*H + as*d + at*au + j(v(ay)>>(uint(e)%64)) + j(v(az)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = az<<(uint(e)%64) | ax&l
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+24))
	bf = *J(p.Add(a, v(u(b))+8))
	aA = d - K*bf
	if v(aA) < v(K) {
		goto i
	}
	aB = K
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aK+base.I32_wrap_i64(aA-aB)<<2)), 0, 4)))
	if R == 0 {
		w = P
		goto c
	}
	h = R
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aM = Fn9471(m, aL, l0)
	a = m.M
	if aM != 0 {
		goto l
	}
	w = h
c:
	m.G0 = b + 48
	return w
e:
	if 8 <= u(c) {
		goto m
	}
	C = -6002749292947317447
	f = 0
n:
	if c&7 == 0 {
		d = C
		goto b
	}
	if c&4 != 0 {
		goto o
	}
	g = f
	D = 0
p:
	if c&2 == 0 {
		O = g
		E = D
		goto q
	}
	N = l0 + g
	ba = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bb = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = g + 2
	E = ba<<8 | bb<<16 | D
q:
	if c&1 == 0 {
		aj = E
		goto r
	}
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 1))))
	aj = E | bc
r:
	ak = 0
	al = ak
	s = 14870720
	F = ak
s:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(C)>>(uint(F)%64)))&255<<6)), 0, 8)))
	am = bd ^ al
	an = F + 8
	if an != 64 {
		al = am
		s = s + 8
		F = an
		goto s
	}
	ao = 0
	ap = ao
	t = 14870720
	G = ao
t:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(am^aj)>>(uint(G)%64)))&255<<6)), 0, 8)))
	aq = be ^ ap
	ar = G + 8
	if ar != 64 {
		ap = aq
		t = t + 8
		G = ar
		goto t
	}
	d = aq
	goto b
a:
	return 0
m:
	aH = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	a2 = *J(p.Add(a, k[90]))
	a3 = *J(p.Add(a, k[91]))
	a4 = *J(p.Add(a, k[92]))
	a5 = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	a6 = *J(p.Add(a, k[93]))
	a7 = *J(p.Add(a, k[94]))
	af = 0
	ag = af
	r = 14870720
	A = af
u:
	L = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(aZ^a0^a1^a2^a3^a4^a5^a6^a7)>>(uint(A)%64)))&255<<6)), 0, 8)))
	ah = a8 ^ ag
	ai = A + 8
	if ai != 64 {
		ag = ah
		r = r + L
		A = ai
		goto u
	}
	C = ah
	f = L
	goto n
o:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))))
	g = f | 4
	D = a9 << 24
	goto p
i:
	aB = 0
	goto j
d:
	w = P
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if S != 0 {
		h = S
		goto k
	}
	goto d
	goto d
}
func Fn54194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var az, aA, c, aB, o, q, aC, f, r, s, aD, aE, aF, S, t, w i
	var T, U, aG, aH, aI, x, y, g, V, z, aJ, W, aK, X, Y, aL i
	var aM, aN, aO, A, C, h, Z, D, aP, aa, aQ, ab, ac, aR, aS, aT i
	var e, aU, aV, aW, E, F, j, ad, G, aX, ae, aY, af, ag, aZ, a0 i
	var ah, ai, H, a1, a2, a3, J, K, l, aj, L, a4, ak, a5, al, am i
	var a6, an, ao, ap, a7, a8, aq, ar, a9, N, as, ba, d, at, bb, O i
	var bc, bd, be, bf, bg, P, Q, n, au, R, bh, av, bi, aw, ax, bj i
	var ay, bk, bl i
	_ = aE
	az = 0
	aA = m.G0
	c = aA - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = az
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	o = aB + -9
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 != -1 {
		f = l2
		goto o
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 328, 4)))
	f = aC
o:
	if u(o) < 5 {
		goto p
	}
	r = 5
q:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 344, 4)))
	if s == 0 {
		ah = q
		goto r
	}
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = s
	aE = Fn9423(m, c+96, 28, 50974, c+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if o == 0 {
		goto s
	}
	if u(aD) < 16385 {
		goto t
	}
	S = 322700
u:
	t = 0
	w = 1
v:
	if w == s {
		goto w
	}
	T = 1
	U = t + T
	if r != U {
		t = U
		w = w << (uint(T) % 32)
		goto v
	}
s:
	aG = 0
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 52, 4)))
	x = 1525
	y = aG
	g = -40
x:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[95]))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[96]))), 0, 4)))
	if x < z {
		goto g
	}
	if V+z <= x {
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	W = 2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+(x-z)<<(uint(W)%32)+y<<(uint(W)%32))), 0, 4)))
	Y = aK
y:
	*I(p.Add(a, v(u(c))+36)) = c + 96 | 15
	*I(p.Add(a, v(u(c))+32)) = 908418
	Fn25222(m, l0, 1, 1525, Y, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	a0 = *I(p.Add(a, u(l1)))
	ah = a0
r:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 324, 4)))
	switch ai + 1 {
	case 0:
		goto z
	case 1:
		goto h
	case 2:
		H = 971713
		goto e
	default:
		d = 3
	case 4:
		N = ai
		goto i
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	}
b:
	at = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 144, 4)))
	if bb == 0 {
		goto f
	}
	O = *I(p.Add(a, v(u(at))+140))
	if O == 0 {
		goto f
	}
	bc = Fn52807(m, O, c+96)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 48 {
		goto f
	}
	be = 0
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 52, 4)))
	P = 1525
	Q = be
	n = -40
D:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[95]))), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[96]))), 0, 4)))
	if P < R {
		goto j
	}
	if au+R <= P {
		goto j
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	av = 2
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh+(P-R)<<(uint(av)%32)+Q<<(uint(av)%32))), 0, 4)))
	ax = bi
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = O
	*I(p.Add(a, u(c))) = 854778
	Fn25222(m, l0, 1, 1525, ax, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ay)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(ay)
	switch d {
	case 0:
		goto F
	case 1:
		goto k
	default:
	}
G:
	m.G0 = c + 128
	return
p:
	r = o
	goto q
a:
	return
w:
	if l3 != 0 {
		goto H
	}
	aM = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 52, 4)))
	A = 1478
	C = aM
	h = -40
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[95]))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[96]))), 0, 4)))
	if A < D {
		goto l
	}
	if Z+D <= A {
		goto l
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aa = 2
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+(A-D)<<(uint(aa)%32)+C<<(uint(aa)%32))), 0, 4)))
	ac = aQ
J:
	*I(p.Add(a, v(u(c))+72)) = S
	*I(p.Add(a, v(u(c))+64)) = 11153792
	*I(p.Add(a, v(u(c))+68)) = c + 96
	Fn25222(m, l0, 1, 1478, ac, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
t:
	S = 905143
	goto u
K:
	Y = 433701
	goto y
g:
	X = g + 4
	if X != 0 {
		y = V + y
		g = X
		goto x
	}
	goto K
H:
	if f != 3 {
		goto d
	}
	aS = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 324, 4)))
	switch aT {
	case 0, 3:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 4:
		goto O
	case 5:
		e = 788339
		goto c
	case 6:
		goto P
	default:
	}
	e = 788738
c:
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 52, 4)))
	E = 1478
	F = aU
	j = -40
Q:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[95]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[96]))), 0, 4)))
	if E < G {
		goto m
	}
	if ad+G <= E {
		goto m
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	ae = 2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+(E-G)<<(uint(ae)%32)+F<<(uint(ae)%32))), 0, 4)))
	ag = aY
R:
	*I(p.Add(a, v(u(c))+56)) = e
	*I(p.Add(a, v(u(c))+48)) = 11153792
	*I(p.Add(a, v(u(c))+52)) = c + 96
	Fn25222(m, l0, 1, 1478, ag, c+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
S:
	ac = 433701
	goto J
l:
	ab = h + 4
	if ab != 0 {
		C = Z + C
		h = ab
		goto I
	}
	goto S
P:
	e = 998824
	goto c
M:
	e = 971713
	goto c
O:
	e = 779698
	goto c
N:
	e = 1003899
	goto c
L:
	*I(p.Add(a, u(l6))) = t + 1
	goto d
T:
	ag = 433701
	goto R
m:
	af = j + 4
	if af != 0 {
		F = ad + F
		j = af
		goto Q
	}
	goto T
i:
	if l3 != 0 {
		goto U
	}
	d = N
	goto b
h:
	an = 3
	ao = f + -3
	if 2 < u(ao) {
		aq = an
		ar = an
		goto V
	}
	ap = ao << 2
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 11154184, 4)))
	a8 = *I(p.Add(a, v(u(ap))+v(k[97])))
	aq = a8
	ar = a7
V:
	a9 = *I(p.Add(a, u(l6)))
	if a9 == 0 {
		d = aq
		goto b
	}
	N = ar
	goto i
e:
	a1 = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 52, 4)))
	J = 1478
	K = a1
	l = -40
W:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[95]))), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[96]))), 0, 4)))
	if J < L {
		goto n
	}
	if aj+L <= J {
		goto n
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	ak = 2
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+(J-L)<<(uint(ak)%32)+K<<(uint(ak)%32))), 0, 4)))
	am = a5
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = H
	*I(p.Add(a, v(u(c))+16)) = 11153792
	Fn25222(m, l0, 1, 1478, am, c+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
z:
	H = 788738
	goto e
C:
	H = 998824
	goto e
A:
	d = 0
	goto b
B:
	d = 1
	goto b
Y:
	am = 433701
	goto X
n:
	al = l + 4
	if al != 0 {
		K = aj + K
		l = al
		goto W
	}
	goto Y
U:
	if f != 3 {
		d = N
		goto b
	}
	as = 2
	ba = *I(p.Add(a, u(l6)))
	if ba != 0 {
		d = as
		goto b
	}
	*I(p.Add(a, u(l6))) = r + -1
	d = as
	goto b
Z:
	ax = 433701
	goto E
j:
	aw = n + 4
	if aw != 0 {
		Q = au + Q
		n = aw
		goto D
	}
	goto Z
k:
	bl = 1
	*B(p.Add(a, u(l5))) = b(bl)
	goto G
F:
	bk = 1
	*B(p.Add(a, u(l4))) = b(bk)
	goto k
}
func Fn54321(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, c, aD, n, aE, aF, aG, o, q, aH, r, L, f, g, N i
	var O, s, t, P, aI, Q, aJ, aK, R, h, aL, aM, S, w i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, x, V, aW, W, X, Y j
	var y, aX, Z, aa, ab, ac, z, aY, ad, ae, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, af, ag, A, a8, ah, ai, C, a9, D, ba, bb, E, bc j
	var aj, ak, al, F, bd, am, an, ao, ap, G, be, aq, ar, d, H, as j
	var e, at, au, l, av, aw, ax, ay, az, K, bf, aA, aB j
	_, _ = aD, aH
	aC = m.G0
	b = aC - 48
	m.G0 = b
	c = Fn9478(m, l0)
	a = m.M
	if u(c) < 15 {
		goto e
	}
	aD = 0
	aN = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aP = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aQ = *J(p.Add(a, k[90]))
	aR = *J(p.Add(a, k[91]))
	aS = *J(p.Add(a, k[92]))
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aU = *J(p.Add(a, k[93]))
	aV = *J(p.Add(a, k[94]))
	T = 0
	x = T
	n = 14870720
	V = T
f:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(aN^aO^aP^aQ^aR^aS^aT^aU^aV)>>(uint(x)%64)))&255<<6)), 0, 8)))
	W = aW ^ V
	X = x + 8
	if X != 64 {
		x = X
		n = n + 8
		V = W
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l0+8, c+-8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = 0
	y = 0
	o = 14870720
g:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(W)>>(uint(y)%64)))&255<<6)), 0, 8)))
	Z = aX ^ Y
	aa = y + 8
	if aa != 64 {
		Y = Z
		y = aa
		o = o + 8
		goto g
	}
	ab = 0
	ac = ab
	q = 14870720
	z = ab
h:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(Z^base.I64_extend_i32_u(aF))>>(uint(z)%64)))&255<<6)), 0, 8)))
	ad = aY ^ ac
	ae = z + 8
	if ae != 64 {
		ac = ad
		q = q + 8
		z = ae
		goto h
	}
	d = ad
b:
	P = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	Fn52871(m, b+24, Q+16, b+47)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	as = 0
	e = 32
	at = j(v(d) >> (uint(e) % 64))
	au = j(v(H) >> (uint(e) % 64))
	l = 4294967295
	av = d & l
	aw = H & l
	ax = av * aw
	ay = j(v(ax)>>(uint(e)%64)) + av*au
	az = ay&l + at*aw
	*J(p.Add(a, v(u(b))+8)) = as*H + as*d + at*au + j(v(ay)>>(uint(e)%64)) + j(v(az)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = az<<(uint(e)%64) | ax&l
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+24))
	bf = *J(p.Add(a, v(u(b))+8))
	aA = d - K*bf
	if v(aA) < v(K) {
		goto i
	}
	aB = K
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aK+base.I32_wrap_i64(aA-aB)<<2)), 0, 4)))
	if R == 0 {
		w = P
		goto c
	}
	h = R
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aM = Fn9471(m, aL, l0)
	a = m.M
	if aM != 0 {
		goto l
	}
	w = h
c:
	m.G0 = b + 48
	return w
e:
	if 8 <= u(c) {
		goto m
	}
	C = -6002749292947317447
	f = 0
n:
	if c&7 == 0 {
		d = C
		goto b
	}
	if c&4 != 0 {
		goto o
	}
	g = f
	D = 0
p:
	if c&2 == 0 {
		O = g
		E = D
		goto q
	}
	N = l0 + g
	ba = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bb = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = g + 2
	E = ba<<8 | bb<<16 | D
q:
	if c&1 == 0 {
		aj = E
		goto r
	}
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 1))))
	aj = E | bc
r:
	ak = 0
	al = ak
	s = 14870720
	F = ak
s:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(C)>>(uint(F)%64)))&255<<6)), 0, 8)))
	am = bd ^ al
	an = F + 8
	if an != 64 {
		al = am
		s = s + 8
		F = an
		goto s
	}
	ao = 0
	ap = ao
	t = 14870720
	G = ao
t:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(am^aj)>>(uint(G)%64)))&255<<6)), 0, 8)))
	aq = be ^ ap
	ar = G + 8
	if ar != 64 {
		ap = aq
		t = t + 8
		G = ar
		goto t
	}
	d = aq
	goto b
a:
	return 0
m:
	aH = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	a2 = *J(p.Add(a, k[90]))
	a3 = *J(p.Add(a, k[91]))
	a4 = *J(p.Add(a, k[92]))
	a5 = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	a6 = *J(p.Add(a, k[93]))
	a7 = *J(p.Add(a, k[94]))
	af = 0
	ag = af
	r = 14870720
	A = af
u:
	L = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(aZ^a0^a1^a2^a3^a4^a5^a6^a7)>>(uint(A)%64)))&255<<6)), 0, 8)))
	ah = a8 ^ ag
	ai = A + 8
	if ai != 64 {
		ag = ah
		r = r + L
		A = ai
		goto u
	}
	C = ah
	f = L
	goto n
o:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))))
	g = f | 4
	D = a9 << 24
	goto p
i:
	aB = 0
	goto j
d:
	w = P
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if S != 0 {
		h = S
		goto k
	}
	goto d
	goto d
}
func Fn54507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, ah, f, ai, k, l, a3, a4, aj, ak, al, C, E, n, s, o i
	var am, an, a5, a6, a7, F, G, H, ao, K, L, N, O, ap, t, w i
	var x, y, z, a8, P, Q, aq, ar, q, R, S, as, T, at, V, au i
	var a9, av, aw, W, h, X, ba, bb, bc, bd, be, bf, bg, ax, ay, bh i
	var bi, az, bj, aA, bk, aB, bl, Y, bm, bn, aC, aD, bo, bp, aE, bq i
	var aF, br, aG, bs, bt, bu, aH, aI, bv, bw, aJ, bx, aK, by, aL, bz i
	var bA, aM, c, g, aN, bB, aO, bC, bD, bE, aP, Z, aQ, aR, aa, aS i
	var bF, aT, r i
	var bG, ab, ac, bH, bI, bJ, aU, ad, aV, A, bK, bL, ae, aW, aX, aY d
	var af d
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aZ, ag, a0, bW, a1, a2 j
	var bX, bY j
	_ = bB
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	ah = l8 << 4
	f = e + ah
	*I(p.Add(a, u(l7))) = f + ah
	ai = 1
	if l2 < l4<<(uint(ai)%32) {
		r = ai
		goto b
	}
	k = l0 + l1*24
	if u(k) <= u(l0) {
		goto d
	}
	l = l0
e:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4)))
	bG = Fn35221(m, l10, a3, l8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bG
	aj = l + 24
	if u(aj) < u(k) {
		l = aj
		goto e
	}
d:
	ak = l0 + 24
	al = k + -24
	if u(l0) < u(al) {
		goto f
	}
	N = ak
	O = l0
g:
	ap = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = 2
	t = 24
	w = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(w+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8))) = bM
	x = 16
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(w+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = bN
	y = 8
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(w+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = bP
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(z+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(z+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 8))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(z+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8))) = bT
	if l1 < 3 {
		r = ap
		goto b
	}
	a8 = m.G1
	P = a8 + 528
	Q = l0 + l1*24
	aq = 0
	ar = aq
	q = 1
	R = l6 + l3
	S = l1 + -2
	as = aq
	T = l5 + l3
h:
	at = R + l3
	if l4 <= l2-at {
		goto i
	}
	V = l0
j:
	au = V + 8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if a9 != 0 {
		goto k
	}
	*I(p.Add(a, u(au))) = 1
k:
	av = V + 24
	if u(av) < u(Q) {
		V = av
		goto j
	}
	r = q
b:
	return r
a:
	return 0
f:
	ab = d(-1.7976931348623157e+308)
	C = ak
	E = l0
	n = l0
l:
	s = n + 24
	if u(k) <= u(s) {
		aV = ab
		K = C
		L = E
		goto m
	}
	o = s
	ac = ab
	am = C
	an = E
n:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4)))
	bH = Fn35218(m, l10, a5, a6, l8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bI = *D(p.Add(a, u(n)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aU = base.F64_sub(base.F64_sub(bH, bI), bJ)
	F = base.F64_gt(aU, ac)
	if F != 0 {
		goto o
	}
	ad = ac
p:
	if F != 0 {
		goto q
	}
	G = am
r:
	if F != 0 {
		goto s
	}
	H = an
t:
	ao = o + 24
	if u(ao) < u(k) {
		o = ao
		ac = ad
		am = G
		an = H
		goto n
	}
	aV = ad
	K = G
	L = H
m:
	if u(s) < u(al) {
		ab = aV
		C = K
		E = L
		n = s
		goto l
	}
	N = K
	O = L
	goto g
o:
	ad = aU
	goto p
q:
	G = o
	goto r
s:
	H = n
	goto t
u:
	aa = l0
v:
	aS = aa + 8
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if bF != 0 {
		goto w
	}
	*I(p.Add(a, u(aS))) = 2
w:
	aT = aa + 24
	if u(aT) < u(Q) {
		aa = aT
		goto v
	}
	r = q
	goto b
i:
	aw = T + l3
	if l2-aw < l4 {
		goto u
	}
	W = ar
	h = l0
	X = as
	A = d(-1.7976931348623157e+308)
x:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ba != 0 {
		c = W
		g = X
		af = A
		goto c
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bK = Fn35218(m, l10, e, bb, l8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(h))+16))
	bL = Fn35218(m, l10, f, bd, l8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = base.F64_sub(bK, bL)
	aW = base.F64_abs(ae)
	if base.F64_gt(aW, A) == 0 {
		c = W
		g = X
		af = A
		goto c
	}
	if base.F64_ne(ae, d(0)) != 0 {
		aY = ae
		goto y
	}
	bf = m.G1
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf+536)), 0, 1))))
	if bg != 0 {
		goto z
	}
	ax = m.G1
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+536)), 0, 1))) = b(ay)
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+512)), 0, 1))))
	if bh&ay == 0 {
		goto A
	}
	bi = m.G1
	aB = bi + 508
B:
	bl = m.G1
	Fn53267(m)
	a = m.M
	bU = j(*U(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(bl+528)), 0, 8))) = bU
z:
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	aZ = 0
	Y = 14870720
	ag = aZ
	a0 = aZ
C:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(Y+base.I32_wrap_i64(j(v(bV)>>(uint(ag)%64)))&255<<6)), 0, 8)))
	a1 = bW ^ a0
	a2 = ag + 8
	if a2 != 64 {
		Y = Y + 8
		ag = a2
		a0 = a1
		goto C
	}
	bm = m.G1
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm+536)), 0, 1))))
	if bn != 0 {
		goto D
	}
	aC = m.G1
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aC+536)), 0, 1))) = b(aD)
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+512)), 0, 1))))
	if bo&aD == 0 {
		goto E
	}
	bp = m.G1
	aG = bp + 508
F:
	bs = m.G1
	Fn53267(m)
	a = m.M
	bX = j(*U(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(bs+528)), 0, 8))) = bX
D:
	*J(p.Add(a, u(P))) = a1
	bt = m.G1
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+536)), 0, 1))))
	if bu != 0 {
		goto G
	}
	aH = m.G1
	aI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+536)), 0, 1))) = b(aI)
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+512)), 0, 1))))
	if bv&aI == 0 {
		goto H
	}
	bw = m.G1
	aL = bw + 508
I:
	bz = m.G1
	Fn53267(m)
	a = m.M
	bY = j(*U(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(bz+528)), 0, 8))) = bY
G:
	bA = i(*B(p.Add(a, u(P))))
	if bA&1 != 0 {
		goto J
	}
	aX = d(0)
K:
	aY = aX
y:
	if base.F64_gt(aY, d(0)) != 0 {
		goto L
	}
	aM = 1
M:
	c = aM
	g = h
	af = aW
c:
	aN = h + 24
	if u(aN) < u(Q) {
		W = c
		h = aN
		X = g
		A = af
		goto x
	}
	bB = base.B2i32(c == 1)
	if c == 1 {
		goto N
	}
	aO = f
O:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	Fn35216(m, l10, aO, bC, l8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+8)) = c
	if l9 == 0 {
		Z = q
		goto P
	}
	bE = *I(p.Add(a, v(u(g))+12))
	if l9 == bE {
		goto Q
	}
	aP = q
R:
	Z = aP
P:
	if c == 1 {
		goto S
	}
	aQ = T
T:
	if c == 1 {
		goto U
	}
	aR = at
V:
	if 1 < S {
		ar = c
		q = Z
		R = aR
		S = S + -1
		as = g
		T = aQ
		goto h
	}
	r = Z
	goto b
A:
	az = m.G1
	bj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(az+512)), 0, 1))) = b(bj)
	aA = az + 508
	bk = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = bk
	aB = aA
	goto B
E:
	aE = m.G1
	bq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+512)), 0, 1))) = b(bq)
	aF = aE + 508
	br = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = br
	aG = aF
	goto F
H:
	aJ = m.G1
	bx = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+512)), 0, 1))) = b(bx)
	aK = aJ + 508
	by = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = by
	aL = aK
	goto I
J:
	aX = d(1)
	goto K
L:
	aM = 2
	goto M
N:
	aO = e
	goto O
Q:
	aP = c
	goto R
S:
	aQ = aw
	goto T
U:
	aR = R
	goto V
}
func Fn54741(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, c, aD, n, aE, aF, aG, o, q, aH, r, L, f, g, N i
	var O, s, t, P, aI, Q, aJ, aK, R, h, aL, aM, S, w i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, x, V, aW, W, X, Y j
	var y, aX, Z, aa, ab, ac, z, aY, ad, ae, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, af, ag, A, a8, ah, ai, C, a9, D, ba, bb, E, bc j
	var aj, ak, al, F, bd, am, an, ao, ap, G, be, aq, ar, d, H, as j
	var e, at, au, l, av, aw, ax, ay, az, K, bf, aA, aB j
	_, _ = aD, aH
	aC = m.G0
	b = aC - 48
	m.G0 = b
	c = Fn9478(m, l0)
	a = m.M
	if u(c) < 15 {
		goto e
	}
	aD = 0
	aN = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aP = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aQ = *J(p.Add(a, k[90]))
	aR = *J(p.Add(a, k[91]))
	aS = *J(p.Add(a, k[92]))
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aU = *J(p.Add(a, k[93]))
	aV = *J(p.Add(a, k[94]))
	T = 0
	x = T
	n = 14870720
	V = T
f:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(aN^aO^aP^aQ^aR^aS^aT^aU^aV)>>(uint(x)%64)))&255<<6)), 0, 8)))
	W = aW ^ V
	X = x + 8
	if X != 64 {
		x = X
		n = n + 8
		V = W
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l0+8, c+-8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = 0
	y = 0
	o = 14870720
g:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(W)>>(uint(y)%64)))&255<<6)), 0, 8)))
	Z = aX ^ Y
	aa = y + 8
	if aa != 64 {
		Y = Z
		y = aa
		o = o + 8
		goto g
	}
	ab = 0
	ac = ab
	q = 14870720
	z = ab
h:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(Z^base.I64_extend_i32_u(aF))>>(uint(z)%64)))&255<<6)), 0, 8)))
	ad = aY ^ ac
	ae = z + 8
	if ae != 64 {
		ac = ad
		q = q + 8
		z = ae
		goto h
	}
	d = ad
b:
	P = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	Fn52871(m, b+24, Q+16, b+47)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	as = 0
	e = 32
	at = j(v(d) >> (uint(e) % 64))
	au = j(v(H) >> (uint(e) % 64))
	l = 4294967295
	av = d & l
	aw = H & l
	ax = av * aw
	ay = j(v(ax)>>(uint(e)%64)) + av*au
	az = ay&l + at*aw
	*J(p.Add(a, v(u(b))+8)) = as*H + as*d + at*au + j(v(ay)>>(uint(e)%64)) + j(v(az)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = az<<(uint(e)%64) | ax&l
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+24))
	bf = *J(p.Add(a, v(u(b))+8))
	aA = d - K*bf
	if v(aA) < v(K) {
		goto i
	}
	aB = K
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aK+base.I32_wrap_i64(aA-aB)<<2)), 0, 4)))
	if R == 0 {
		w = P
		goto c
	}
	h = R
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aM = Fn9471(m, aL, l0)
	a = m.M
	if aM != 0 {
		goto l
	}
	w = h
c:
	m.G0 = b + 48
	return w
e:
	if 8 <= u(c) {
		goto m
	}
	C = -6002749292947317447
	f = 0
n:
	if c&7 == 0 {
		d = C
		goto b
	}
	if c&4 != 0 {
		goto o
	}
	g = f
	D = 0
p:
	if c&2 == 0 {
		O = g
		E = D
		goto q
	}
	N = l0 + g
	ba = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bb = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = g + 2
	E = ba<<8 | bb<<16 | D
q:
	if c&1 == 0 {
		aj = E
		goto r
	}
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 1))))
	aj = E | bc
r:
	ak = 0
	al = ak
	s = 14870720
	F = ak
s:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(C)>>(uint(F)%64)))&255<<6)), 0, 8)))
	am = bd ^ al
	an = F + 8
	if an != 64 {
		al = am
		s = s + 8
		F = an
		goto s
	}
	ao = 0
	ap = ao
	t = 14870720
	G = ao
t:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(am^aj)>>(uint(G)%64)))&255<<6)), 0, 8)))
	aq = be ^ ap
	ar = G + 8
	if ar != 64 {
		ap = aq
		t = t + 8
		G = ar
		goto t
	}
	d = aq
	goto b
a:
	return 0
m:
	aH = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	a2 = *J(p.Add(a, k[90]))
	a3 = *J(p.Add(a, k[91]))
	a4 = *J(p.Add(a, k[92]))
	a5 = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	a6 = *J(p.Add(a, k[93]))
	a7 = *J(p.Add(a, k[94]))
	af = 0
	ag = af
	r = 14870720
	A = af
u:
	L = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(aZ^a0^a1^a2^a3^a4^a5^a6^a7)>>(uint(A)%64)))&255<<6)), 0, 8)))
	ah = a8 ^ ag
	ai = A + 8
	if ai != 64 {
		ag = ah
		r = r + L
		A = ai
		goto u
	}
	C = ah
	f = L
	goto n
o:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))))
	g = f | 4
	D = a9 << 24
	goto p
i:
	aB = 0
	goto j
d:
	w = P
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if S != 0 {
		h = S
		goto k
	}
	goto d
	goto d
}
func Fn55163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, N, O, P, o, Q, R, S, T, V, W, g, c, q, X i
	var r, Y, Z, e, aa, ab, ac, ad, ae, af, ag, ah, ai, s, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, t, w, au, x, av, aw, h i
	var ax, ay, az, aA, aB, aC, aD, y, aE, z, A, aF, aG, aH, C, D i
	var E, l, F, aI, G, n, aJ, aK, aL, H, f, aM, aN, K i
	var aO j
	_, _, _, _ = an, aq, au, aM
	L = m.G0
	d = L - 32
	m.G0 = d
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if l1 == N {
		goto k
	}
	Fn58989(m, 207812, 503434, 306)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = d + 32
	return K
l:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if aH != 0 {
		f = 11
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+8))
	if C == 0 {
		goto m
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 264, 4)))
	if D != 0 {
		goto n
	}
m:
	if l1 == 10 {
		goto h
	}
	f = l1
c:
	aM = Fn55506(m, A)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	K = f
	goto g
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if P == 10 {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == -1 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 304, 4))) = o
i:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if R != 1 {
		goto d
	}
	if l1 == 10 {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+28))
	T = *I(p.Add(a, v(u(l0))+32))
	if S != T {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	W = *I(p.Add(a, v(u(l0))+40))
	g = W
o:
	if g == V {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if q&16777216 != 0 {
		goto p
	}
	Fn58989(m, 1470824, 503434, 316)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	aw = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 496, 4)))
	if h != 0 {
		goto q
	}
	K = l1
	goto g
p:
	r = *I(p.Add(a, v(u(c))+32))
	if r&64 == 0 {
		goto r
	}
	Fn58989(m, 1471015, 503434, 317)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
r:
	if r&2048 == 0 {
		goto s
	}
	Fn58989(m, 1446701, 503434, 318)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	if q&12582912 != 4194304 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 332
	*I(p.Add(a, v(u(d))+12)) = 503434
	aO = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, u(d))) = aO
	e = c + 472
	Fn58611(m, e, 0, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+44)) = ab&-12582913 | 8388608
	Fn58161(m, c+356)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = ad | 1024
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(472), 4)))))
	if ae != 0 {
		goto t
	}
	af = 0
	base.AtomicStore32_8(m, c, i(477), af)
t:
	ag = 0
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ah == ag {
		goto u
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ai != -268435456 {
		goto v
	}
u:
	s = 536870912
	aj = 0
	ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(s)))
	if aj < ak+s {
		goto w
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
j:
	g = g + 4
	goto o
f:
	x = *I(p.Add(a, v(u(l0))+32))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 60, 4)))
	*I(p.Add(a, v(u(x))+60)) = av | 4194304
	goto j
v:
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if as == -536870912 {
		w = 536870912
		goto x
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if at == -805306368 {
		goto y
	}
	t = 1
z:
	w = t
x:
	au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(w)))
	goto f
w:
	am = base.AtomicLoad32_8u(m, c, i(476))
	if am != 1 {
		goto f
	}
	an = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 4)))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[98])) = ar + 1
	goto f
y:
	t = 536870912
	goto z
q:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))))
	if ax != 0 {
		goto A
	}
	Fn58989(m, 216473, 503434, 350)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
A:
	if l1 == 10 {
		goto B
	}
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 1))) = b(az)
B:
	Fn54960(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn54959(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9058(m, aB)
	a = m.M
	aD = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 496, 4))) = 0
	y = *I(p.Add(a, v(u(l0))+32))
	if y != 0 {
		goto C
	}
	z = -1
D:
	A = Fn55504(m, d+12, 8, z, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto l
C:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	z = aE
	goto D
e:
	return 0
h:
	F = 10
	aI = *I(p.Add(a, v(u(l0))+32))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 100, 4)))
	if G == 0 {
		f = F
		goto c
	}
	n = G
E:
	aJ = *I(p.Add(a, v(u(l0))+28))
	aK = *I(p.Add(a, v(u(l0))+32))
	if aJ == aK {
		goto F
	}
	Fn55347(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
F:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 348, 4)))
	if H != 0 {
		n = H
		goto E
	}
	f = F
	goto c
n:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(6288), 4)))))
	if E != 0 {
		goto G
	}
	l = l1
H:
	if l1 != 10 {
		f = l
		goto c
	}
	if E != 0 {
		f = l
		goto c
	}
	goto h
G:
	l = 12
	goto H
}
func Fn56231(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, c, aD, n, aE, aF, aG, o, q, aH, r, L, f, g, N i
	var O, s, t, P, aI, Q, aJ, aK, R, h, aL, aM, S, w i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, x, V, aW, W, X, Y j
	var y, aX, Z, aa, ab, ac, z, aY, ad, ae, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, af, ag, A, a8, ah, ai, C, a9, D, ba, bb, E, bc j
	var aj, ak, al, F, bd, am, an, ao, ap, G, be, aq, ar, d, H, as j
	var e, at, au, l, av, aw, ax, ay, az, K, bf, aA, aB j
	_, _ = aD, aH
	aC = m.G0
	b = aC - 48
	m.G0 = b
	c = Fn9478(m, l0)
	a = m.M
	if u(c) < 15 {
		goto e
	}
	aD = 0
	aN = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aP = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aQ = *J(p.Add(a, k[90]))
	aR = *J(p.Add(a, k[91]))
	aS = *J(p.Add(a, k[92]))
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aU = *J(p.Add(a, k[93]))
	aV = *J(p.Add(a, k[94]))
	T = 0
	x = T
	n = 14870720
	V = T
f:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(aN^aO^aP^aQ^aR^aS^aT^aU^aV)>>(uint(x)%64)))&255<<6)), 0, 8)))
	W = aW ^ V
	X = x + 8
	if X != 64 {
		x = X
		n = n + 8
		V = W
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l0+8, c+-8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = 0
	y = 0
	o = 14870720
g:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(W)>>(uint(y)%64)))&255<<6)), 0, 8)))
	Z = aX ^ Y
	aa = y + 8
	if aa != 64 {
		Y = Z
		y = aa
		o = o + 8
		goto g
	}
	ab = 0
	ac = ab
	q = 14870720
	z = ab
h:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(Z^base.I64_extend_i32_u(aF))>>(uint(z)%64)))&255<<6)), 0, 8)))
	ad = aY ^ ac
	ae = z + 8
	if ae != 64 {
		ac = ad
		q = q + 8
		z = ae
		goto h
	}
	d = ad
b:
	P = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	Fn52871(m, b+24, Q+16, b+47)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	as = 0
	e = 32
	at = j(v(d) >> (uint(e) % 64))
	au = j(v(H) >> (uint(e) % 64))
	l = 4294967295
	av = d & l
	aw = H & l
	ax = av * aw
	ay = j(v(ax)>>(uint(e)%64)) + av*au
	az = ay&l + at*aw
	*J(p.Add(a, v(u(b))+8)) = as*H + as*d + at*au + j(v(ay)>>(uint(e)%64)) + j(v(az)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = az<<(uint(e)%64) | ax&l
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+24))
	bf = *J(p.Add(a, v(u(b))+8))
	aA = d - K*bf
	if v(aA) < v(K) {
		goto i
	}
	aB = K
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aK+base.I32_wrap_i64(aA-aB)<<2)), 0, 4)))
	if R == 0 {
		w = P
		goto c
	}
	h = R
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aM = Fn9471(m, aL, l0)
	a = m.M
	if aM != 0 {
		goto l
	}
	w = h
c:
	m.G0 = b + 48
	return w
e:
	if 8 <= u(c) {
		goto m
	}
	C = -6002749292947317447
	f = 0
n:
	if c&7 == 0 {
		d = C
		goto b
	}
	if c&4 != 0 {
		goto o
	}
	g = f
	D = 0
p:
	if c&2 == 0 {
		O = g
		E = D
		goto q
	}
	N = l0 + g
	ba = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bb = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = g + 2
	E = ba<<8 | bb<<16 | D
q:
	if c&1 == 0 {
		aj = E
		goto r
	}
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 1))))
	aj = E | bc
r:
	ak = 0
	al = ak
	s = 14870720
	F = ak
s:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(C)>>(uint(F)%64)))&255<<6)), 0, 8)))
	am = bd ^ al
	an = F + 8
	if an != 64 {
		al = am
		s = s + 8
		F = an
		goto s
	}
	ao = 0
	ap = ao
	t = 14870720
	G = ao
t:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(am^aj)>>(uint(G)%64)))&255<<6)), 0, 8)))
	aq = be ^ ap
	ar = G + 8
	if ar != 64 {
		ap = aq
		t = t + 8
		G = ar
		goto t
	}
	d = aq
	goto b
a:
	return 0
m:
	aH = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	a2 = *J(p.Add(a, k[90]))
	a3 = *J(p.Add(a, k[91]))
	a4 = *J(p.Add(a, k[92]))
	a5 = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	a6 = *J(p.Add(a, k[93]))
	a7 = *J(p.Add(a, k[94]))
	af = 0
	ag = af
	r = 14870720
	A = af
u:
	L = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(aZ^a0^a1^a2^a3^a4^a5^a6^a7)>>(uint(A)%64)))&255<<6)), 0, 8)))
	ah = a8 ^ ag
	ai = A + 8
	if ai != 64 {
		ag = ah
		r = r + L
		A = ai
		goto u
	}
	C = ah
	f = L
	goto n
o:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))))
	g = f | 4
	D = a9 << 24
	goto p
i:
	aB = 0
	goto j
d:
	w = P
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if S != 0 {
		h = S
		goto k
	}
	goto d
	goto d
}
func Fn56540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aq, c, F, V, ar, as, at, au, av, aw, y, G, W, l, ax, X i
	var ay, d, az, Y, aA, aB, aC, aD, z, aE, aF, aG, aH, aI, aJ, q i
	var aK, aL, Z, A, aa, aM, aN, ab, ac, aO, ad, K, L, f, w, N i
	var r, s, n, C, aP, ae, aQ, aR, aS, aT, aU, af, aV, aW, aX, aY i
	var aZ, a0, ag, a1, O, D, P, Q, R, x, ah, a2, E, S, ai, o i
	var a3, aj, a4, e, a5, ak, a6, a7, a8, a9, ba, bb, bc, T, t, al i
	var am, bd, be, bf, an, ao, bg, bh, bi, bj, bk, ap, bl i
	var bm, bn, bo, g, bp j
	_, _, _, _, _, _ = ar, at, aI, bd, bg, bj
	aq = m.G0
	c = aq - 48
	m.G0 = c
	if l2 == 0 {
		goto l
	}
	F = l2
m:
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = V
	*I(p.Add(a, v(u(c))+32)) = V
	if l7 != 0 {
		goto n
	}
	ar = Fn54208(m, l6, F, c+36, l3, c+32, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
o:
	av = *I(p.Add(a, v(u(c))+36))
	if av != 0 {
		goto p
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 4)))
	y = l6 + aw
	G = 0
	W = *I(p.Add(a, v(u(l6))+20))
	if W == G {
		d = G
		goto d
	}
	l = W
q:
	if u(y) < u(l) {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if u(l+ax) < u(y) {
		goto e
	}
	d = l
d:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if y == d+az {
		goto b
	}
	Y = y - d
	*I(p.Add(a, v(u(d))+40)) = Y
	if l6 == d {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if Y != aA {
		goto b
	}
	Fn59057(m, l6, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	Fn59059(m, l6)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
r:
	T = 1
	t = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 544, 8))) = g
	al = l5 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 1128, 1))) = b(T)
	*I(p.Add(a, v(u(l5))+1084)) = t
	*J(p.Add(a, v(u(l5))+1076)) = g
	am = l5 + 564
	*I(p.Add(a, v(u(l5))+548)) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+560)), 0, 4))) = t
	*I(p.Add(a, u(al))) = am
	bd = 556
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l5, i(556), 4)))))
	bf = be + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l5, i(556), 4))), u(bf))
	*J(p.Add(a, u(l5))) = g
	an = l5 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = g
	*I(p.Add(a, v(u(l5))+540)) = t
	*J(p.Add(a, v(u(l5))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+16)), 0, 4))) = t
	ao = l5 + 20
	*I(p.Add(a, v(u(l5))+4)) = ao
	*I(p.Add(a, u(an))) = ao
	bg = 12
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l5, i(12), 4)))))
	bi = bh + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l5, i(12), 4))), u(bi))
	*J(p.Add(a, v(u(l5))+1104)) = 12231
	*J(p.Add(a, v(u(l5))+1096)) = g
	*H(p.Add(a, v(u(l5))+1088)) = h(t)
	*B(p.Add(a, v(u(l5))+1090)) = b(t)
	*I(p.Add(a, v(u(l5))+1112)) = l5
	Fn57559(m, l5)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 5480
	*I(p.Add(a, v(u(c))+40)) = 517148
	bp = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = bp
	bj = Fn54335(m, l4, 1, l5, c+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = Fn54205(m, l4, l5)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ap != 0 {
		F = ap
		goto m
	}
l:
	m.G0 = c + 48
	return
n:
	at = Fn54209(m, l6, F, c+36, l3, c+32, l5)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto o
	}
a:
	return
p:
	aD = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(aD))
	aE = base.AtomicLoad32_8u(m, z, i(28))
	if aE != 1 {
		goto s
	}
	aF = 0
	base.AtomicStore32_8(m, z, i(28), aF)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[98])) = aJ + 1
s:
	q = *I(p.Add(a, v(u(c))+36))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	aL = *I(p.Add(a, v(u(q))+64))
	Z = *I(p.Add(a, v(u(q))+60))
	A = Z & 1023
	if A != 0 {
		goto t
	}
	aa = 0
	ab = aa
	ac = aa
u:
	aO = *I(p.Add(a, v(u(q))+52))
	ad = i(u(aO) >> 10)
	if (ad|Z)&1023 == 0 {
		goto v
	}
	K = 0
	L = ad & 1023
	f = ab
	w = K
	N = base.B2i32(L != K)
	r = ac
	s = aK
	n = aL
	C = K
f:
	if N&1 == 0 {
		goto g
	}
	if A == 0 {
		goto h
	}
	if w == A {
		goto h
	}
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 2))))
	ae = 1023
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 2))))
	if u(aQ&ae) <= u(aP&ae) {
		goto g
	}
h:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 15, 1))))
	if aR != 1 {
		goto w
	}
	aS = *I(p.Add(a, v(u(c))+36))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Fn56541(m, l0, bm, s, n, -1, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
w:
	af = 1
	aV = Fn9478(m, s)
	a = m.M
	O = f
	D = w
	P = r
	Q = s + aV + af
	R = n + 24
	x = C + af
x:
	ah = base.B2i32(u(x) < u(L))
	if u(x) < u(L) {
		f = O
		w = D
		N = ah
		r = P
		s = Q
		n = R
		C = x
		goto f
	}
	if u(D) < u(A) {
		f = O
		w = D
		N = ah
		r = P
		s = Q
		n = R
		C = x
		goto f
	}
v:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 4)))
	E = l6 + a2
	S = 0
	ai = *I(p.Add(a, v(u(l6))+20))
	if ai == S {
		e = S
		goto i
	}
	o = ai
y:
	if u(E) < u(o) {
		goto j
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if u(o+a3) < u(E) {
		goto j
	}
	e = o
i:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if E == e+a5 {
		goto c
	}
	ak = E - e
	*I(p.Add(a, v(u(e))+40)) = ak
	if l6 == e {
		goto c
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if ak != a6 {
		goto c
	}
	Fn59057(m, l6, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	Fn59059(m, l6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 6357
	*I(p.Add(a, v(u(c))+24)) = 507062
	bo = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = bo
	a9 = *I(p.Add(a, k[99]))
	Fn52839(m, a9, c+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+36))
	Fn54131(m, bb, l0, c+32, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto r
z:
	d = G
	goto d
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn59057(m, l6, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if X != 0 {
		l = X
		goto q
	}
	goto z
t:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4)))
	aN = *I(p.Add(a, v(u(q))+68))
	ab = aN
	ac = aM
	goto u
g:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))))
	if aW != 1 {
		goto A
	}
	aX = *I(p.Add(a, v(u(c))+36))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Fn56541(m, l0, bn, r, f, (aY+1)&65535+-1, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
A:
	ag = 1
	a1 = Fn9478(m, r)
	a = m.M
	O = f + 40
	D = w + ag
	P = r + a1 + ag
	Q = s
	R = n
	x = C
	goto x
k:
	e = S
	goto i
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, l6, o)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if aj != 0 {
		o = aj
		goto y
	}
	goto k
	goto k
}
func Fn56957(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, l, ao i
	var ap, g, aq, ar, o, as, at, au, av, aw, ax, ay, C, az, aA, D i
	var q, aB, E, w, aC, aD, aE, aF, F, aG, aH, G, e, K, aI, aJ i
	var aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, x, L, aU, N, O i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var r, bb i
	var bc, bd, y, z, P, n, f, Q, s, R, S, T, W, X, Y, Z j
	var A, be, aa, ab, bf, bg, bh j
	_, _ = ax, a6
	t = 0
	ac = m.G0
	c = ac - 64
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ae, i(464), 8)))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	if bc != bd {
		r = t
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aj, i(116), 4)))))
	if ah == ak {
		goto f
	}
	al = *I(p.Add(a, v(u(l0))+8))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 48, 4)))
	r = base.B2i32(an&240 == 32)
c:
	m.G0 = c + 64
	return r
g:
	Fn58989(m, 1437733, 512797, 1363)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap, i(116), 4)))))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if aq&240 != 32 {
		r = t
		goto c
	}
	ar = *I(p.Add(a, u(l)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(as))
	at = base.AtomicLoad32_8u(m, o, i(28))
	if at != 1 {
		goto h
	}
	au = 0
	base.AtomicStore32_8(m, o, i(28), au)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[98])) = ay + 1
h:
	C = *I(p.Add(a, v(u(g))+48))
	if C&8192 == 0 {
		goto i
	}
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	q = az + 98392
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = g + 56
	aB = *I(p.Add(a, v(u(g))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = i(u(aB) >> 3)
	E = c + 48
	w = Fn56943(m, E, 0)
	a = m.M
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aD = *I(p.Add(a, u(l)))
	y = *J(p.Add(a, v(u(g))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn52871(m, E, aE+16, c+40)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	F = c + 16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	P = 0
	n = 4294967295
	f = 32
	Q = j(v(y) >> (uint(f) % 64))
	s = y&n*1048577 + Q ^ 1653893711
	R = j(v(s) >> (uint(f) % 64))
	S = j(v(z) >> (uint(f) % 64))
	T = s & n
	W = z & n
	X = T * W
	Y = j(v(X)>>(uint(f)%64)) + T*S
	Z = Y&n + R*W
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = P*z + P*s + R*S + j(v(Y)>>(uint(f)%64)) + j(v(Z)>>(uint(f)%64))
	*J(p.Add(a, u(F))) = Z<<(uint(f)%64) | X&n
	aG = *I(p.Add(a, u(q)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 4)))
	A = *J(p.Add(a, v(u(c))+48))
	be = *J(p.Add(a, v(u(c))+24))
	aa = s - A*be
	if v(aa) < v(A) {
		goto j
	}
	ab = A
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aH+base.I32_wrap_i64(aa-ab)<<2)), 0, 4)))
	if G == 0 {
		goto l
	}
	e = G
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if aI != base.I32_wrap_i64(y) {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aJ != base.I32_wrap_i64(Q) {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if u(aK) <= u(w) {
		goto a
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(u(w)>>3))), 56, 1))))
	if i(1)<<(uint(w&7)%32)&aL == 0 {
		goto a
	}
	d = *I(p.Add(a, u(e)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if d == aM {
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	if aN&1 != 0 {
		goto a
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 424, 1))))
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(d))+264))
	if aP == 0 {
		goto a
	}
	aQ = 0
	*H(p.Add(a, v(u(c))+48)) = h(aQ)
	aR = Fn56941(m, g, e, c+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 2009
	*I(p.Add(a, v(u(c))+40)) = 512797
	bf = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = bf
	Fn52839(m, d, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(d))+264))
	if x == 0 {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6240, 4)))
	if L != 0 {
		N = L
		goto o
	}
	aU = *I(p.Add(a, v(u(x))+v(k[100])))
	N = aU
o:
	if 0 < N {
		goto d
	}
n:
	O = *I(p.Add(a, v(u(d))+36))
	if O&-1610612736 != 0 {
		goto d
	}
	aV = i(*B(p.Add(a, v(u(d))+40)))
	if aV != 0 {
		goto d
	}
	aW = 1
	*B(p.Add(a, v(u(d))+40)) = b(aW)
	*I(p.Add(a, v(u(d))+36)) = O | -2147483648
	aX = m.G1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+376)), 0, 4)))
	aZ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(i(0)), base.Ui32(aY)))
	if aZ != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+48)) = d
	bg = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	*J(p.Add(a, v(u(c))+56)) = bg
	Fn57060(m, aC, c+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
d:
	a1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(a1))
	a2 = base.AtomicLoad32_8u(m, d, i(28))
	if a2 != 1 {
		goto a
	}
	a3 = 0
	base.AtomicStore32_8(m, d, i(28), a3)
	a4 = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[98])) = a7 + 1
a:
	if K != 0 {
		e = K
		goto m
	}
l:
	*I(p.Add(a, v(u(c))+52)) = 2027
	*I(p.Add(a, v(u(c))+48)) = 512797
	a8 = *I(p.Add(a, u(l)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	bh = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(c))) = bh
	Fn52839(m, a9, c)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		r = t
		goto c
	}
b:
	return 0
i:
	aA = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if C&16384 != aA {
		q = D + 98408
		goto e
	}
	q = D + 98376
	goto e
j:
	ab = 0
	goto k
}
func Fn57386(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, D, E, ac, ad, ae, af, c, ag, ah, g, F i
	var ai, h, G, aj, l, n, ak, o, H, e, K, q, L, r, al, s i
	var t, am, w, x, d, an, y, ao, f, ap, N, aq, O, z, ar, P i
	var as, Q, at, au, R, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, T, aQ, aR, aS, aT, aU i
	var aV, aW, U, aX, aY, aZ, a0, A, V, W, a1, X, a2, a3, C i
	var a4, a5, a6, a7 j
	_, _, _, _, _, _, _, _ = ac, ae, ap, av, aG, aO, aX, a2
	Y = m.G0
	b = Y - 48
	m.G0 = b
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416197, 1))))
	if Z != 1 {
		goto b
	}
	aa = 0
	ab = *I(p.Add(a, k[101]))
	D = i(*S(p.Add(a, k[102])))
	if D < aa {
		goto g
	}
	E = D
h:
	if E == 0 {
		goto i
	}
	ac = Fn7953(m, 18411976, 1536772, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	ae = Fn7953(m, 18411976, 23916, 42)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = Fn9626(m, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 0
	F = Fn64572(m, ah, 65536, g, g)
	a = m.M
	if F == g {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 3
j:
	ai = *I(p.Add(a, u(c)))
	h = 0
	G = Fn64572(m, ai, 2, h, h)
	a = m.M
	if G == h {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 11066
k:
	aj = *I(p.Add(a, u(c)))
	l = 0
	n = Fn64572(m, aj, 512, l, l)
	a = m.M
	if n == l {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 6
	*I(p.Add(a, u(n))) = 1007706
l:
	ak = *I(p.Add(a, u(c)))
	o = 0
	H = Fn64572(m, ak, 128, o, o)
	a = m.M
	if H == o {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 698
m:
	e = 44
n:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[103]))), 0, 1))))
	if K == 47 {
		goto c
	}
	if K == 92 {
		goto c
	}
	q = -1
	L = e + q
	if L != q {
		e = L
		goto n
	}
	r = q
o:
	al = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, al, 64, s, s)
	a = m.M
	if t == s {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 43 - r
	*I(p.Add(a, u(t))) = r + 518256
p:
	am = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, am, 256, w, w)
	a = m.M
	if x == w {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 13
	*I(p.Add(a, u(x))) = 111368
q:
	d = Fn9646(m, b+4, 1543295)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	y = 0
	ao = *I(p.Add(a, k[104]))
	f = i(*S(p.Add(a, k[102])))
	ap = base.B2i32(f < y)
	if f < y {
		goto r
	}
	N = 18411976
s:
	aq = *I(p.Add(a, k[101]))
	if f < y {
		goto t
	}
	O = f
u:
	z = Fn7953(m, d, N, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	P = z + 8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = as
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = a4
	*J(p.Add(a, u(z))) = 0
	Q = 0
	*I(p.Add(a, u(P))) = Q
	at = *I(p.Add(a, v(u(b))+16))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if au < Q {
		goto v
	}
	R = b + 16
w:
	*I(p.Add(a, u(b))) = R
	av = Fn9627(m, c, 11066, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto x
	}
	aI = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aI {
		goto y
	}
	aJ = *I(p.Add(a, v(u(b))+16))
	aK = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
y:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aL {
		goto z
	}
	aM = *I(p.Add(a, u(d)))
	aN = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
z:
	aO = Fn9629(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = 1
	aQ = Fn57385(m, T)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	if aQ != 0 {
		C = T
		goto f
	}
b:
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18416200, 4)))
	if aT == aS {
		goto A
	}
	Fn57691(m, 18416200)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	*I(p.Add(a, k[105])) = aV
A:
	aW = 0
	U = *I(p.Add(a, k[106]))
	if U == -1 {
		goto B
	}
	aX = Fn57604(m, U)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, k[106])) = -1
B:
	aZ = 0
	a0 = *I(p.Add(a, k[107]))
	A = i(*S(p.Add(a, k[108])))
	if A < aZ {
		goto C
	}
	V = A
D:
	if V == 0 {
		C = aW
		goto f
	}
	W = 0
	a1 = *I(p.Add(a, k[109]))
	if A < W {
		goto E
	}
	X = 18411988
F:
	a2 = Fn57601(m, X, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = W
f:
	m.G0 = b + 48
	return C
g:
	E = ab
	goto h
a:
	return 0
c:
	r = e
	goto o
d:
	aF = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
e:
	aB = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aC {
		goto G
	}
	aD = *I(p.Add(a, u(d)))
	aE = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto d
r:
	N = ao
	goto s
t:
	O = aq
	goto u
v:
	R = at
	goto w
x:
	ax = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ay {
		goto H
	}
	az = *I(p.Add(a, v(u(b))+16))
	aA = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, az, aA&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto e
C:
	V = a0
	goto D
E:
	X = a1
	goto F
}
func Fn57438(m *base.Module) int32 {
	a := m.M
	var E, c, F, x, G, H, K, d, L, y, z, f, g, N, A, O i
	var P, Q, R, S, T, h, U, V, W, X, Y, Z, aa, ab, l, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, n, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, C, az, o, q, aA, aB, r i
	var e, D, s, aC, aD, aE, t, aF, aG, w j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, R, U, X, aa, ah, aj, an, ap, as, av, ax, az, aA
	E = m.G0
	c = E - 64
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if F != 0 {
		r = 1
		goto e
	}
	x = 0
	G = i(*B(p.Add(a, k[110])))
	if G == x {
		r = x
		goto e
	}
	H = 0
	K = *I(p.Add(a, k[111]))
	if K == H {
		goto h
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 52, 56))) = 10213084
	*I(p.Add(a, base.MemoryEA32(m, u(c), 56, 60))) = 0
	d = Fn27255(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 60, 64))) = d
	y = *I(p.Add(a, base.MemoryEA32(m, u(d), 6944, 6948)))
	if y == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+56)) = y
j:
	z = 0
	*B(p.Add(a, v(u(d))+v(k[112]))) = b(z)
	*B(p.Add(a, v(u(d))+1716)) = b(z)
	f = *I(p.Add(a, base.MemoryEA32(m, 0, 18527752, 18527756)))
	*I(p.Add(a, base.MemoryEA32(m, u(f), 248, 252))) = 23991
	*I(p.Add(a, v(u(f))+244)) = 23992
	*I(p.Add(a, v(u(f))+240)) = 23993
	*I(p.Add(a, v(u(f))+236)) = 23994
	*I(p.Add(a, v(u(f))+232)) = 23995
	*I(p.Add(a, v(u(f))+228)) = 23996
	e = *J(p.Add(a, v(u(d))+1440))
	*J(p.Add(a, v(u(d))+1440)) = e&-786689 | 524288
	*I(p.Add(a, v(u(d))+v(k[113]))) = c + 52
	g = *I(p.Add(a, v(u(d))+1028))
	*I(p.Add(a, v(u(c))+4)) = g
	base.MemoryFill(m, c+8, i(0), i(40))
	N = *I(p.Add(a, base.MemoryEA32(m, u(g), 184, 188)))
	*I(p.Add(a, v(u(c))+48)) = N
	*I(p.Add(a, v(u(g))+184)) = c + 4
	D = e & 262144
	A = Fn9754(m, 542566, 151043)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if A == 0 {
		goto k
	}
	P = Fn28317(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn28314(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn23920(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	h = *I(p.Add(a, k[114]))
	s = 0
	*J(p.Add(a, base.MemoryEA32(m, u(h), 228, 236))) = s
	*J(p.Add(a, base.MemoryEA32(m, u(h+236), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA32(m, u(h+244), 0, 8))) = s
l:
	aa = Fn46843(m, c+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if D == 0 {
		goto m
	}
	aE = *J(p.Add(a, v(u(d))+1440))
	*J(p.Add(a, v(u(d))+1440)) = aE | 262144
m:
	*J(p.Add(a, v(u(d))+1440)) = e
	if A != 0 {
		q = 0
		goto f
	}
	*J(p.Add(a, v(u(d))+1440)) = e&-524545 | 524288
	l = *I(p.Add(a, v(u(d))+1028))
	*I(p.Add(a, v(u(c))+4)) = l
	base.MemoryFill(m, c+8, i(0), i(40))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(l), 184, 188)))
	*I(p.Add(a, v(u(c))+48)) = ac
	*I(p.Add(a, v(u(l))+184)) = c + 4
	*I(p.Add(a, u(c))) = 14862160
	ad = *I(p.Add(a, k[111]))
	ae = *I(p.Add(a, base.MemoryEA32(m, u(ad), 0, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, c, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto n
	}
	ah = Fn28317(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn28314(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn23920(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	n = *I(p.Add(a, k[114]))
	t = 0
	*J(p.Add(a, base.MemoryEA32(m, u(n), 228, 236))) = t
	*J(p.Add(a, base.MemoryEA32(m, u(n+236), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA32(m, u(n+244), 0, 8))) = t
	an = Fn46843(m, c+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*J(p.Add(a, v(u(d))+1440)) = e
	q = am
f:
	aA = Fn20532(m, c+52)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	r = q
e:
	m.G0 = c + 64
	return r
g:
	ax = Fn46843(m, c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	*J(p.Add(a, v(u(d))+1440)) = e
	C = 1
	az = 0
	*B(p.Add(a, k[115])) = b(C)
	o = *I(p.Add(a, k[114]))
	w = 0
	*J(p.Add(a, base.MemoryEA32(m, u(o), 228, 236))) = w
	*J(p.Add(a, base.MemoryEA32(m, u(o+236), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA32(m, u(o+244), 0, 8))) = w
	q = C
	goto f
c:
	au = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn20532(m, c+52)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
d:
	return 0
h:
	Fn58989(m, 206641, 506742, 325)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto d
b:
	W = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn46843(m, c+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if D == 0 {
		goto o
	}
	aD = *J(p.Add(a, base.MemoryEA32(m, u(d), 1440, 1448)))
	*J(p.Add(a, v(u(d))+1440)) = aD | 262144
o:
	*J(p.Add(a, base.MemoryEA32(m, u(d), 1440, 1448))) = e
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
k:
	U = Fn26350(m, d, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto l
a:
	ar = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn46843(m, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA32(m, u(d), 1440, 1448))) = e
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto c
n:
	ap = Fn26350(m, d, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn58056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, aH, W, aI, X, f, aJ, Y, y, aK, aL, aM, Z, e, aN, aa i
	var z, aO, aP, aQ, ab, aR, aS, aT, s, aU, aV, ac, aW, aX, t, ad i
	var aY, aZ, w, A, ae, o, a0, af, a1, g, a2, ag, a3, a4, a5, a6 i
	var a7, a8, x, a9, ah, ai, C, aj, ak, ba, bb, D, E, c, l, al i
	var am, bc, bd, an, be, ao, ap, bf, bg, bh, aq, F, ar, as, bi, bj i
	var G, K, d, n, at, au, bk, bl, av, bm, aw, ax, bn, bo, bp, bq i
	var br, bs, bt, bu, L, ay, bv, N, az, bw, aA, bx, O, aB, by, P i
	var aC, aD, aE, aF, bz, Q, bA, bB, bC, R, aG, bD, S, bE, bF, bG j
	var q, bH, r j
	_, _, _, _ = bc, bf, bk, bn
	T = *I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24)))
	aH = *I(p.Add(a, base.MemoryEA32(m, u(T), 184, 188)))
	if aH == 0 {
		goto i
	}
	W = Fn58053(m, T, l0, l1, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if W != 10 {
		P = W
		goto d
	}
i:
	X = 0
	f = Fn59055(m, X, 1024, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	Y = f + 16
	aC = 0
	*J(p.Add(a, base.MemoryEA32(m, u(Y), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA32(m, u(f), 8, 16))) = aC
	y = f + 24
	aK = 0
	*I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4))) = aK
	*I(p.Add(a, u(Y))) = f
	*I(p.Add(a, base.MemoryEA32(m, u(f), 20, 24))) = f
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	aM = aL + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(aM))
j:
	Z = 0
	e = Fn59055(m, Z, 1024, Z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	aa = e + 16
	aD = 0
	*J(p.Add(a, base.MemoryEA32(m, u(aa), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA32(m, u(e), 8, 16))) = aD
	z = e + 24
	aO = 0
	*I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4))) = aO
	*I(p.Add(a, u(aa))) = e
	*I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24))) = e
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	aQ = aP + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(aQ))
k:
	ab = 3
	aE = 0
	aR = *I(p.Add(a, v(u(l0))+20))
	aS = i(*B(p.Add(a, base.MemoryEA32(m, u(aR), 49, 50))))
	if aS&128 != 0 {
		t = ab
		R = aE
		goto e
	}
	aT = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if aT != 0 {
		goto f
	}
	s = *I(p.Add(a, k[116]))
	aF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(64), 8)))))
	if -1 < aF {
		Q = aF
		goto l
	}
	bz = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(72), 8)))))
	Q = bz
l:
	bA = base.I64_div_u_s(Q, j(496))
	bB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(2752), 8)))))
	if v(Q+bA<<4+12) <= v(bB) {
		goto f
	}
	Fn57126(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = *I(p.Add(a, v(u(l0))+20))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(aV), 48, 52)))
	if ac&524288 != 0 {
		goto m
	}
	t = i(u(ac)>>7) & 2
	R = aE
e:
	ad = Fn58050(m, t, 2, l0, f, e, l1, R, l2, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ad != 1000 {
		L = ad
		goto n
	}
	aZ = *I(p.Add(a, base.MemoryEA32(m, u(e), 44, 48)))
	w = e + aZ
	A = 0
	ae = *I(p.Add(a, v(u(e))+20))
	if ae == A {
		g = A
		goto g
	}
	o = ae
o:
	if u(w) < u(o) {
		goto h
	}
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(o), 40, 44)))
	if u(o+a0) < u(w) {
		goto h
	}
	g = o
g:
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(g), 40, 44)))
	if w == g+a2 {
		goto c
	}
	ag = w - g
	*I(p.Add(a, v(u(g))+40)) = ag
	if e == g {
		goto c
	}
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(g), 44, 48)))
	if ag != a3 {
		goto c
	}
	Fn59057(m, e, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
c:
	Fn59059(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(l0))+20))
	a7 = i(*B(p.Add(a, base.MemoryEA32(m, u(a6), 49, 50))))
	if a7&128 != 0 {
		goto p
	}
	a8 = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if a8 != 0 {
		goto b
	}
	x = *I(p.Add(a, k[116]))
	aG = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(64), 8)))))
	if -1 < aG {
		S = aG
		goto q
	}
	bD = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(72), 8)))))
	S = bD
q:
	bE = base.I64_div_u_s(S, j(496))
	bF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(2752), 8)))))
	if v(S+bE<<4+12) <= v(bF) {
		goto b
	}
	Fn57126(m, x)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	bt = Fn58050(m, t, 33, l0, f, e, l1, 0, l2, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	L = bt
n:
	ay = *I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24)))
	Fn59059(m, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ay == 0 {
		goto r
	}
	N = ay
s:
	az = *I(p.Add(a, base.MemoryEA32(m, u(N), 8, 12)))
	Fn59057(m, e, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if az != 0 {
		N = az
		goto s
	}
r:
	aA = *I(p.Add(a, base.MemoryEA32(m, u(f), 20, 24)))
	Fn59059(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aA == 0 {
		P = L
		goto d
	}
	O = aA
t:
	aB = *I(p.Add(a, base.MemoryEA32(m, u(O), 8, 12)))
	Fn59057(m, f, O)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aB != 0 {
		O = aB
		goto t
	}
	P = L
d:
	return P
a:
	return 0
m:
	aW = *I(p.Add(a, base.MemoryEA32(m, u(l2), 44, 48)))
	aX = *I(p.Add(a, base.MemoryEA32(m, u(aW), 48, 52)))
	bC = *J(p.Add(a, base.MemoryEA32(m, u(aX), 48, 56)))
	t = ab
	R = bC
	goto e
u:
	g = A
	goto g
h:
	af = *I(p.Add(a, base.MemoryEA32(m, u(o), 8, 12)))
	Fn59057(m, e, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if af != 0 {
		o = af
		goto o
	}
	goto u
p:
	ah = *I(p.Add(a, base.MemoryEA32(m, u(l0), 384, 388)))
	if ah != 0 {
		goto v
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA32(m, u(ai), 20, 24)))
	aj = *I(p.Add(a, base.MemoryEA32(m, u(C), 40, 44)))
	bG = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(aj)+1152) <= v(bG) {
		D = C
		E = aj
		goto w
	}
	ak = Fn59052(m, ai, 1152)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA32(m, u(ak), 40, 44)))
	D = ak
	E = bb
w:
	c = D + E
	*I(p.Add(a, v(u(l0))+380)) = c
	*I(p.Add(a, base.MemoryEA32(m, u(D), 40, 44))) = E + 1152
	l = 0
	al = c + 16
	q = 0
	*J(p.Add(a, base.MemoryEA32(m, u(al), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA32(m, u(c+8), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c), 548, 552))) = l
	*J(p.Add(a, v(u(c))+540)) = q
	*J(p.Add(a, u(c))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = l
	am = c + 28
	*I(p.Add(a, u(al))) = am
	*I(p.Add(a, v(u(c))+12)) = am
	bc = 20
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	an = 1
	be = bd + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(be))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 552, 560))) = q
	ao = c + 560
	*J(p.Add(a, base.MemoryEA32(m, u(ao), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1092, 1096))) = l
	*J(p.Add(a, v(u(c))+1084)) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+568), 0, 4))) = l
	ap = c + 572
	*I(p.Add(a, v(u(c))+556)) = ap
	*I(p.Add(a, u(ao))) = ap
	bf = 564
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	bh = bg + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(bh))
	*H(p.Add(a, base.MemoryEA32(m, u(c), 1144, 1146))) = h(l)
	*I(p.Add(a, v(u(c))+1100)) = l
	*B(p.Add(a, v(u(c))+1098)) = b(l)
	*I(p.Add(a, v(u(c))+1112)) = l
	aq = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA32(m, u(aq), 20, 24)))
	ar = *I(p.Add(a, base.MemoryEA32(m, u(F), 40, 44)))
	bH = j(*U(p.Add(a, v(u(F))+28)))
	if v(base.I64_extend_i32_u(ar)+1152) <= v(bH) {
		G = F
		K = ar
		goto x
	}
	as = Fn59052(m, aq, 1152)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA32(m, u(as), 40, 44)))
	G = as
	K = bj
x:
	d = G + K
	*I(p.Add(a, v(u(l0))+384)) = d
	*I(p.Add(a, base.MemoryEA32(m, u(G), 40, 44))) = K + 1152
	n = 0
	at = d + 16
	r = 0
	*J(p.Add(a, base.MemoryEA32(m, u(at), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA32(m, u(d+8), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d), 548, 552))) = n
	*J(p.Add(a, v(u(d))+540)) = r
	*J(p.Add(a, u(d))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d+24), 0, 4))) = n
	au = d + 28
	*I(p.Add(a, u(at))) = au
	*I(p.Add(a, v(u(d))+12)) = au
	bk = 20
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4)))))
	av = 1
	bm = bl + av
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), u(bm))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 552, 560))) = r
	aw = d + 560
	*J(p.Add(a, base.MemoryEA32(m, u(aw), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d), 1092, 1096))) = n
	*J(p.Add(a, v(u(d))+1084)) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d+568), 0, 4))) = n
	ax = d + 572
	*I(p.Add(a, v(u(d))+556)) = ax
	*I(p.Add(a, u(aw))) = ax
	bn = 564
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(564), 4)))))
	bp = bo + av
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(564), 4))), u(bp))
	*H(p.Add(a, base.MemoryEA32(m, u(d), 1144, 1146))) = h(n)
	*I(p.Add(a, v(u(d))+1100)) = n
	*B(p.Add(a, v(u(d))+1098)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = n
	bq = *I(p.Add(a, v(u(l0))+384))
	br = 1
	*B(p.Add(a, base.MemoryEA32(m, u(bq), 1145, 1146))) = b(br)
	goto b
v:
	bs = 1
	*B(p.Add(a, base.MemoryEA32(m, u(ah), 1145, 1146))) = b(bs)
	goto b
}
func Fn58111(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, c, aD, n, aE, aF, aG, o, q, aH, r, L, f, g, N i
	var O, s, t, P, aI, Q, aJ, aK, R, h, aL, aM, S, w i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, x, V, aW, W, X, Y j
	var y, aX, Z, aa, ab, ac, z, aY, ad, ae, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, af, ag, A, a8, ah, ai, C, a9, D, ba, bb, E, bc j
	var aj, ak, al, F, bd, am, an, ao, ap, G, be, aq, ar, d, H, as j
	var e, at, au, l, av, aw, ax, ay, az, K, bf, aA, aB j
	_, _ = aD, aH
	aC = m.G0
	b = aC - 48
	m.G0 = b
	c = Fn9478(m, l0)
	a = m.M
	if u(c) < 15 {
		goto e
	}
	aD = 0
	aN = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aP = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aQ = *J(p.Add(a, k[90]))
	aR = *J(p.Add(a, k[91]))
	aS = *J(p.Add(a, k[92]))
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aU = *J(p.Add(a, k[93]))
	aV = *J(p.Add(a, k[94]))
	T = 0
	x = T
	n = 14870720
	V = T
f:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(aN^aO^aP^aQ^aR^aS^aT^aU^aV)>>(uint(x)%64)))&255<<6)), 0, 8)))
	W = aW ^ V
	X = x + 8
	if X != 64 {
		x = X
		n = n + 8
		V = W
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, l0+8, c+-8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = 0
	y = 0
	o = 14870720
g:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(W)>>(uint(y)%64)))&255<<6)), 0, 8)))
	Z = aX ^ Y
	aa = y + 8
	if aa != 64 {
		Y = Z
		y = aa
		o = o + 8
		goto g
	}
	ab = 0
	ac = ab
	q = 14870720
	z = ab
h:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(Z^base.I64_extend_i32_u(aF))>>(uint(z)%64)))&255<<6)), 0, 8)))
	ad = aY ^ ac
	ae = z + 8
	if ae != 64 {
		ac = ad
		q = q + 8
		z = ae
		goto h
	}
	d = ad
b:
	P = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	Fn52871(m, b+24, Q+16, b+47)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	as = 0
	e = 32
	at = j(v(d) >> (uint(e) % 64))
	au = j(v(H) >> (uint(e) % 64))
	l = 4294967295
	av = d & l
	aw = H & l
	ax = av * aw
	ay = j(v(ax)>>(uint(e)%64)) + av*au
	az = ay&l + at*aw
	*J(p.Add(a, v(u(b))+8)) = as*H + as*d + at*au + j(v(ay)>>(uint(e)%64)) + j(v(az)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = az<<(uint(e)%64) | ax&l
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+24))
	bf = *J(p.Add(a, v(u(b))+8))
	aA = d - K*bf
	if v(aA) < v(K) {
		goto i
	}
	aB = K
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aK+base.I32_wrap_i64(aA-aB)<<2)), 0, 4)))
	if R == 0 {
		w = P
		goto c
	}
	h = R
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aM = Fn9471(m, aL, l0)
	a = m.M
	if aM != 0 {
		goto l
	}
	w = h
c:
	m.G0 = b + 48
	return w
e:
	if 8 <= u(c) {
		goto m
	}
	C = -6002749292947317447
	f = 0
n:
	if c&7 == 0 {
		d = C
		goto b
	}
	if c&4 != 0 {
		goto o
	}
	g = f
	D = 0
p:
	if c&2 == 0 {
		O = g
		E = D
		goto q
	}
	N = l0 + g
	ba = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bb = j(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = g + 2
	E = ba<<8 | bb<<16 | D
q:
	if c&1 == 0 {
		aj = E
		goto r
	}
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 1))))
	aj = E | bc
r:
	ak = 0
	al = ak
	s = 14870720
	F = ak
s:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(C)>>(uint(F)%64)))&255<<6)), 0, 8)))
	am = bd ^ al
	an = F + 8
	if an != 64 {
		al = am
		s = s + 8
		F = an
		goto s
	}
	ao = 0
	ap = ao
	t = 14870720
	G = ao
t:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(am^aj)>>(uint(G)%64)))&255<<6)), 0, 8)))
	aq = be ^ ap
	ar = G + 8
	if ar != 64 {
		ap = aq
		t = t + 8
		G = ar
		goto t
	}
	d = aq
	goto b
a:
	return 0
m:
	aH = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	a2 = *J(p.Add(a, k[90]))
	a3 = *J(p.Add(a, k[91]))
	a4 = *J(p.Add(a, k[92]))
	a5 = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	a6 = *J(p.Add(a, k[93]))
	a7 = *J(p.Add(a, k[94]))
	af = 0
	ag = af
	r = 14870720
	A = af
u:
	L = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(aZ^a0^a1^a2^a3^a4^a5^a6^a7)>>(uint(A)%64)))&255<<6)), 0, 8)))
	ah = a8 ^ ag
	ai = A + 8
	if ai != 64 {
		ag = ah
		r = r + L
		A = ai
		goto u
	}
	C = ah
	f = L
	goto n
o:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))))
	g = f | 4
	D = a9 << 24
	goto p
i:
	aB = 0
	goto j
d:
	w = P
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if S != 0 {
		h = S
		goto k
	}
	goto d
	goto d
}
func Fn58253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ar, c, Q, R, w, as, at, au, S, T, av, aw, ax, ay, az i
	var e, aA, W, aB, aC, aD, r, aE, d, x, n, X, Y, aF, aG, aH i
	var Z, aa, aI, aJ, aK, aL, aM, ab, ac, aN, aO, aP, ad, y, aQ, z i
	var aR, ae, aS, af, aT, ag, aU, A, aV, s, C, aW, aX, ah, ai, aY i
	var D, E, aZ, a0, aj, a1, ak, a2, al, F, a3, G, l, K, a4, a5 i
	var L, a6, a7, a8, a9, ba, o, t, am, bb, N, an, bc, bd, be, bf i
	var bg, bh, bi, O, bj, bk i
	var q, ao, bl, P, bm, bn, g, bo, bp, bq, ap, br, bs, aq, bt, bu j
	var bv, bw, bx, by, bz j
	_, _, _, _, _, _, _ = as, av, aF, aI, a7, bh, bj
	f = 0
	q = 0
	ar = m.G0
	c = ar - 1584
	m.G0 = c
	Q = c + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+464)), 0, 4))) = f
	R = c + 468
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 988, 4))) = f
	*J(p.Add(a, v(u(c))+980)) = q
	*I(p.Add(a, v(u(c))+452)) = R
	w = 1
	as = 460
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(460), 4)))))
	au = at + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(460), 4))), u(au))
	S = c + 1000
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1008)), 0, 4))) = f
	T = c + 1012
	*I(p.Add(a, u(S))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 992, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1532, 4))) = f
	*J(p.Add(a, v(u(c))+1524)) = q
	*I(p.Add(a, v(u(c))+996)) = T
	av = 1004
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1004), 4)))))
	ax = aw + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1004), 4))), u(ax))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1540, 4))) = f
	*B(p.Add(a, v(u(c))+1538)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1552, 4))) = f
	*I(p.Add(a, v(u(c))+444)) = f
	*I(p.Add(a, v(u(c))+32)) = 100
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 100, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	W = Fn53429(m, ay, aA, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if W == 0 {
		O = w
		goto d
	}
	Fn53430(m, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aD != 0 {
		goto e
	}
	r = *I(p.Add(a, k[116]))
	ao = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(64), 8)))))
	if -1 < ao {
		P = ao
		goto j
	}
	bl = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(72), 8)))))
	P = bl
j:
	bm = base.I64_div_u_s(P, j(496))
	bn = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(2752), 8)))))
	if v(P+bm<<4+12) <= v(bn) {
		goto e
	}
	Fn57126(m, r)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	d = c + 448
	x = 1
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	X = c + 1000
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = g
	Y = c + 1012
	*I(p.Add(a, v(u(d))+548)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1008)), 0, 4))) = n
	*I(p.Add(a, u(X))) = Y
	aF = 556
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aH = aG + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aH))
	*J(p.Add(a, u(d))) = g
	Z = c + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+464)), 0, 4))) = n
	aa = c + 468
	*I(p.Add(a, v(u(d))+4)) = aa
	*I(p.Add(a, u(Z))) = aa
	aI = 12
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aK = aJ + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aK))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aL = Fn58250(m, l1, l0, c+448)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ab = 1
	if aL == 0 {
		o = ab
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = 182
	*I(p.Add(a, v(u(c))+24)) = 515677
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	bo = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = bo
	aN = Fn59087(m, ac, e, c+32, -1, c+8, c+444)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bp = *J(p.Add(a, v(u(l0))+40))
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 34, 2))))
	ad = aP & 4095
	if ad != 0 {
		G = ad
		goto f
	}
	y = *I(p.Add(a, v(u(e))+20))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 49, 1))))
	if aQ&128 != 0 {
		goto k
	}
	z = -3
l:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	ae = i(u(aR)>>10) & 1023
	aS = i(*B(p.Add(a, v(u(e))+32)))
	if aS&64 == 0 {
		goto m
	}
	af = -1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	ag = aT & 1023
	if ag == 0 {
		D = af
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 64, 4)))
	A = 24
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	s = aV
	C = 0
n:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 2))))
	if aW&4095 != 0 {
		goto g
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aX != aU+z*A+ae*A+A {
		goto g
	}
	E = C
o:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if aZ&4 == 0 {
		F = E
		goto p
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	aj = a0 + E*12
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 4)))
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 2))))
	if a2&4095 != 0 {
		goto q
	}
	al = ak & 32767
r:
	F = al
p:
	if F != 0 {
		goto s
	}
	G = 0
f:
	l = ac + G
	bq = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 10, 1))))
	ap = 16
	br = j(*B(p.Add(a, v(u(l))+9)))
	bs = j(*B(p.Add(a, v(u(l))+7)))
	aq = 8
	bt = j(*B(p.Add(a, v(u(l))+6)))
	bu = j(*B(p.Add(a, v(u(l))+8)))
	bv = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	bw = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bp != bq<<(uint(ap)%64)|br<<24|(bs<<(uint(aq)%64)|bt<<(uint(ap)%64)|bu)<<32|bv<<(uint(aq)%64)|bw {
		o = ab
		goto b
	}
	K = l0 + 112
	if l1 != 2 {
		goto t
	}
	a4 = Fn54389(m, K, c+448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
b:
	t = *I(p.Add(a, v(u(c))+444))
	if t == 0 {
		goto h
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Fn59059(m, t)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if am == 0 {
		goto h
	}
	N = am
u:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn59057(m, t, N)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if an != 0 {
		N = an
		goto u
	}
h:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if bd != 1 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 8
	Fn57561(m, c+448)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 1
	O = o
d:
	bj = Fn53157(m, c+448)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto i
	}
	m.G0 = c + 1584
	return O
a:
	bg = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn53157(m, c+448)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto i
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
i:
	return 0
k:
	z = -2
	goto l
c:
	E = D
	goto o
m:
	ai = 0
	aY = Fn54283(m, e, ae+1+z, ai, ai)
	a = m.M
	D = aY
	goto c
g:
	ah = C + 1
	if ag != ah {
		s = s + 12
		C = ah
		goto n
	}
	D = af
	goto c
q:
	al = i(u(ak) >> 16)
	goto r
s:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aN+F<<2)), 8, 4)))
	G = a3 & 268435455
	goto f
t:
	L = 0
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8)))
	by = *J(p.Add(a, v(u(l0))+48))
	a6 = *I(p.Add(a, v(u(l0))+56))
	a7 = Fn54390(m, c+20, L, K, L, L, bx, by, a6, c+448, K, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+20))
	switch a9 + -10 {
	case 0:
		o = 1
		goto b
	default:
	case 4:
		goto w
	}
	Fn58989(m, 0, 515677, 218)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	o = 0
	goto b
v:
	Fn57561(m, c+448)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = o
	goto d
}
func Fn58974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var r, aS, c, X, Y, aT, aU, Z, aV, aa, ab, aW, aX, aY, ac, e i
	var N, x, ad, ae, aZ, a0, a1, af, ag, a2, a3, a4, D, a5, ah, a6 i
	var a7, a8, A, a9, ai, ba, O, aj, bb, bc, bd, be, C, E, ak, al i
	var am, F, bf, P, bg, Q, bh, an, ao, ap, aq, ar, as, at, au, av i
	var aw, bi, bj, R, bk, ax, d, f, bl, bm, bn, bo, bp, bq, G, ay i
	var az, aA, br, bs, bt, bu, bv, bw, k, aB, l, s, g, n, y, bx i
	var by, bz, bA, bB, bC, K, aC, aD, aE, bD, bE, bF, bG, bH, bI, o i
	var bJ, aF, T, bK, bL, W, aG, L, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var t, q, bV, bW, bX, bY, bZ, z, b0, b1, b2, b3, b4, b5, b6, b7 j
	var b8, b9, ca, cb, cc, cd, ce, cf, aQ, w, aR, cg, ch j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aT, aW, aZ, a2, bf, bN, bR, bT, bV, bW, bX, bY, bZ
	r = 0
	aS = m.G0
	c = aS - 1168
	m.G0 = c
	X = c + 24
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = r
	Y = c + 36
	*I(p.Add(a, u(X))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = r
	*J(p.Add(a, v(u(c))+548)) = t
	*I(p.Add(a, v(u(c))+20)) = Y
	aT = 28
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	Z = 1
	aV = aU + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(aV))
	aa = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = r
	ab = c + 580
	*I(p.Add(a, u(aa))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = r
	*J(p.Add(a, v(u(c))+1092)) = t
	*I(p.Add(a, v(u(c))+564)) = ab
	aW = 572
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	aY = aX + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(aY))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = r
	*B(p.Add(a, v(u(c))+1106)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = r
	if l3 == t {
		goto f
	}
	ac = l0 + 44
j:
	e = c + 16
	N = 1
	x = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = q
	ad = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(e))+1084)) = x
	*J(p.Add(a, v(u(e))+1076)) = q
	ae = c + 580
	*I(p.Add(a, v(u(e))+548)) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = x
	*I(p.Add(a, u(ad))) = ae
	aZ = 556
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	a1 = a0 + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(a1))
	*J(p.Add(a, u(e))) = q
	af = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = q
	*I(p.Add(a, v(u(e))+540)) = x
	*J(p.Add(a, v(u(e))+532)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = x
	ag = c + 36
	*I(p.Add(a, v(u(e))+4)) = ag
	*I(p.Add(a, u(af))) = ag
	a2 = 12
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	a4 = a3 + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(a4))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = q
	*H(p.Add(a, v(u(e))+1088)) = h(x)
	*B(p.Add(a, v(u(e))+1090)) = b(x)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(D+51200015) < 399999 {
		goto k
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if D != a5 {
		O = D
		goto g
	}
k:
	ah = *I(p.Add(a, v(u(c))+1116))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah<<2)), 14862258, 1))))
	if a6 != 1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+1116)) = 2
l:
	if ah != 2 {
		O = D
		goto g
	}
	a7 = i(*B(p.Add(a, v(u(c))+1106)))
	if a7 != 1 {
		goto m
	}
	a8 = *I(p.Add(a, v(u(c))+1108))
	A = a8<<6&8128 + 18416584
	a9 = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch a9 + -1 {
	case 0, 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	bV = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
e:
	ai = 0
	*I(p.Add(a, v(u(c))+1108)) = ai
	*B(p.Add(a, v(u(c))+1106)) = b(ai)
m:
	*I(p.Add(a, v(u(c))+1116)) = 2
	ba = *I(p.Add(a, v(u(l0))+36))
	O = ba
g:
	aj = Fn58954(m, 0, O, ac, l1, l2, 2, c+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aj != 0 {
		goto r
	}
	Fn57561(m, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	bT = Fn53157(m, c+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto h
	}
	m.G0 = c + 1168
	return
a:
	bQ = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = Fn53157(m, c+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto h
	}
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
h:
	return
q:
	bZ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto e
p:
	bY = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto e
o:
	bX = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto e
n:
	bW = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto e
r:
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	C = (bd - be) & aj
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ak = 24
	al = 65280
	am = 8
	F = E<<(uint(ak)%32) | E&al<<(uint(am)%32) | (i(u(E)>>(uint(am)%32))&al | i(u(E)>>(uint(ak)%32)))
	bf = base.B2i32(l1 != F)
	if l1 != F {
		aq = 56
		goto s
	}
	P = C + l2
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 18, 1))))
	Q = 8
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 19, 1))))
	an = bg<<(uint(Q)%32) | bh
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 30, 2))))
	ap = ao<<(uint(Q)%32) | i(u(ao)>>(uint(Q)%32))
	if ap&65535 != 0 {
		at = an
		au = ap
		goto t
	}
	aq = an
s:
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 2))))
	as = 8
	at = aq
	au = ar<<(uint(as)%32) | i(u(ar)>>(uint(as)%32))
t:
	av = au & 65535
	if at == av {
		R = 0
		goto u
	}
	aw = C + av
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+-2)), 0, 1))))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+-1)), 0, 1))))
	R = C + bi<<8 + bj
u:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 2, 1))))
	if bk&64 != 0 {
		goto v
	}
	ax = 3
w:
	d = R + ax
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if f == 255 {
		goto x
	}
	if -1 < base.I32_extend8_s(f) {
		k = f
		goto b
	}
	if 191 < u(f) {
		goto y
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	k = f<<8&16128 | bl
b:
	aR = base.I64_extend_i32_u(k)
z:
	if v(aR) < v(l3) {
		goto A
	}
	Fn57561(m, c+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto f
A:
	aF = *I(p.Add(a, v(u(l0))+36))
	if l1 != F {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = l1
	*I(p.Add(a, v(u(c))+1152)) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 127
	*I(p.Add(a, v(u(c))+1160)) = 501171
	cg = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = cg
	T = 0
	bK = Fn53750(m, c+1152, ac, 2, T, T, c+8, c+16, T)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 184, 4)))
	aG = W + l2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	aH = 24
	aI = 65280
	aJ = 8
	if l1 != L<<(uint(aH)%32)|L&aI<<(uint(aJ)%32)|(i(u(L)>>(uint(aJ)%32))&aI|i(u(L)>>(uint(aH)%32))) {
		goto C
	}
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 30, 2))))
	aL = 8
	aM = aK<<(uint(aL)%32) | i(u(aK)>>(uint(aL)%32))
	if aM&65535 != 0 {
		aP = aM
		goto D
	}
C:
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 42, 2))))
	aO = 8
	aP = aN<<(uint(aO)%32) | i(u(aN)>>(uint(aO)%32))
D:
	Fn57541(m, aG+18, aP&65535, 2, c+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	Fn57561(m, c+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
x:
	aB = 1
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	z = base.I64_extend_i32_u(l) & 255
	if 0 <= l {
		s = aB
		w = z
		goto d
	}
	if 4294967231 < u(l) {
		goto E
	}
	b0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	s = 2
	w = z<<8&16128 | b0
d:
	g = d + aB + s
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = n & 255
	if -1 < n {
		o = y
		goto c
	}
	if 4294967231 < u(n) {
		goto F
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	o = y<<8&16128 | bx
c:
	aR = w<<32 | base.I64_extend_i32_u(o)
	goto z
v:
	ax = 4
	goto w
y:
	if !(223 < u(f)) {
		bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		k = bm<<8 | f<<16&2031616 | bn
		goto b
	}
	if !(239 < u(f)) {
		bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		k = bo<<16 | f<<24&251658240 | bp<<8 | bq
		goto b
	}
	if !(247 < u(f)) {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		ay = 24
		az = 65280
		aA = 8
		k = G<<(uint(ay)%32) | G&az<<(uint(aA)%32) | (i(u(G)>>(uint(aA)%32))&az | i(u(G)>>(uint(ay)%32)))
		goto b
	}
	if !(251 < u(f)) {
		br = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		k = f<<8 | br | -1024
		goto b
	}
	if f != 254 {
		bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		k = f<<16 | bs<<8 | bt | -131072
		goto b
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	k = bu<<16 | bv<<8 | bw | -16777216
	goto b
E:
	if !(4294967263 < u(l)) {
		b1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		b2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		s = 3
		w = b1<<8 | z<<16&2031616 | b2
		goto d
	}
	if 4294967279 < u(l) {
		goto G
	}
	b3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	b4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	b5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	aQ = b3<<16 | z<<24&251658240 | b4<<8 | b5
H:
	s = 4
	w = aQ
	goto d
G:
	if !(4294967287 < u(l)) {
		b6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		b7 = j(*B(p.Add(a, v(u(d))+2)))
		b8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
		b9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
		s = 5
		w = b6<<16 | b7<<24 | b8<<8 | b9
		goto d
	}
	if !(4294967291 < u(l)) {
		ca = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		s = 2
		w = z<<8 | ca | 4294966272
		goto d
	}
	if !(4294967293 < u(l)) {
		cb = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		cc = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		s = 3
		w = z<<16 | cb<<8 | cc | 4294836224
		goto d
	}
	cd = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	ce = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	cf = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	aQ = cd<<16 | ce<<8 | cf | 4278190080
	goto H
F:
	if !(4294967263 < u(n)) {
		by = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		o = by<<8 | y<<16&2031616 | bz
		goto c
	}
	if !(4294967279 < u(n)) {
		bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
		o = bA<<16 | y<<24&251658240 | bB<<8 | bC
		goto c
	}
	if !(4294967287 < u(n)) {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 4)))
		aC = 24
		aD = 65280
		aE = 8
		o = K<<(uint(aC)%32) | K&aD<<(uint(aE)%32) | (i(u(K)>>(uint(aE)%32))&aD | i(u(K)>>(uint(aC)%32)))
		goto c
	}
	if !(4294967291 < u(n)) {
		bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		o = y<<8 | bD | -1024
		goto c
	}
	if !(4294967293 < u(n)) {
		bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		o = y<<16 | bE<<8 | bF | -131072
		goto c
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	o = bG<<16 | bH<<8 | bI | -16777216
	goto c
B:
	bN = Fn58970(m, l0, 1, aF, l1, F, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn59599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, C, c, f, g, r, s, h, t, n, D, w, k, E, F, G i
	var H, K, L, N, O, P, Q, o, R, x, S, T, U, V, W, X i
	var Y, Z, y, aa, z, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var d, l, A, q, aC, aD, aE, aF j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, K, U, W, Y, ac, ae, ag, ai, ak, am, ap, as, au, aw, ay
	_ = aA
	e = 0
	C = m.G0
	c = C - 224
	m.G0 = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = d
	*B(p.Add(a, v(u(l0))+24)) = b(e)
	l = 4294967321
	*J(p.Add(a, v(u(l0))+16)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+168)) = l
	*I(p.Add(a, u(l0))) = 11256320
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
	*J(p.Add(a, v(u(l0))+320)) = l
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+492)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+500)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+508)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4))) = l1
	*I(p.Add(a, v(u(l0))+512)) = r
	s = l0 + 460
	h = l0 + 308
	t = l0 + 156
	n = Fn59580(m, c+8, 11256348)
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
	k = Fn60311(m, c+72, n, l2)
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
	m.T0[P].(func(*base.Module, i, i))(m, l0, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	o = Fn59595(m, c+8, 11256404)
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
	y = Fn60239(m, t, k, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 1114112
	*J(p.Add(a, v(u(c))+8)) = 16239271349952
	z = 2
	Fn60279(m, y, c+8, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn60234(m, h, 3713, 3758)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn60234(m, h, 3804, 3805)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn60234(m, h, 3776, 3780)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn60287(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn60287(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn60287(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aA = Fn60245(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	m.G0 = c + 224
	return l0
b:
	ar = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn60245(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = Fn60245(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = Fn60245(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256124
	ay = Fn60245(m, l0+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
c:
	return 0
d:
	F = i(m.ExcTag)
	aC = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
a:
	ao = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn60245(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto b
f:
	T = i(m.ExcTag)
	aD = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
}
func Fn60309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, K, ah, L, ai, N, aT, aj, O, ak, P, al, Q, aU, am, R i
	var an, T, U, V, j, ao, W, ap, X, aq, aV, ar, Y, aW, aX, as i
	var aY, at, d, e, au, av, f, k, s, z, l, aw, aZ, Z, n, ax i
	var a0, aa, b, g, ay, ab, a1, t, a2, az, a3, ac, aA, w, aB, aC i
	var o, h, ad, a4, a5, aD, A, aE, aF, ae, a6, C, D, aG, E, aH i
	var a7, aI, a8, aJ, aK, x, af, a9, ba, aL, F, aM, aN, ag, bb, G i
	var H, aO, J, aP, aQ, bc, aR, bd, q, y, r, aS i
	_, _ = a6, bb
	c = l1 + l2
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if K < 0 {
		U = l1
		V = l2
		goto l
	}
	ah = l0 + 4
	if l3 == 0 {
		goto m
	}
	L = l1
	ai = K
	N = l2 + -1
n:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+ai&255)), 0, 1))))
	if aT == 0 {
		aS = L
		goto i
	}
	if N == 0 {
		r = c
		goto b
	}
	aj = -1
	O = L + 1
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aj < ak {
		L = O
		ai = ak
		N = N + aj
		goto n
	}
	T = O
o:
	U = T
	V = c - T
l:
	j = base.B2i32(l3 != 0)
	ao = -1
	W = c + ao
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if ao < ap {
		goto c
	}
	if 4294967231 < u(ap) {
		goto p
	}
	if V < 2 {
		goto c
	}
	X = c + -2
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if u(aq) < 224 {
		goto q
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 1))))
	if aV == j {
		goto r
	}
	ar = X
s:
	d = ar
	e = X
f:
	if u(e) <= u(U) {
		r = d
		goto b
	}
	au = l0 + 4
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 1))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	k = *I(p.Add(a, v(u(l0))+840))
	s = U
t:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if 0 <= z {
		goto u
	}
	b = s
	g = z
j:
	ay = g & 255
	ab = b + 1
	if u(g) < 4294967264 {
		goto v
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	t = a1 ^ 128
	if 4294967279 < u(g) {
		goto w
	}
	if 63 < u(t) {
		goto a
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	az = a2 ^ 128
	if 63 < u(az) {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+520+t<<2)), 0, 4)))
	ac = g & 15
	aA = i(u(a3)>>(uint(ac)%32)) & 65537
	if 1 < u(aA) {
		goto x
	}
	if aA == j {
		goto k
	}
	q = b
d:
	return q
i:
	return aS
b:
	return r
m:
	P = l1
	al = K
	Q = l2 + -1
y:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+al&255)), 0, 1))))
	if aU != 0 {
		aS = P
		goto i
	}
	if Q == 0 {
		r = c
		goto b
	}
	am = -1
	R = P + 1
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if am < an {
		P = R
		al = an
		Q = Q + am
		goto y
	}
	T = R
	goto o
c:
	d = c
	e = c
	goto f
p:
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 1))))
	if aY == j {
		goto z
	}
	at = W
A:
	d = at
	e = W
	goto f
q:
	if V == 2 {
		goto c
	}
	if -65 < base.I32_extend8_s(aq) {
		goto c
	}
	Y = c + -3
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if u(aW) < 240 {
		goto c
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 1))))
	if aX == j {
		goto B
	}
	as = Y
C:
	d = as
	e = Y
	goto f
r:
	ar = c
	goto s
B:
	as = c
	goto C
z:
	at = c
	goto A
D:
	r = d
	goto b
e:
	if u(y) < u(e) {
		s = y
		goto t
	}
	goto D
E:
	q = l + -1
	goto d
F:
	return n + -1
u:
	if l3 != 0 {
		goto G
	}
	l = s + 1
	aw = z
H:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+aw&255)), 0, 1))))
	if aZ != 0 {
		goto E
	}
	if l == e {
		r = d
		goto b
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if -1 < Z {
		l = l + 1
		aw = Z
		goto H
	}
	b = l + 0
	g = Z
	goto j
G:
	n = s + 1
	ax = z
I:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+ax&255)), 0, 1))))
	if a0 == 0 {
		goto F
	}
	if n == e {
		r = d
		goto b
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if -1 < aa {
		n = n + 1
		ax = aa
		goto I
	}
	b = n + 0
	g = aa
	goto j
a:
	if av == j {
		y = ab
		goto e
	}
	q = b
	goto d
v:
	if u(g) < 4294967232 {
		goto a
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	aR = (bc ^ -128) & 255
	if 63 < u(aR) {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+264+aR<<2)), 0, 4)))
	if (base.B2i32(l3 != 0)^i(u(bd)>>(uint(ay)%32)))&1 != 0 {
		q = b
		goto d
	}
	y = b + 2
	goto e
w:
	if 63 < u(t) {
		goto a
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aI = a7 ^ 128
	if 63 < u(aI) {
		goto a
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aJ = (a8 ^ -128) & 255
	if 63 < u(aJ) {
		goto a
	}
	aK = ay<<18 + t<<12
	if 1048575 < u(aK+-62980096) {
		aQ = av
		goto J
	}
	x = aI<<6 | aJ | (aK + -62914560)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af+k<<2)), 0, 4)))
	if a9 <= x {
		goto K
	}
	aP = k
L:
	aQ = aP & 1
J:
	if aQ != j {
		q = b
		goto d
	}
	y = b + 4
	goto e
k:
	y = b + 3
	goto e
x:
	w = t<<6 | ac<<12 | az
	aB = 2
	aC = l0 + 776 + ac<<(uint(aB)%32)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aC+4)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ad+o<<(uint(aB)%32))), 0, 4)))
	if a4 <= w {
		goto M
	}
	aH = o
N:
	if (base.B2i32(l3 != 0)^aH)&1 != 0 {
		q = b
		goto d
	}
	goto k
M:
	if h <= o {
		E = h
		goto g
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad+h<<2+-4)), 0, 4)))
	if a5 <= w {
		E = h
		goto g
	}
	aD = (h + o) >> 1
	if aD == o {
		E = h
		goto g
	}
	A = aD
	aE = o
	aF = h
O:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+A<<2)), 0, 4)))
	a6 = base.B2i32(w < ae)
	if w < ae {
		goto P
	}
	C = A
Q:
	if w < ae {
		goto R
	}
	D = aF
S:
	aG = (C + D) >> 1
	if C != aG {
		A = aG
		aE = C
		aF = D
		goto O
	}
	E = D
g:
	aH = E
	goto N
P:
	C = aE
	goto Q
R:
	D = A
	goto S
K:
	if f <= k {
		J = f
		goto h
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af+f<<2+-4)), 0, 4)))
	if ba <= x {
		J = f
		goto h
	}
	aL = (f + k) >> 1
	if aL == k {
		J = f
		goto h
	}
	F = aL
	aM = k
	aN = f
T:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+F<<2)), 0, 4)))
	bb = base.B2i32(x < ag)
	if x < ag {
		goto U
	}
	G = F
V:
	if x < ag {
		goto W
	}
	H = aN
X:
	aO = (G + H) >> 1
	if G != aO {
		F = aO
		aM = G
		aN = H
		goto T
	}
	J = H
h:
	aP = J
	goto L
U:
	G = aM
	goto V
W:
	H = F
	goto X
}
func Fn60826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aP, b, aQ, aR, aS, R, aT, z, aU, S, aV, aW, aX, A, aY, T i
	var n, aZ, V, a0, a1, a2, W, X, o, a3, a4, a5, Y, a6, a7, a8 i
	var a9, Z, ba, bb, bc, aa, ab, ac, bd, be, ad, ae, af, C, bf, bg i
	var bh, bi, ag, bj, bk, ah, ai, bl, bm, bn, bo, bp, D, E, bq, q i
	var br, bs, bt, bu, aj, F, ak, f, bv, r, bw, G, al, bx, K, am i
	var an, L, ao, by, s, t, N, ap, aq, d, w, bz, O, bA, ar, bB i
	var as, at, bC, au, g, av, bD, h, bE, bF, aw, bG, bH, ax, bI, bJ i
	var ay, az, bK, bL, aA, e, aB, k, aC, aD, bM, P, bN, aE, aF, bO i
	var aG, bP, bQ, aH, aI, c, Q, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2, b3, b4, b5, aJ, b6, aK, b7, aL, b8, b9, l, aM, x i
	var ca, cb, cc, cd, ce, aN, cf, aO, cg, ch, y i
	var ci j
	_, _, _, _, _, _, _, _, _ = aW, a1, a7, a8, bb, bT, bW, b0, b3
	aP = m.G0
	b = aP - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 332, 4)))
	if aS != 0 {
		goto n
	}
	R = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 332, 4)))
	if aT != 0 {
		goto h
	}
	z = R + 72
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aU&15 != 0 {
		goto o
	}
	S = 0
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(4), 4))), base.Ui32(S), base.Ui32(i(10))))
	if aV == S {
		goto h
	}
o:
	aW = Fn9547(m, z, 0)
	a = m.M
h:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if A != 0 {
		goto p
	}
	T = 0
q:
	n = Fn61086(m, l1, T, l2, l3|64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = n
	if n != 0 {
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 332, 4)))
	if a0 != 0 {
		goto s
	}
	a1 = Fn9550(m, V+72)
	a = m.M
s:
	a2 = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(a2+496)), 0, 4)))
	if W != 0 {
		goto t
	}
	X = -1
u:
	y = X
e:
	m.G0 = b + 16
	return y
f:
	af = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 332, 4)))
	if bf != 0 {
		goto i
	}
	bg = *I(p.Add(a, v(u(C))+328))
	bh = *I(p.Add(a, v(u(l0))+472))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 528, 4)))
	if base.B2i32(bg != 3) == base.B2i32(ag&4 == 0) {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 436, 4))) = ag
	bj = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+496)), 0, 4))) = 202
j:
	bR = *I(p.Add(a, u(l0)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 464, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
w:
	aO = *I(p.Add(a, v(u(b))+8))
	if aO == 0 {
		goto x
	}
	Fn9058(m, aO)
	a = m.M
x:
	cg = m.G1
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+496)), 0, 4)))
	y = ch
	goto e
n:
	ac = Fn61086(m, l1, 0, l2, l3|64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = ac
	if ac != 0 {
		goto f
	}
	be = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(be+496)), 0, 4)))
	if ad != 0 {
		goto y
	}
	ae = -1
z:
	y = ae
	goto e
p:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	T = aY
	goto q
b:
	return 0
r:
	if A != 0 {
		goto A
	}
	o = Fn9013(m, 8, 9685386)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if o == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11537788
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = a4
	a5 = *I(p.Add(a, v(u(l0))+460))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = o
A:
	Y = *I(p.Add(a, v(u(l0))+4))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 332, 4)))
	if a6 != 0 {
		goto f
	}
	a7 = Fn9550(m, Y+72)
	a = m.M
	goto f
t:
	X = W
	goto u
B:
	a8 = Fn61015(m, n, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 332, 4)))
	if ba != 0 {
		goto C
	}
	bb = Fn9550(m, Z+72)
	a = m.M
C:
	bc = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bc+496)), 0, 4)))
	if aa != 0 {
		goto D
	}
	ab = 128
E:
	y = ab
	goto e
D:
	ab = aa
	goto E
y:
	ae = ad
	goto z
i:
	if l3&6 == 0 {
		goto F
	}
	bV = *I(p.Add(a, v(u(l0))+472))
	bW = Fn61058(m, bV, 13, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
F:
	bY = *I(p.Add(a, u(l0)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 252, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i) i)(m, l0, 26)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if l3&1 != 0 {
		goto G
	}
	b2 = *I(p.Add(a, v(u(l0))+472))
	b3 = Fn61058(m, b2, 12, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
G:
	b5 = *I(p.Add(a, v(u(l0))+472))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 528, 1))))
	if b6&36 == 0 {
		goto H
	}
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8)))
	*J(p.Add(a, v(u(l0))+480)) = ci | 16777216
H:
	aK = *I(p.Add(a, v(u(l0))+8))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 372, 4)))
	if aL == 0 {
		goto I
	}
	b8 = *I(p.Add(a, v(u(aJ))+412))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 160, 4)))
	l = b9 + 28
	aM = aL
	x = b8 + 40
J:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-23)), 0, 1))))
	if ca&64 == 0 {
		goto K
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = cd
K:
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+-30)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ce
	aN = aM + -1
	if aN != 0 {
		l = l + 112
		aM = aN
		x = x + 68
		goto J
	}
I:
	cf = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cf+496)), 0, 4))) = 0
	goto w
v:
	bk = m.G1
	ah = bk + 496
	ai = Fn60818(m, af, b+12, b+8, b+4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = ai
	if ai != 0 {
		goto j
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bn = *I(p.Add(a, v(u(b))+8))
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 372, 4)))
	E = *I(p.Add(a, v(u(b))+4))
	bq = *I(p.Add(a, v(u(l0))+472))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 412, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 424, 4)))
	bt = *I(p.Add(a, v(u(q))+304))
	bu = *I(p.Add(a, v(u(q))+288))
	aj = 1
	if D != bt {
		c = aj
		goto c
	}
	if E == bu {
		goto L
	}
	c = aj
c:
	Q = c
k:
	if Q == 0 {
		goto i
	}
	*I(p.Add(a, u(ah))) = 126
	goto j
l:
	Q = 0
	goto k
a:
	Q = 1
	goto k
L:
	if D == 0 {
		goto m
	}
	F = 0
M:
	ak = F * 68
	f = br + ak
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	r = bm + ak
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	G = i(*H(p.Add(a, v(u(r))+6)))
	al = G & 128
	if al == 0 {
		goto N
	}
	bx = i(*B(p.Add(a, v(u(f))+6)))
	if bx&128 != 0 {
		goto g
	}
N:
	if al != 0 {
		goto a
	}
	K = i(*H(p.Add(a, v(u(f))+6)))
	if K&128 != 0 {
		goto a
	}
	if G&K&1024 != 0 {
		goto g
	}
	if (K|G)&1024 != 0 {
		goto a
	}
	am = i(*B(p.Add(a, v(u(r))+8)))
	an = i(*B(p.Add(a, v(u(f))+8)))
	if am == an {
		goto O
	}
	L = 1
	if am != L {
		c = L
		goto c
	}
	if an != 3 {
		c = L
		goto c
	}
O:
	ao = i(*H(p.Add(a, v(u(r))+4)))
	by = i(*H(p.Add(a, v(u(f))+4)))
	if ao != by {
		goto a
	}
	s = ao * 28
	t = bv
	N = bw
	ap = -28
P:
	aq = ap + 28
	if s == aq {
		goto g
	}
	d = N + s
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-14)), 0, 1))))
	if bz&32 == 0 {
		g = w
		goto d
	}
	O = t + s
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+-14)), 0, 1))))
	if bA&32 == 0 {
		g = w
		goto d
	}
	switch w + -17 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		g = w
	}
d:
	av = -10
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+av)), 0, 2))))
	h = t + s
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+av)), 0, 2))))
	if bD != bE {
		goto a
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-8)), 0, 1))))
	if g != bF {
		goto a
	}
	aw = -7
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+aw)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+aw)), 0, 1))))
	if bG != bH {
		goto a
	}
	ax = -12
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+ax)), 0, 2))))
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+ax)), 0, 2))))
	if bI != bJ {
		goto a
	}
	ay = -28
	az = -24
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(d+az)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(h+az)), 0, 4)))
	if bK == bL {
		t = t + ay
		N = N + ay
		ap = aq
		goto P
	}
	goto a
m:
	if E == 0 {
		goto l
	}
	e = bn
	aB = E
	k = bs
S:
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if aC != aD {
		goto T
	}
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 2))))
	aE = bM
U:
	aF = 1
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+2)), 0, 2))))
	if aE&65535 != bO {
		c = aF
		goto c
	}
	aG = 8
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+aG)), 0, 1))))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+aG)), 0, 1))))
	if bP != bQ {
		c = aF
		goto c
	}
	aH = 32
	aI = aB + -1
	if aI == 0 {
		goto l
	}
	e = e + aH
	aB = aI
	k = k + aH
	goto S
g:
	aA = F + 1
	if aA != D {
		F = aA
		goto M
	}
	goto m
R:
	at = 16
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+-8)), 0, 1))))
	if bC == at {
		goto V
	}
	au = 18
W:
	g = au
	goto d
Q:
	ar = 15
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+-8)), 0, 1))))
	if bB == ar {
		goto X
	}
	as = 17
Y:
	g = as
	goto d
X:
	as = ar
	goto Y
V:
	au = at
	goto W
T:
	if aC != 3 {
		goto a
	}
	P = 1
	if aD != 0 {
		c = P
		goto c
	}
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 2))))
	if bN&65535 != 1 {
		c = P
		goto c
	}
	aE = P
	goto U
}
func Fn61089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, f, g, h, k, l, n, q, r, s, t j
	var w, c, d, b, x, y, z, A, C, D, E, F, G, H, K, L i
	var N, O, P, Q, R, S, T, U, V, W i
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = 56
	f = 65280
	g = 40
	h = 16711680
	k = 24
	l = 4278190080
	n = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = o<<(uint(e)%64) | o&f<<(uint(g)%64) | (o&h<<(uint(k)%64) | o&l<<(uint(n)%64)) | (j(v(o)>>(uint(n)%64))&l | j(v(o)>>(uint(k)%64))&h | (j(v(o)>>(uint(g)%64))&f | j(v(o)>>(uint(e)%64))))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = q<<(uint(e)%64) | q&f<<(uint(g)%64) | (q&h<<(uint(k)%64) | q&l<<(uint(n)%64)) | (j(v(q)>>(uint(n)%64))&l | j(v(q)>>(uint(k)%64))&h | (j(v(q)>>(uint(g)%64))&f | j(v(q)>>(uint(e)%64))))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = r<<(uint(e)%64) | r&f<<(uint(g)%64) | (r&h<<(uint(k)%64) | r&l<<(uint(n)%64)) | (j(v(r)>>(uint(n)%64))&l | j(v(r)>>(uint(k)%64))&h | (j(v(r)>>(uint(g)%64))&f | j(v(r)>>(uint(e)%64))))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = s<<(uint(e)%64) | s&f<<(uint(g)%64) | (s&h<<(uint(k)%64) | s&l<<(uint(n)%64)) | (j(v(s)>>(uint(n)%64))&l | j(v(s)>>(uint(k)%64))&h | (j(v(s)>>(uint(g)%64))&f | j(v(s)>>(uint(e)%64))))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = t<<(uint(e)%64) | t&f<<(uint(g)%64) | (t&h<<(uint(k)%64) | t&l<<(uint(n)%64)) | (j(v(t)>>(uint(n)%64))&l | j(v(t)>>(uint(k)%64))&h | (j(v(t)>>(uint(g)%64))&f | j(v(t)>>(uint(e)%64))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = 24
	d = 65280
	b = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = w<<(uint(c)%32) | w&d<<(uint(b)%32) | (i(u(w)>>(uint(b)%32))&d | i(u(w)>>(uint(c)%32)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = x<<(uint(c)%32) | x&d<<(uint(b)%32) | (i(u(x)>>(uint(b)%32))&d | i(u(x)>>(uint(c)%32)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = y<<(uint(c)%32) | y&d<<(uint(b)%32) | (i(u(y)>>(uint(b)%32))&d | i(u(y)>>(uint(c)%32)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = z<<(uint(c)%32) | z&d<<(uint(b)%32) | (i(u(z)>>(uint(b)%32))&d | i(u(z)>>(uint(c)%32)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = A<<(uint(c)%32) | A&d<<(uint(b)%32) | (i(u(A)>>(uint(b)%32))&d | i(u(A)>>(uint(c)%32)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4))) = C<<(uint(c)%32) | C&d<<(uint(b)%32) | (i(u(C)>>(uint(b)%32))&d | i(u(C)>>(uint(c)%32)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = D<<(uint(c)%32) | D&d<<(uint(b)%32) | (i(u(D)>>(uint(b)%32))&d | i(u(D)>>(uint(c)%32)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4))) = E<<(uint(c)%32) | E&d<<(uint(b)%32) | (i(u(E)>>(uint(b)%32))&d | i(u(E)>>(uint(c)%32)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = F
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4))) = G
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 74, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = H
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 75, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4))) = K
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 77, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = L<<(uint(b)%32) | N
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 78, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	*I(p.Add(a, v(u(l1))+96)) = O<<(uint(b)%32) | P
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4))) = Q<<(uint(b)%32) | R
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4))) = S<<(uint(b)%32) | T
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 85, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = U<<(uint(b)%32) | V
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 86, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4))) = W
	return l0 + 100
}
func Fn61234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ad, b, G, t, ae, af, ag, ah, ai, aj, ak, H, al, c, K, am i
	var f, w, an, x, ao, ap, L, N, aq, d, O, P, y, Q, ar, z i
	var e, R, as, at, au, av, aw, ax, ay, az, S, aA, T, aB, A, aC i
	var q, B, aD, r, o, U, C, V, aE, aF, aG, n, g, aH, aI, aJ i
	var aK, aL, aM, W, aN, D, aO, aP, aQ, X, aR, E, aS, s, h, l i
	var Y i
	var Z, aa, aT, F, ab, ac j
	ad = m.G0
	b = ad - 32
	m.G0 = b
	G = 1
	t = (l7-l6)>>5 + G
	ae = base.I32_div_u_s(l1, t)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	if l3 != 0 {
		goto g
	}
	Z = 0
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 18508, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	c = *I(p.Add(a, v(u(l0))+924))
	K = Fn52206(m, t<<2+4, 16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = K
	if K == 0 {
		Y = G
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = al
	*I(p.Add(a, v(u(b))+8)) = 0
	*J(p.Add(a, v(u(b))+16)) = 4294967308
	*I(p.Add(a, v(u(b))+12)) = t
	*I(p.Add(a, v(u(b))+4)) = l0
	if u(l7) < u(l6) {
		ab = 0
		goto j
	}
	f = l6
	w = l4
	aa = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = w
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 4)))
	x = m.T0[an].(func(*base.Module, i, i, i) i)(m, l2, f, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if x == -1 {
		goto l
	}
	F = aT + aa
	Fn60934(m, b, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = f + 32
	if u(L) <= u(l7) {
		f = L
		w = w + x
		aa = F
		goto k
	}
	N = *I(p.Add(a, v(u(b))+8))
	if 1 < u(N) {
		goto m
	}
	ab = F
j:
	aq = *I(p.Add(a, u(b)))
	n = aq
	ac = ab
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = l1
	*I(p.Add(a, v(u(g))+8)) = l4
o:
	if l3 == 0 {
		goto p
	}
	aH = *I(p.Add(a, v(u(g))+12))
	aI = *I(p.Add(a, v(u(g))+24))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1048, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i, i) i)(m, l0, l3, aH, c, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		s = n
		goto c
	}
d:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 4)))
	E = m.T0[aR].(func(*base.Module, i, i, i) i)(m, l2, g, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if u(E+-1) < 4294967294 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8))) = ac
	if l3 == 0 {
		h = E
		l = n
		goto b
	}
	*J(p.Add(a, u(l5))) = Z
	h = E
	l = n
b:
	Fn9058(m, l)
	a = m.M
	Y = h
i:
	m.G0 = b + 32
	return Y
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aj = *I(p.Add(a, u(l3)))
	ak = *I(p.Add(a, v(u(l3))+28))
	Z = base.I64_extend_i32_s(ai + aj - ak)
	goto h
a:
	return 0
c:
	h = 1
	l = s
	goto b
l:
	aG = *I(p.Add(a, u(b)))
	h = -1
	l = aG
	goto b
m:
	d = *I(p.Add(a, u(b)))
	O = d + 4
	P = x
	y = N
q:
	Q = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 6288, 4)))
	if ar != 0 {
		h = Q
		l = d
		goto b
	}
	z = P
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if l3 == 0 {
		goto s
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1048, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i, i) i)(m, l0, l3, R, c, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		s = d
		goto c
	}
t:
	ay = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = ay + c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	S = az + -1
	*I(p.Add(a, v(u(e))+24)) = S
	if S != 0 {
		goto u
	}
	aA = *I(p.Add(a, v(u(l0))+1044))
	T = m.T0[aA].(func(*base.Module, i, i, i) i)(m, l2, e, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if T != 0 {
		V = T
		goto e
	}
	A = *I(p.Add(a, v(u(e))+8))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d+y<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = aC
	q = y + -1
	*I(p.Add(a, v(u(b))+8)) = q
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	Fn60935(m, b, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = O
v:
	if u(d+q<<2) < u(r) {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	if U+C*c != A {
		goto w
	}
	*I(p.Add(a, v(u(o))+28)) = C + B
f:
	if u(q) <= 1 {
		n = d
		ac = F
		goto n
	}
	P = 0
	y = q
	goto q
s:
	av = *I(p.Add(a, v(u(l0))+1036))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, l0, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		h = Q
		l = d
		goto b
	}
	goto t
e:
	Fn60935(m, b, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(H))+v(k[117])))
	if aF == 0 {
		z = V
		goto r
	}
	s = d
	goto c
u:
	if z != -1 {
		V = z
		goto e
	}
	h = -1
	l = d
	goto b
x:
	*I(p.Add(a, v(u(o))+8)) = A
	*I(p.Add(a, v(u(o))+28)) = C + B
	goto f
w:
	if A+B*c != U {
		r = r + 4
		goto v
	}
	goto x
p:
	aM = *I(p.Add(a, v(u(g))+24))
	W = aM * c
	if W == 0 {
		goto d
	}
	aN = *I(p.Add(a, v(u(g))+12))
	D = 0
y:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i) i)(m, l0, aN+D)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		s = n
		goto c
	}
	X = D + c
	if W != X {
		D = X
		goto y
	}
	goto d
	goto d
}
func Fn61253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, q, O, P, aE, Q, r, R, aF, s, S, aG, aH, aI, T i
	var U, aJ, aK, aL, V, aM, aN, W, aO, aP, X, Y, t, Z, aa, w i
	var ab, ac, x, j, ad, ae, l, af, aQ, aR, ag, ah, aS, aT, aU, y i
	var ai, z, aj, ak, A, al, am, C, an, ao, ap, aq, aV, aW, aX, ar i
	var aY, aZ, D, as, E, at, au, F, av, aw, G, ax, ay, az, aA, a0 i
	var a1, f, h, n, g, H, a2, a3, aB, a4, a5, a6, a7, K, aC, a8 i
	var L, a9, ba, bb, d, bc, N, bd, be, bf, e, bg, bh, bi, o i
	_ = aO
	aD = m.G0
	c = aD - 704
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = 47
	P = Fn9470(m, l1, O)
	a = m.M
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aE == O {
		goto e
	}
	Q = 0
f:
	if Q != 0 {
		goto g
	}
	r = l0 + 480
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 196, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 200, 4)))
	S = Fn52155(m, r, aF, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(q)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 300, 4)))
	if u(aI) < 50146 {
		goto h
	}
	T = 0
	U = Fn26989(m, l1, c, 192, T, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn52155(m, r, c, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = aK
	h = S
	n = s
	g = U
b:
	H = 1
	if f == 0 {
		o = H
		goto c
	}
	if h == 0 {
		o = H
		goto c
	}
	if g == 0 {
		K = g
		goto d
	}
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if a3 == a2 {
		K = g
		goto d
	}
	aB = *I(p.Add(a, k[69]))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 108, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, aB, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = a6
d:
	aC = l0 + 480
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4)))
	L = *I(p.Add(a, v(u(l0))+484))
	if u(a8-L) < 32 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+484)) = L + 32
	d = L
j:
	if d == 0 {
		o = H
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = K
	*I(p.Add(a, v(u(d))+24)) = f
	*I(p.Add(a, v(u(d))+20)) = n
	*I(p.Add(a, v(u(d))+16)) = h
	*J(p.Add(a, v(u(d))+8)) = -1
	*I(p.Add(a, u(d))) = 0
	bc = *I(p.Add(a, v(u(l0))+488))
	N = *I(p.Add(a, v(u(l0))+484))
	if u(bc-N) < 8 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+484)) = N + 8
	e = N
l:
	if e != 0 {
		goto m
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4))) = 0
n:
	o = base.B2i32(e == 0)
c:
	m.G0 = c + 704
	return o
g:
	W = 9359917
	aO = Fn52070(m, c+192, l1, W, W, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))))
	if Y == X {
		x = X
		goto o
	}
	t = c + 192
	Z = 0
	aa = Y
p:
	if aa&255 == 47 {
		goto q
	}
	w = Z
r:
	ab = t + 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if ac != 0 {
		t = ab
		Z = w
		aa = ac
		goto p
	}
	x = w
o:
	j = l0 + 480
	ad = c + 192
	if x != 0 {
		goto s
	}
	ae = 0
t:
	l = ad + ae
	af = l + -1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 300, 4)))
	if u(aR) < 50106 {
		goto u
	}
	ag = 0
	ah = Fn26989(m, l, c, 192, ag, ag)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn52155(m, j, c, ah)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(y)
	ai = i(*B(p.Add(a, v(u(c))+192)))
	if ai == y {
		C = y
		goto v
	}
	z = c + 192
	aj = 0
	ak = ai
w:
	if ak&255 == 47 {
		goto x
	}
	A = aj
y:
	al = z + 1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if am != 0 {
		z = al
		aj = A
		ak = am
		goto w
	}
	C = A
v:
	an = c + 192
	if C != 0 {
		goto z
	}
	ao = 0
A:
	ap = 0
	aq = Fn26989(m, an+ao, c, 192, ap, ap)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn52155(m, j, c, aq)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = aT
	h = aW
	n = aq
	g = ah
	goto b
e:
	Q = P
	goto f
a:
	return 0
h:
	V = Fn9478(m, l1)
	a = m.M
	aM = Fn52155(m, r, l1, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = aM
	h = S
	n = s
	g = V
	goto b
q:
	w = t
	goto r
s:
	ae = x - ad + 1
	goto t
u:
	ar = Fn9478(m, l)
	a = m.M
	aY = Fn52155(m, j, l, ar)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(D)
	as = i(*B(p.Add(a, v(u(c))+192)))
	if as == D {
		G = D
		goto B
	}
	E = c + 192
	at = 0
	au = as
C:
	if au&255 == 47 {
		goto D
	}
	F = at
E:
	av = E + 1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aw != 0 {
		E = av
		at = F
		au = aw
		goto C
	}
	G = F
B:
	ax = c + 192
	if G != 0 {
		goto F
	}
	ay = 0
G:
	az = ax + ay
	aA = Fn9478(m, az)
	a = m.M
	a0 = Fn52155(m, j, az, aA)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = aY
	h = a0
	n = aA
	g = ar
	goto b
x:
	A = z
	goto y
z:
	ao = C - an + 1
	goto A
D:
	F = E
	goto E
F:
	ay = G - ax + 1
	goto G
i:
	a9 = Fn52150(m, aC, 32)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		d = a9
		goto j
	}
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
k:
	bd = Fn52150(m, aC, 8)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		e = bd
		goto l
	}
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
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = d
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	*I(p.Add(a, v(u(l0))+524)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4))) = e
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	*I(p.Add(a, v(u(l0))+528)) = bi + 1
	goto n
}
func Fn62090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ep, bA, L, N, eq, g, er, aX, aY, j, bB, bC, es, e, d, bD i
	var bE, et, ai, eu, aZ, bF, bG, a0, l, a1, O, bH, bI, bJ, bK, aj i
	var ak, bL, bM, ev, bN, bO, a2, n, a3, P, bP, bQ, bR, bS, al, am i
	var bT, bU, ew, bV, c, bW, a4, o, a5, Q, bX, bY, bZ, b0, an, ao i
	var b1, b2, ex, b3, b4, b5, a6, q, a7, R, b6, b7, b8, b9, ap, aq i
	var ca, cb, ey, cc, cd, ce, a8, r, a9, S, cf, cg, ch, ci, ar, as i
	var cj, ck, ez, cl, cm, cn, ba, s, bb, T, co, cp, cq, cr, at, au i
	var cs, ct, eA, cu, cv, cw, bc, t, bd, U, cx, cy, cz, cA, av, aw i
	var cB, cC, eB, cD, cE, cF, be, w, bf, V, cG, cH, cI, cJ, ax, ay i
	var cK, cL, eC, cM, cN, cO, bg, x, bh, W, cP, cQ, cR, cS, az, aA i
	var cT, cU, eD, cV, eE, cW, cX, bi, y, bj, X, cY, cZ, c0, c1, aB i
	var aC, c2, c3, eF, c4, c5, c6, bk, z, bl, Y, c7, c8, c9, da, aD i
	var aE, db, dc, eG, dd, de, df, bm, A, bn, Z, dg, dh, di, dj, aF i
	var aG, dk, dl, eH, dm, dn, do, bo, C, bp, aa, dp, dq, dr, ds, aH i
	var aI, dt, du, eI, dv, dw, dx, bq, D, br, ab, dy, dz, dA, dB, aJ i
	var aK, dC, dD, eJ, dE, dF, dG, bs, E, bt, ac, dH, dI, dJ, dK, aL i
	var aM, dL, dM, eK, dN, dO, dP, bu, F, bv, ad, dQ, dR, dS, dT, aN i
	var aO, dU, dV, eL, dW, eM, dX, dY, bw, G, bx, ae, dZ, d0, d1, d2 i
	var aP, aQ, d3, d4, eN, d5, d6, by, J, bz, af, d7, d8, d9, ea, aR i
	var aS, eb, ec, eO, eP, eQ, eR, eS, aT, f, ed, k, eT, K, eU, ee i
	var aU, eV, aV, eW, ag, eX, ah, ef, eg, aW, eY, eh, eZ, ei, e0, e1 i
	var ej, ek, el, em, en, eo i
	_, _ = eT, eX
	ep = m.G0
	bA = 16
	L = ep - bA
	m.G0 = L
	N = Fn9478(m, l0)
	a = m.M
	eq = Fn9478(m, l1)
	a = m.M
	g = Fn52206(m, N+eq+22, bA)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto d
	}
	if g == 0 {
		goto A
	}
	aX = g + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aX
	if N == 0 {
		goto B
	}
	base.MemoryCopy(m, aX, l0, N)
B:
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aX+N)), 0, 1))) = b(aY)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = N
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))) = b(aY)
	*B(p.Add(a, v(u(g))+9)) = b(aY)
	j = l1
C:
	bB = 58
	bC = Fn9470(m, j, bB)
	a = m.M
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))))
	if es == bB {
		goto D
	}
	e = 0
E:
	if e == 0 {
		goto a
	}
	d = e + 1
	bD = 44
	bE = Fn9470(m, d, bD)
	a = m.M
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	if et == bD {
		goto F
	}
	ai = 0
G:
	if ai != 0 {
		aZ = ai
		goto H
	}
	eu = Fn9478(m, d)
	a = m.M
	aZ = d + eu
H:
	switch e - j + -7 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
a:
	Fn9058(m, g)
	a = m.M
A:
	eo = 1
K:
	m.G0 = L + 16
	return eo
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4))) = g
	eo = 0
	goto K
y:
	*I(p.Add(a, v(u(f))+12)) = em + 1
	en = el
	goto x
d:
	return 0
L:
	aT = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18699072, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	eT = base.B2i32(k < aT)
	if k < aT {
		goto M
	}
	K = k
N:
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if -1 < k {
		goto O
	}
	ee = eU
P:
	if K != ee {
		goto z
	}
	if K < 1 {
		goto z
	}
	aU = Fn52206(m, K<<3, 16)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto d
	}
	if aU == 0 {
		goto a
	}
	aV = 0
	eW = *I(p.Add(a, v(u(f))+12))
	ag = *I(p.Add(a, v(u(f))+4))
	eX = base.B2i32(ag < aV)
	if ag < aV {
		goto Q
	}
	ah = ag
R:
	if ah == 0 {
		goto S
	}
	ef = f + 8
	eg = ah
	aW = aV
T:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4)))
	if ag < aV {
		goto U
	}
	eh = ef
V:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eh+aW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+aW)), 0, 4))) = eZ
	ei = eg + -1
	if ei != 0 {
		eg = ei
		aW = aW + 4
		goto T
	}
S:
	if -1 < ag {
		goto W
	}
	e0 = *I(p.Add(a, v(u(f))+8))
	Fn9058(m, e0)
	a = m.M
W:
	*I(p.Add(a, v(u(f))+16)) = K << 1
	*I(p.Add(a, v(u(f))+8)) = aU
	*I(p.Add(a, v(u(f))+4)) = -1
	el = aU + ah<<2
	em = ah
	goto y
D:
	e = bC
	goto E
F:
	ai = bE
	goto G
e:
	if ai != 0 {
		j = aZ + 1
		goto C
	}
	goto L
J:
	dX = 31157
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if dY != 0 {
		goto X
	}
	d3 = dX
	d4 = 0
Y:
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 1))))
	if d4-eN == 0 {
		goto Z
	}
	d5 = 757712
	d6 = i(*B(p.Add(a, u(j))))
	if d6 != 0 {
		goto aa
	}
	eb = d5
	ec = 0
ab:
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 1))))
	if ec-eO != 0 {
		goto a
	}
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4))) = 0
	eP = Fn9460(m, d, L+12, 10)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto d
	}
	eR = *I(p.Add(a, v(u(L))+12))
	if eR == d {
		goto a
	}
	eS = 1
	*B(p.Add(a, v(u(g))+16)) = b(eS)
	*I(p.Add(a, v(u(g))+12)) = eP
	goto e
I:
	bF = 481672
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if bG != 0 {
		goto ac
	}
	bL = bF
	bM = 0
ad:
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	if bM-ev == 0 {
		goto ae
	}
	bN = 996793
	bO = i(*B(p.Add(a, u(j))))
	if bO != 0 {
		goto af
	}
	bT = bN
	bU = 0
ag:
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 1))))
	if bU-ew != 0 {
		goto a
	}
ae:
	bV = 369366
	c = aZ - d
	if c != 0 {
		goto ah
	}
	b3 = 0
ai:
	if b3 == 0 {
		goto b
	}
	b4 = 912091
	if c != 0 {
		goto aj
	}
	cc = 0
ak:
	if cc == 0 {
		goto b
	}
	cd = 1077466
	if c != 0 {
		goto al
	}
	cl = 0
am:
	if cl == 0 {
		goto b
	}
	cm = 286652
	if c != 0 {
		goto an
	}
	cu = 0
ao:
	if cu == 0 {
		goto b
	}
	cv = 856898
	if c != 0 {
		goto ap
	}
	cD = 0
aq:
	if cD == 0 {
		goto b
	}
	cE = 141149
	if c != 0 {
		goto ar
	}
	cM = 0
as:
	if cM == 0 {
		goto b
	}
	cN = 801962
	if c != 0 {
		goto at
	}
	cV = 0
au:
	if cV != 0 {
		goto av
	}
b:
	eE = 257
	*H(p.Add(a, v(u(g))+8)) = h(eE)
	goto e
ac:
	a0 = j + 1
	l = bF
	a1 = 6
	O = bG
aw:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if O&255 != bH {
		aj = l
		ak = O
		goto f
	}
	if bH == 0 {
		aj = l
		ak = O
		goto f
	}
	if a1 == 0 {
		aj = l
		ak = O
		goto f
	}
	bI = 1
	bJ = l + bI
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if bK != 0 {
		a0 = a0 + bI
		l = bJ
		a1 = a1 + -1
		O = bK
		goto aw
	}
	aj = bJ
	ak = 0
f:
	bL = aj
	bM = ak & 255
	goto ad
af:
	a2 = j + 1
	n = bN
	a3 = 6
	P = bO
ax:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if P&255 != bP {
		al = n
		am = P
		goto g
	}
	if bP == 0 {
		al = n
		am = P
		goto g
	}
	if a3 == 0 {
		al = n
		am = P
		goto g
	}
	bQ = 1
	bR = n + bQ
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	if bS != 0 {
		a2 = a2 + bQ
		n = bR
		a3 = a3 + -1
		P = bS
		goto ax
	}
	al = bR
	am = 0
g:
	bT = al
	bU = am & 255
	goto ag
av:
	cW = 383293
	if c != 0 {
		goto ay
	}
	c4 = 0
az:
	if c4 == 0 {
		goto c
	}
	c5 = 919137
	if c != 0 {
		goto aA
	}
	dd = 0
aB:
	if dd == 0 {
		goto c
	}
	de = 1089314
	if c != 0 {
		goto aC
	}
	dm = 0
aD:
	if dm == 0 {
		goto c
	}
	dn = 358247
	if c != 0 {
		goto aE
	}
	dv = 0
aF:
	if dv == 0 {
		goto c
	}
	dw = 905298
	if c != 0 {
		goto aG
	}
	dE = 0
aH:
	if dE == 0 {
		goto c
	}
	dF = 254631
	if c != 0 {
		goto aI
	}
	dN = 0
aJ:
	if dN == 0 {
		goto c
	}
	dO = 838778
	if c != 0 {
		goto aK
	}
	dW = 0
aL:
	if dW != 0 {
		goto a
	}
c:
	eM = 256
	*H(p.Add(a, v(u(g))+8)) = h(eM)
	goto e
ah:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bW != 0 {
		goto aM
	}
	b1 = bV
	b2 = 0
aN:
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	b3 = b2 - ex
	goto ai
aM:
	a4 = e + 2
	o = bV
	a5 = c + -1
	Q = bW
aO:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if Q&255 != bX {
		an = o
		ao = Q
		goto h
	}
	if bX == 0 {
		an = o
		ao = Q
		goto h
	}
	if a5 == 0 {
		an = o
		ao = Q
		goto h
	}
	bY = 1
	bZ = o + bY
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	if b0 != 0 {
		a4 = a4 + bY
		o = bZ
		a5 = a5 + -1
		Q = b0
		goto aO
	}
	an = bZ
	ao = 0
h:
	b1 = an
	b2 = ao & 255
	goto aN
aj:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if b5 != 0 {
		goto aP
	}
	ca = b4
	cb = 0
aQ:
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))))
	cc = cb - ey
	goto ak
aP:
	a6 = e + 2
	q = b4
	a7 = c + -1
	R = b5
aR:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if R&255 != b6 {
		ap = q
		aq = R
		goto i
	}
	if b6 == 0 {
		ap = q
		aq = R
		goto i
	}
	if a7 == 0 {
		ap = q
		aq = R
		goto i
	}
	b7 = 1
	b8 = q + b7
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	if b9 != 0 {
		a6 = a6 + b7
		q = b8
		a7 = a7 + -1
		R = b9
		goto aR
	}
	ap = b8
	aq = 0
i:
	ca = ap
	cb = aq & 255
	goto aQ
al:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ce != 0 {
		goto aS
	}
	cj = cd
	ck = 0
aT:
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 1))))
	cl = ck - ez
	goto am
aS:
	a8 = e + 2
	r = cd
	a9 = c + -1
	S = ce
aU:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if S&255 != cf {
		ar = r
		as = S
		goto j
	}
	if cf == 0 {
		ar = r
		as = S
		goto j
	}
	if a9 == 0 {
		ar = r
		as = S
		goto j
	}
	cg = 1
	ch = r + cg
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))))
	if ci != 0 {
		a8 = a8 + cg
		r = ch
		a9 = a9 + -1
		S = ci
		goto aU
	}
	ar = ch
	as = 0
j:
	cj = ar
	ck = as & 255
	goto aT
an:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if cn != 0 {
		goto aV
	}
	cs = cm
	ct = 0
aW:
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 1))))
	cu = ct - eA
	goto ao
aV:
	ba = e + 2
	s = cm
	bb = c + -1
	T = cn
aX:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if T&255 != co {
		at = s
		au = T
		goto k
	}
	if co == 0 {
		at = s
		au = T
		goto k
	}
	if bb == 0 {
		at = s
		au = T
		goto k
	}
	cp = 1
	cq = s + cp
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	if cr != 0 {
		ba = ba + cp
		s = cq
		bb = bb + -1
		T = cr
		goto aX
	}
	at = cq
	au = 0
k:
	cs = at
	ct = au & 255
	goto aW
ap:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if cw != 0 {
		goto aY
	}
	cB = cv
	cC = 0
aZ:
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 1))))
	cD = cC - eB
	goto aq
aY:
	bc = e + 2
	t = cv
	bd = c + -1
	U = cw
a0:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if U&255 != cx {
		av = t
		aw = U
		goto l
	}
	if cx == 0 {
		av = t
		aw = U
		goto l
	}
	if bd == 0 {
		av = t
		aw = U
		goto l
	}
	cy = 1
	cz = t + cy
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	if cA != 0 {
		bc = bc + cy
		t = cz
		bd = bd + -1
		U = cA
		goto a0
	}
	av = cz
	aw = 0
l:
	cB = av
	cC = aw & 255
	goto aZ
ar:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if cF != 0 {
		goto a1
	}
	cK = cE
	cL = 0
a2:
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 1))))
	cM = cL - eC
	goto as
a1:
	be = e + 2
	w = cE
	bf = c + -1
	V = cF
a3:
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if V&255 != cG {
		ax = w
		ay = V
		goto m
	}
	if cG == 0 {
		ax = w
		ay = V
		goto m
	}
	if bf == 0 {
		ax = w
		ay = V
		goto m
	}
	cH = 1
	cI = w + cH
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	if cJ != 0 {
		be = be + cH
		w = cI
		bf = bf + -1
		V = cJ
		goto a3
	}
	ax = cI
	ay = 0
m:
	cK = ax
	cL = ay & 255
	goto a2
at:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if cO != 0 {
		goto a4
	}
	cT = cN
	cU = 0
a5:
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 1))))
	cV = cU - eD
	goto au
a4:
	bg = e + 2
	x = cN
	bh = c + -1
	W = cO
a6:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if W&255 != cP {
		az = x
		aA = W
		goto n
	}
	if cP == 0 {
		az = x
		aA = W
		goto n
	}
	if bh == 0 {
		az = x
		aA = W
		goto n
	}
	cQ = 1
	cR = x + cQ
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if cS != 0 {
		bg = bg + cQ
		x = cR
		bh = bh + -1
		W = cS
		goto a6
	}
	az = cR
	aA = 0
n:
	cT = az
	cU = aA & 255
	goto a5
ay:
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if cX != 0 {
		goto a7
	}
	c2 = cW
	c3 = 0
a8:
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 1))))
	c4 = c3 - eF
	goto az
a7:
	bi = e + 2
	y = cW
	bj = c + -1
	X = cX
a9:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if X&255 != cY {
		aB = y
		aC = X
		goto o
	}
	if cY == 0 {
		aB = y
		aC = X
		goto o
	}
	if bj == 0 {
		aB = y
		aC = X
		goto o
	}
	cZ = 1
	c0 = y + cZ
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	if c1 != 0 {
		bi = bi + cZ
		y = c0
		bj = bj + -1
		X = c1
		goto a9
	}
	aB = c0
	aC = 0
o:
	c2 = aB
	c3 = aC & 255
	goto a8
aA:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if c6 != 0 {
		goto ba
	}
	db = c5
	dc = 0
bb:
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 1))))
	dd = dc - eG
	goto aB
ba:
	bk = e + 2
	z = c5
	bl = c + -1
	Y = c6
bc:
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if Y&255 != c7 {
		aD = z
		aE = Y
		goto p
	}
	if c7 == 0 {
		aD = z
		aE = Y
		goto p
	}
	if bl == 0 {
		aD = z
		aE = Y
		goto p
	}
	c8 = 1
	c9 = z + c8
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	if da != 0 {
		bk = bk + c8
		z = c9
		bl = bl + -1
		Y = da
		goto bc
	}
	aD = c9
	aE = 0
p:
	db = aD
	dc = aE & 255
	goto bb
aC:
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if df != 0 {
		goto bd
	}
	dk = de
	dl = 0
be:
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 1))))
	dm = dl - eH
	goto aD
bd:
	bm = e + 2
	A = de
	bn = c + -1
	Z = df
bf:
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if Z&255 != dg {
		aF = A
		aG = Z
		goto q
	}
	if dg == 0 {
		aF = A
		aG = Z
		goto q
	}
	if bn == 0 {
		aF = A
		aG = Z
		goto q
	}
	dh = 1
	di = A + dh
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	if dj != 0 {
		bm = bm + dh
		A = di
		bn = bn + -1
		Z = dj
		goto bf
	}
	aF = di
	aG = 0
q:
	dk = aF
	dl = aG & 255
	goto be
aE:
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if do != 0 {
		goto bg
	}
	dt = dn
	du = 0
bh:
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 1))))
	dv = du - eI
	goto aF
bg:
	bo = e + 2
	C = dn
	bp = c + -1
	aa = do
bi:
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aa&255 != dp {
		aH = C
		aI = aa
		goto r
	}
	if dp == 0 {
		aH = C
		aI = aa
		goto r
	}
	if bp == 0 {
		aH = C
		aI = aa
		goto r
	}
	dq = 1
	dr = C + dq
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if ds != 0 {
		bo = bo + dq
		C = dr
		bp = bp + -1
		aa = ds
		goto bi
	}
	aH = dr
	aI = 0
r:
	dt = aH
	du = aI & 255
	goto bh
aG:
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if dx != 0 {
		goto bj
	}
	dC = dw
	dD = 0
bk:
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 1))))
	dE = dD - eJ
	goto aH
bj:
	bq = e + 2
	D = dw
	br = c + -1
	ab = dx
bl:
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ab&255 != dy {
		aJ = D
		aK = ab
		goto s
	}
	if dy == 0 {
		aJ = D
		aK = ab
		goto s
	}
	if br == 0 {
		aJ = D
		aK = ab
		goto s
	}
	dz = 1
	dA = D + dz
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	if dB != 0 {
		bq = bq + dz
		D = dA
		br = br + -1
		ab = dB
		goto bl
	}
	aJ = dA
	aK = 0
s:
	dC = aJ
	dD = aK & 255
	goto bk
aI:
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if dG != 0 {
		goto bm
	}
	dL = dF
	dM = 0
bn:
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 1))))
	dN = dM - eK
	goto aJ
bm:
	bs = e + 2
	E = dF
	bt = c + -1
	ac = dG
bo:
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ac&255 != dH {
		aL = E
		aM = ac
		goto t
	}
	if dH == 0 {
		aL = E
		aM = ac
		goto t
	}
	if bt == 0 {
		aL = E
		aM = ac
		goto t
	}
	dI = 1
	dJ = E + dI
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	if dK != 0 {
		bs = bs + dI
		E = dJ
		bt = bt + -1
		ac = dK
		goto bo
	}
	aL = dJ
	aM = 0
t:
	dL = aL
	dM = aM & 255
	goto bn
aK:
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if dP != 0 {
		goto bp
	}
	dU = dO
	dV = 0
bq:
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 1))))
	dW = dV - eL
	goto aL
bp:
	bu = e + 2
	F = dO
	bv = c + -1
	ad = dP
br:
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ad&255 != dQ {
		aN = F
		aO = ad
		goto u
	}
	if dQ == 0 {
		aN = F
		aO = ad
		goto u
	}
	if bv == 0 {
		aN = F
		aO = ad
		goto u
	}
	dR = 1
	dS = F + dR
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	if dT != 0 {
		bu = bu + dR
		F = dS
		bv = bv + -1
		ad = dT
		goto br
	}
	aN = dS
	aO = 0
u:
	dU = aN
	dV = aO & 255
	goto bq
X:
	bw = j + 1
	G = dX
	bx = 8
	ae = dY
bs:
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ae&255 != dZ {
		aP = G
		aQ = ae
		goto v
	}
	if dZ == 0 {
		aP = G
		aQ = ae
		goto v
	}
	if bx == 0 {
		aP = G
		aQ = ae
		goto v
	}
	d0 = 1
	d1 = G + d0
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	if d2 != 0 {
		bw = bw + d0
		G = d1
		bx = bx + -1
		ae = d2
		goto bs
	}
	aP = d1
	aQ = 0
v:
	d3 = aP
	d4 = aQ & 255
	goto Y
aa:
	by = j + 1
	J = d5
	bz = 8
	af = d6
bt:
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if af&255 != d7 {
		aR = J
		aS = af
		goto w
	}
	if d7 == 0 {
		aR = J
		aS = af
		goto w
	}
	if bz == 0 {
		aR = J
		aS = af
		goto w
	}
	d8 = 1
	d9 = J + d8
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	if ea != 0 {
		by = by + d8
		J = d9
		bz = bz + -1
		af = ea
		goto bt
	}
	aR = d9
	aS = 0
w:
	eb = aR
	ec = aS & 255
	goto ab
z:
	e1 = *I(p.Add(a, v(u(f))+8))
	if k < aT {
		goto bu
	}
	ej = f + 8
bv:
	ek = ej + K<<2
	if k < aT {
		el = ek
		em = ed
		goto y
	}
	*I(p.Add(a, v(u(f))+4)) = k + 1
	en = ek
	goto x
M:
	K = ed
	goto N
O:
	ee = 10
	goto P
Q:
	ah = eW
	goto R
U:
	eh = eY
	goto V
bu:
	ej = e1
	goto bv
}
func Fn64045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, h, k, l, d, n, f, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, g i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv j
	var bw, bx, by, bz, bA, bB, bC j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, z, E, L, Q, U, Y, ac, ag, ak, ao, as, aw, aA, aE, aI
	_, _, _, _, _, _, _, _ = aM, aQ, aU, aY, a2, a6, ba, be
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
	case 23:
		goto D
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
D:
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	bc = *I(p.Add(a, u(b)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 32, 4)))
	be = m.T0[bd].(func(*base.Module, i, j, i) i)(m, b, bC, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	goto a
C:
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	a8 = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 32, 4)))
	ba = m.T0[a9].(func(*base.Module, i, j, i) i)(m, b, bB, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
B:
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	a4 = *I(p.Add(a, u(b)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 32, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, j, i) i)(m, b, bA, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto a
A:
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	a0 = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, j, i) i)(m, b, bz, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
z:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	aW = *I(p.Add(a, u(b)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, j, i) i)(m, b, by, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
y:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	aS = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	aU = m.T0[aT].(func(*base.Module, i, j, i) i)(m, b, bx, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto a
x:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	aO = *I(p.Add(a, u(b)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, j, i) i)(m, b, bw, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto a
w:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	aM = m.T0[aL].(func(*base.Module, i, j, i) i)(m, b, bv, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto a
v:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	aG = *I(p.Add(a, u(b)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = m.T0[aH].(func(*base.Module, i, j, i) i)(m, b, bu, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
u:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	aC = *I(p.Add(a, u(b)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, j, i) i)(m, b, bt, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
t:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	ay = *I(p.Add(a, u(b)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, j, i) i)(m, b, bs, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
s:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	au = *I(p.Add(a, u(b)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, j, i) i)(m, b, br, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
r:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	as = m.T0[ar].(func(*base.Module, i, j, i) i)(m, b, bq, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
q:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, j, i) i)(m, b, bp, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
p:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, b, bo, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
o:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, b, bn, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
n:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j, i) i)(m, b, bm, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
m:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, b, bl, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
l:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, j, i) i)(m, b, bk, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
k:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, b, bj, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
j:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	G = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, b, bi, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, b, bh, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, b, bg, 1)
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
func Fn65044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var ak u
	a := m.M
	var al, c, am, an, ao, P, d, ap, aq, t, Q, ar, w, R, e, S i
	var x, as, at, au, av, T, f, aw, y, z, ax, ay, A, V, s, W i
	var C, X, D, az, E, F, aA, G, H, aB, aC, aD, aE, aF, Y, aG i
	var K, aH, aI, aJ, Z, n, aa, ab, ac, aK, g, aL, h, ad, ae, af i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, ag, aX, aY, aZ, l i
	var o, q, a0, a1, L, ah, r, a2, ai, N, aj, O, a3, a4 i
	var a5, a6, a7, a8 j
	_, _, _, _, _ = aB, aE, aS, aX, a4
	al = m.G0
	c = al - 1056
	m.G0 = c
	am = Fn9559(m, 17697152, 0)
	a = m.M
	an = 0
	ao = i(*B(p.Add(a, base.MemoryEA(m, 0, 17697188, 1))))
	if ao != 0 {
		L = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1025
	P = 0
	*I(p.Add(a, v(u(c))+8)) = P
	*I(p.Add(a, v(u(c))+4)) = P
	if l0 != 0 {
		Z = l0
		n = an
		goto h
	}
	if l2 != 0 {
		goto m
	}
	d = Fn9626(m, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	Q = Fn64572(m, aq, 65536, t, t)
	a = m.M
	if Q == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 1
n:
	ar = *I(p.Add(a, u(d)))
	w = 0
	R = Fn64572(m, ar, 2, w, w)
	a = m.M
	if R == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 13931
o:
	e = 509882
p:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 1))))
	if S == 47 {
		goto i
	}
	if S == 92 {
		goto i
	}
	e = e + -1
	goto p
d:
	if am != 0 {
		goto e
	}
	ah = 17697152
q:
	ak++
	if ak&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, 17697152, 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, 17697152, 4, 4)))
	ai = 0
	N = r & 2147483647
	if N == 1 {
		goto r
	}
	aj = r + -1
s:
	if N == 2147483647 {
		goto t
	}
	O = aj
u:
	a3 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(r), base.Ui32(O)))
	if r != a3 {
		goto q
	}
	if O != 0 {
		goto e
	}
	if a2 != 0 {
		goto v
	}
	if -1 < r {
		goto e
	}
v:
	a4 = Fn9368(m, ah, N)
	a = m.M
e:
	m.G0 = c + 1056
	return L
j:
	L = 1
	goto d
b:
	if l == 0 {
		goto w
	}
	a0 = Fn65047(m, l)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto f
	}
	Fn9018(m, a0, 28)
	a = m.M
w:
	if q == 0 {
		L = o
		goto d
	}
	goto j
x:
	aX = Fn9629(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	aZ = *I(p.Add(a, v(u(c))+4))
	l = aZ
	o = 1
	q = 0
	goto b
y:
	if aN != 0 {
		l = n
		o = ad
		q = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = af
	ag = 0
	l = n
	o = ag
	q = ag
	goto b
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto y
a:
	aP = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn65046(m, c+4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	aR = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aR == 0 {
		goto A
	}
	m.ExcPending = 1
	goto c
h:
	aa = 1
	if l2 != 0 {
		goto B
	}
	ab = aa
C:
	ac = Fn26887(m, Z, l1, c+16, ab, c+12, c+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ac != 0 {
		goto D
	}
	l = n
	o = ac
	q = aa
	goto b
m:
	Y = Fn9012(m, 28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = Fn65045(m, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+4)) = K
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Z = aJ
	n = K
	goto h
i:
	x = 0
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-3)), 0, 1))))
	if as != 114 {
		f = x
		goto g
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 1))))
	if at != 112 {
		f = x
		goto g
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if au != 108 {
		f = x
		goto g
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if av == 95 {
		goto F
	}
	T = 0
G:
	f = T
g:
	if f == 0 {
		goto k
	}
	aw = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, aw, 512, y, y)
	a = m.M
	if z == y {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = f
	ax = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = ax
k:
	ay = *I(p.Add(a, u(d)))
	A = 0
	V = Fn64572(m, ay, 128, A, A)
	a = m.M
	if V == A {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 60
H:
	s = 69
I:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[118]))), 0, 1))))
	if W == 47 {
		goto l
	}
	if W == 92 {
		goto l
	}
	C = -1
	X = s + C
	if X != C {
		s = X
		goto I
	}
	D = C
J:
	az = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, az, 64, E, E)
	a = m.M
	if F == E {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 68 - D
	*I(p.Add(a, u(F))) = D + 509810
K:
	aA = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, aA, 256, G, G)
	a = m.M
	if H == G {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 3
	*I(p.Add(a, u(H))) = 95242
L:
	*I(p.Add(a, u(c))) = l1
	aB = Fn9627(m, d, 13931, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto M
	}
	goto x
F:
	T = 305676
	goto G
M:
	aD = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn9629(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
l:
	D = s
	goto J
E:
	aI = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, Y, 28)
	a = m.M
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
B:
	ab = 2
	goto C
D:
	g = Fn9014(m, 24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))) = b(h)
	*I(p.Add(a, v(u(g))+16)) = h
	*I(p.Add(a, v(u(g))+12)) = 15060140
	*I(p.Add(a, v(u(g))+8)) = h
	*J(p.Add(a, u(g))) = 1
	ad = 1
	ae = *I(p.Add(a, v(u(c))+8))
	if ae == h {
		l = n
		o = ad
		q = h
		goto b
	}
	af = g + 4
	aM = *I(p.Add(a, v(u(c))+12))
	aN = Fn28756(m, af, c+16, aM, ae)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	m.G0 = c
	aS = Fn9042(m, i(a8))
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	Fn52473(m, 95242)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	goto j
f:
	return 0
r:
	aj = ai
	goto s
t:
	O = ai
	goto u
}
