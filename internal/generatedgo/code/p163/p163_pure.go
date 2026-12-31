package p163

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p162"
	"sync/atomic"
	p "unsafe"
)

func Fn223(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, h, B, C, j, D, E, F, d, c, G, H, K, f, L i
	var N, O, l, P, Q, R, S, T, n, U, V, W, X, Y, o, Z i
	var aa, ab, ac, ad, q, ae, af, ag, ah, ai, r, aj, ak, al, am, an i
	var ao, ap, s, aq, ar, t, as, at, w, au, av, x, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, y, z, g, A, aG, aH i
	_, _ = Q, am
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4))) = 0
	e = l0 + 620
	b = -192
c:
	if b == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if h == 0 {
		goto b
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+560))
	j = Fn376(m, B, h, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = j
	if j != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+868))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	*I(p.Add(a, v(u(l0))+868)) = E | F
b:
	e = e + 4
	b = b + 8
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4))) = 0
	d = l0 + 716
	c = -112
e:
	if c == 0 {
		goto f
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 4)))
	K = *I(p.Add(a, v(u(l0))+560))
	f = Fn328(m, G, H, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
	if f != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+872))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[3]))), 0, 4)))
	*I(p.Add(a, v(u(l0))+872)) = N | O
h:
	d = d + 4
	c = c + 8
	goto e
a:
	return 0
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 876, 8))) = 0
	Q = Fn2576(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+560))
	n = Fn3387(m, S, 1010989, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l0))+880))
	*I(p.Add(a, v(u(l0))+880)) = V | 2
j:
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+560))
	o = Fn2916(m, X, 890277, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
	aa = *I(p.Add(a, v(u(l0))+876))
	*I(p.Add(a, v(u(l0))+876)) = aa | 258
l:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+560))
	q = Fn2916(m, ac, 890184, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if q != 0 {
		goto m
	}
	af = *I(p.Add(a, v(u(l0))+876))
	*I(p.Add(a, v(u(l0))+876)) = af | 132
n:
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(l0))+560))
	r = Fn3387(m, ah, 1010987, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if r != 0 {
		goto o
	}
	ak = *I(p.Add(a, v(u(l0))+880))
	*I(p.Add(a, v(u(l0))+880)) = ak | 8
p:
	am = Fn2578(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+880))
	*I(p.Add(a, v(u(l0))+880)) = ao | 16
	ap = *I(p.Add(a, v(u(l0))+876))
	*I(p.Add(a, v(u(l0))+876)) = ap | 488
	base.MemoryCopy(m, l0+564, i(9362064), i(56))
	s = Fn224(m, 519963)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+576)) = s
	if s == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+784)) = 32
r:
	t = Fn224(m, 1068072)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+592)) = t
	if t == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+800)) = 32
t:
	w = Fn224(m, 520005)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+612)) = w
	if w == 0 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+820)) = 32
v:
	x = Fn224(m, 519990)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+616)) = x
	if x == 0 {
		goto w
	}
	*I(p.Add(a, v(u(l0))+824)) = 32
x:
	ay = Fn224(m, 1074922)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto y
	}
	aA = *I(p.Add(a, v(u(l0))+880))
	*I(p.Add(a, v(u(l0))+880)) = aA | 160
y:
	aB = Fn224(m, 1041402)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto z
	}
	aD = *I(p.Add(a, v(u(l0))+880))
	*I(p.Add(a, v(u(l0))+880)) = aD | 128
z:
	aE = Fn224(m, 1067012)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+880))
	if aE != 0 {
		g = y
		goto A
	}
	z = y | 128
	*I(p.Add(a, v(u(l0))+880)) = z
	g = z
A:
	A = 160
	if g&A != A {
		goto B
	}
	aG = *I(p.Add(a, v(u(l0))+876))
	*I(p.Add(a, v(u(l0))+876)) = aG | 16
B:
	if g&128 == 0 {
		goto C
	}
	aH = *I(p.Add(a, v(u(l0))+876))
	*I(p.Add(a, v(u(l0))+876)) = aH | 512
C:
	return 1
g:
	l = Fn2821(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if !(1 <= l) {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 4))) = l
	goto h
i:
	Fn3384(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
k:
	Fn2913(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto l
m:
	Fn2913(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	Fn3384(m, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
q:
	ar = *I(p.Add(a, v(u(l0))+872))
	*I(p.Add(a, v(u(l0))+872)) = ar | 8
	goto r
s:
	at = *I(p.Add(a, v(u(l0))+872))
	*I(p.Add(a, v(u(l0))+872)) = at | 256
	goto t
u:
	av = *I(p.Add(a, v(u(l0))+872))
	*I(p.Add(a, v(u(l0))+872)) = av | 1024
	goto v
w:
	ax = *I(p.Add(a, v(u(l0))+872))
	*I(p.Add(a, v(u(l0))+872)) = ax | 2048
	goto x
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, au, j, av, aw, X, s, K, ax, ay, L, t, az, aA, Y, e i
	var aB, N, aC, aD, O, aE, f, b, w, Z, aF, aG, l, aH, aI, aa i
	var aJ, aK, aL, c, x, P, Q, n, R, aM, S, y, aN, aO, aP, z i
	var ab, ac, aQ, aR, o, A, aS, ad, T, U, C, aT, aU, aV, D, aW i
	var E, aX, ae, d, aY, aZ, af, a0, ag, a1, a2, a3, ah, a4, ai, aj i
	var ak, a5, a6, a7, a8, q, al, g, V, am, a9, ba, an, ao, ap, F i
	var r, G, bb, aq, bc, ar, as, bd, h, be, bf, at, bg, J i
	W = 0
	au = m.G0
	j = au - 16
	m.G0 = j
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	s = X + 68
	K = l2 & 128
	if K == W {
		goto v
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	L = ay
	t = ax + 12
w:
	if L != 0 {
		az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
		*I(p.Add(a, u(t))) = az & -4
		L = L + -1
		t = t + 36
		goto w
	}
v:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 72, 4)))
	Y = aA + 29
	e = Fn3731(m, Y*24, 523407, 579)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	if K != 0 {
		goto y
	}
	N = i(u(l2^-1)>>7) & 2
z:
	f = av
	b = aw
	w = 0
d:
	switch f {
	case 0:
		goto A
	case 1:
		goto l
	default:
	}
	if f&-2 == 2 {
		goto l
	}
	Z = f + -4
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	l = aF<<8 | aG
	if u(l) <= u(Z) {
		goto B
	}
l:
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 523407, 592, 130024)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = 0
	Fn863(m, l0, 50, 110, aa, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	Fn3734(m, e, 523407, 676)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	J = 0
f:
	m.G0 = j + 16
	return J
x:
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 523407, 581, 130024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = 0
	Fn863(m, l0, 80, 524303, O, O)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		J = O
		goto f
	}
a:
	return 0
y:
	N = 1
	goto z
A:
	if l5 == 0 {
		goto m
	}
	q = -928
C:
	if q == 0 {
		goto m
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[4]))), 0, 4)))
	if al == 0 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[5]))), 0, 4)))
	if g&l2 == 0 {
		goto g
	}
	V = l2 & 2048
	am = *I(p.Add(a, v(u(l0))+12))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 116, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 40, 4)))
	an = ba & 8
	if V|an != 0 {
		goto D
	}
	ao = *I(p.Add(a, u(am)))
	r = base.B2i32(771 < ao) & base.B2i32(ao != 65536)
n:
	G = 0
	if g&8 != 0 {
		goto E
	}
	bb = *I(p.Add(a, v(u(l0))+36))
	if bb == 768 {
		h = G
		goto c
	}
E:
	if i(u(g)>>4)&r != 0 {
		h = G
		goto c
	}
	aq = g & 32
	if base.B2i32(aq == 0)|i(u(l2&128)>>7)|r != 1 {
		h = G
		goto c
	}
	if aq == 0 {
		goto F
	}
	bc = *I(p.Add(a, v(u(l0))+60))
	ar = 0
	if r|base.B2i32(bc == ar) == ar {
		h = G
		goto c
	}
F:
	as = 0
	bd = *I(p.Add(a, v(u(l0))+936))
	h = base.B2i32(g&64 == as) | base.B2i32(bd == as)
c:
	if h == 0 {
		goto g
	}
	be = m.T0[al].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto e
	}
g:
	q = q + 32
	goto C
B:
	aK = i(*B(p.Add(a, u(b))))
	aL = i(*B(p.Add(a, v(u(b))+1)))
	c = aK<<8 | aL
	x = Z - l
	P = b + 4
	Q = P + l
	n = -928
	R = e
G:
	if n == 0 {
		goto H
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[6]))), 0, 4)))
	if c != aM {
		goto I
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[5]))), 0, 4)))
	y = 0
	if l2&S == y {
		z = y
		goto h
	}
	aN = *I(p.Add(a, v(u(l0))+12))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 116, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 1))))
	if aP&8 == 0 {
		goto J
	}
	if S&1 == 0 {
		goto o
	}
	z = y
h:
	if z != 0 {
		E = R
		goto p
	}
i:
	Fn2571(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2573(m, 523407, 605, 130024)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = 0
	Fn863(m, l0, 47, 110, af, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
j:
	if ae != 0 {
		f = x
		b = Q
		goto d
	}
	ag = base.I32_div_s(d-e, i(24))
	if l2&24704 != 0 {
		goto b
	}
	if 28 < u(ag) {
		goto b
	}
	if c == 18 {
		goto b
	}
	if c == 44 {
		goto b
	}
	if c == 65281 {
		goto b
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+2028+ag)), 0, 1))))
	if a1&2 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 523407, 640, 130024)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = 0
	Fn863(m, l0, 110, 217, ah, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
q:
	if K == 0 {
		goto j
	}
	if c != 41 {
		goto j
	}
	if x == 0 {
		goto j
	}
	goto i
K:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if aX == 1 {
		goto i
	}
	ae = 0
	d = E
	goto q
r:
	ae = 1
	d = 0
	goto q
p:
	if E != 0 {
		goto K
	}
	goto r
H:
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = ab
	ac = j + 12
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aR = *I(p.Add(a, u(s)))
	o = aR
	A = ab
L:
	if aQ != A {
		goto M
	}
	T = 0
N:
	if T == 0 {
		goto r
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	C = 0
	if l2&U == C {
		D = C
		goto k
	}
	aT = *I(p.Add(a, v(u(l0))+12))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 116, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 1))))
	if aV&8 == 0 {
		goto O
	}
	if U&1 == 0 {
		goto s
	}
	D = C
k:
	if D == 0 {
		goto i
	}
	aW = *I(p.Add(a, v(u(j))+12))
	E = e + 696 + aW*24
	goto p
I:
	n = n + 32
	R = R + 24
	goto G
o:
	z = 1
	goto h
J:
	if S&2 != 0 {
		z = y
		goto h
	}
	goto o
M:
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if c != aS {
		goto t
	}
	if N == 2 {
		goto u
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	if N == ad {
		goto u
	}
	if ad != 2 {
		goto t
	}
u:
	if ac == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = A
P:
	T = o
	goto N
t:
	o = o + 36
	A = A + 1
	goto L
s:
	D = 1
	goto k
O:
	if U&2 != 0 {
		D = C
		goto k
	}
	goto s
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = w
	*I(p.Add(a, v(u(d))+16)) = c
	ai = 1
	*I(p.Add(a, v(u(d))+8)) = ai
	aj = w + ai
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2060, 4)))
	if ak == 0 {
		f = x
		b = Q
		w = aj
		goto d
	}
	a5 = *I(p.Add(a, v(u(l0))+32))
	a6 = *I(p.Add(a, v(u(l0))+60))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2064, 4)))
	m.T0[ak].(func(*base.Module, i, i, i, i, i, i))(m, a5, base.B2i32(a6 == 0), c, P, l, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = x
	b = Q
	w = aj
	goto d
m:
	*I(p.Add(a, u(l3))) = e
	at = 1
	if l4 == 0 {
		J = at
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = Y
	J = at
	goto f
D:
	ap = i(u(V) >> 11)
	if g&4 == 0 {
		r = ap
		goto n
	}
	F = 0
	if base.B2i32(V != F)&base.B2i32(an == F) == F {
		h = F
		goto c
	}
	r = ap
	goto n
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, O, j, P, b, w, Q, f, R, e, S, h, T, g, U, V i
	var W, X, x, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, y, z, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, A, aJ, B, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var k, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, bd, C, D, be i
	var E, bf, bg, bh, bi, n, bj, bk, bl, o, bm, bn, bo, bp, bq, br i
	var F, bs, bt, q, bu, bv, bw, c, G, bx, H, by, r, J, K, L i
	var s, t, bz, bA, N, bB i
	_, _, _, _ = aS, aZ, a4, a9
	d = 0
	if l4 != 0 {
		b = l4
		w = d
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	j = Fn1416(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j != 0 {
		b = j
		w = j
		goto c
	}
	return 0
c:
	Fn1421(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Fn1423(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = Fn1423(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = Fn1423(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	W = Fn1440(m, h, l2, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = d
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 148, 4)))
	if Y != 0 {
		goto j
	}
	Z = *I(p.Add(a, v(u(x))+132))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l0, e, l2, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = d
		goto b
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 128, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, e, l2, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	c = d
b:
	if b == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+36)) = G + -1
l:
	Fn1420(m, w)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		return c
	}
a:
	return 0
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if am == 0 {
		goto m
	}
	an = *I(p.Add(a, v(u(l0))+40))
	ao = Fn1449(m, e, h, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = d
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+40))
	ar = Fn1443(m, e, e, h, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		c = d
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+40))
	au = Fn1446(m, f, f, e, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto f
	}
	c = d
	goto b
j:
	ag = *I(p.Add(a, v(u(l0))+40))
	ah = Fn1448(m, e, l2, ag, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = d
		goto b
	}
	aj = *I(p.Add(a, v(u(l0))+40))
	ak = Fn1447(m, f, e, l2, aj, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		c = d
		goto b
	}
	goto d
f:
	A = *I(p.Add(a, v(u(l0))+72))
	aJ = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 148, 4)))
	if B == 0 {
		goto n
	}
	aK = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, l0, e, A, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		c = d
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+40))
	aN = Fn1443(m, f, f, e, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	c = d
	goto b
m:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 148, 4)))
	if z == 0 {
		goto o
	}
	aw = *I(p.Add(a, v(u(l0))+68))
	ax = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l0, e, aw, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		c = d
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+40))
	aA = Fn1447(m, e, e, h, az, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		c = d
		goto b
	}
p:
	aG = *I(p.Add(a, v(u(l0))+40))
	aH = Fn1443(m, f, f, e, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = d
		goto b
	}
	goto f
o:
	aC = *I(p.Add(a, v(u(l0))+68))
	aD = *I(p.Add(a, v(u(y))+128))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, aC, h, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = d
		goto b
	}
	goto p
g:
	aS = Fn2576(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l0))+40))
	aV = Fn2131(m, g, f, aU, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto q
	}
	aX = Fn2557(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 25165935 {
		goto r
	}
	aZ = Fn2578(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 523070, 112, 144854)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 16, 110, k, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = k
	goto b
n:
	aP = *I(p.Add(a, v(u(l0))+40))
	aQ = Fn1443(m, f, f, A, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = d
		goto b
	}
	goto g
q:
	a9 = Fn2580(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 <= bb {
		goto s
	}
	C = 0
t:
	D = base.B2i32(l3 != 0)
	if C == D {
		goto h
	}
	be = *I(p.Add(a, v(u(g))+4))
	E = *I(p.Add(a, v(u(l0))+40))
	if base.B2i32(be == 0) == 0 {
		goto u
	}
	bf = Fn2130(m, h, E, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	switch bf + 2 {
	case 0:
		c = d
		goto b
	default:
	case 3:
		goto v
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 523070, 137, 144854)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 16, 110, o, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = o
	goto b
r:
	a4 = Fn2580(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 523070, 117, 144854)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 16, 524291, l, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = l
	goto b
h:
	bp = *I(p.Add(a, v(u(g))+4))
	if 1 <= bp {
		goto w
	}
	F = 0
x:
	if F == D {
		goto y
	}
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 523070, 144, 144854)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 16, 786691, q, q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c = q
	goto b
s:
	bc = *I(p.Add(a, u(g)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	C = bd & 1
	goto t
u:
	bn = Fn1438(m, g, E, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		c = d
		goto b
	}
	goto h
v:
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 523070, 132, 144854)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 16, 109, n, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = n
	goto b
y:
	bv = Fn2066(m, l0, l1, h, g, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = base.B2i32(bv != 0)
	goto b
w:
	bq = *I(p.Add(a, u(g)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	F = br & 1
	goto x
e:
	goto l
k:
	bx = *I(p.Add(a, v(u(b))+24))
	H = bx + -1
	*I(p.Add(a, v(u(b))+24)) = H
	by = *I(p.Add(a, v(u(b))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(by+H<<2)), 0, 4)))
	J = *I(p.Add(a, v(u(b))+32))
	if u(J) <= u(r) {
		goto i
	}
	K = *I(p.Add(a, v(u(b))+12))
	L = r - J
	*I(p.Add(a, v(u(b))+12)) = K + L
	s = L
	t = (K + -1) & 15
z:
	if s == 0 {
		goto i
	}
	if t != 0 {
		goto A
	}
	bz = *I(p.Add(a, v(u(b))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bA
	N = 15
B:
	s = s + 1
	t = N
	goto z
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = r
	goto e
A:
	N = t + -1
	goto B
}
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var ac, b, d, ad, H, K, ae, B, af, ag, ah, C, ai, k, aj, ak i
	var al, am, D, an, t, ao, ap, l, L, w, N, aq, O, e, ar, as i
	var n, E, P, at, Q, R, au, f, x, o, S, av, T, U, aw, g i
	var ax, q, V, ay, W, az, h, aA, y, X, aB, c, z, Y, Z, A i
	var F, aC, G, aD, aE, r, aF, aG, aH, aI, aa, aJ, aK, s i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, ab, aX, aY j
	ac = m.G0
	b = ac - 240
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = l2
	d = Fn4476(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 1
	if d != 0 {
		goto d
	}
	s = 0
b:
	m.G0 = b + 240
	return s
a:
	return 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if H != 0 {
		goto e
	}
	K = 903109
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	B = Fn4444(m, l0, K, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531579, 685, 355813)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 36, 144, C, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = C
	goto b
g:
	k = Fn4449(m, B, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4448(m, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 531579, 691, 355813)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 36, 143, D, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = D
	goto b
e:
	K = H
	goto f
h:
	t = Fn4452(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn3819(m, t, 232944)
	a = m.M
	if ap != 0 {
		goto i
	}
	e = b + 32
j:
	ar = *I(p.Add(a, v(u(d))+36))
	if ar == 0 {
		f = e
		goto c
	}
	as = Fn3819(m, t, 66308)
	a = m.M
	if as == 0 {
		f = e
		goto c
	}
	n = b + 8
	E = *I(p.Add(a, v(u(d))+36))
	P = 0
	if E == P {
		Q = P
		goto k
	}
	at = Fn9478(m, E)
	a = m.M
	Q = at
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = -1
	*I(p.Add(a, v(u(n))+12)) = Q
	*I(p.Add(a, v(u(n))+8)) = E
	*I(p.Add(a, v(u(n))+4)) = 4
	*I(p.Add(a, u(n))) = 66308
	R = 16
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 4))) = au
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(b+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = aL
	aM = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aM
	f = e + 20
c:
	x = *I(p.Add(a, v(u(d))+40))
	if x == 0 {
		g = f
		goto l
	}
	o = b + 8
	S = 0
	if x == S {
		T = S
		goto m
	}
	av = Fn9478(m, x)
	a = m.M
	T = av
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = -1
	*I(p.Add(a, v(u(o))+12)) = T
	*I(p.Add(a, v(u(o))+8)) = x
	*I(p.Add(a, v(u(o))+4)) = 4
	*I(p.Add(a, u(o))) = 155499
	U = 16
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+U)), 0, 4))) = aw
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aN
	aO = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aO
	g = f + 20
l:
	ax = Fn3819(m, t, 520139)
	a = m.M
	if ax == 0 {
		h = g
		goto n
	}
	q = b + 8
	V = 1005045
	ay = Fn9478(m, V)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = -1
	*I(p.Add(a, v(u(q))+12)) = ay
	*I(p.Add(a, v(u(q))+8)) = V
	*I(p.Add(a, v(u(q))+4)) = 4
	*I(p.Add(a, u(q))) = 520139
	W = 16
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 4))) = az
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(b+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = aP
	aQ = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aQ
	h = g + 20
n:
	aA = Fn3819(m, t, 267850)
	a = m.M
	if aA == 0 {
		c = h
		goto o
	}
	y = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(y))+8)) = b + 28
	*I(p.Add(a, v(u(y))+4)) = 1
	*I(p.Add(a, u(y))) = 267850
	X = 16
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+X)), 0, 4))) = aB
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aS
	c = h + 20
o:
	z = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(z))+8)) = b + 236
	*I(p.Add(a, v(u(z))+4)) = 2
	*I(p.Add(a, u(z))) = 105213
	Y = 16
	Z = 8
	A = b + Z
	F = b + 24
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 4))) = aC
	G = b + Y
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8))) = aT
	aU = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aU
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 8))) = -4294967288
	*I(p.Add(a, v(u(A))+8)) = b + 224
	*I(p.Add(a, v(u(A))+4)) = 1
	*I(p.Add(a, u(A))) = 312078
	aD = *I(p.Add(a, u(F)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = aD
	aV = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = aW
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ab
	aE = *I(p.Add(a, u(F)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aE
	aX = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aX
	aY = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aY
	r = 0
	aF = Fn4453(m, k, r, r, r, r, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto p
	}
	s = k
	goto b
i:
	l = b + 32
	L = *I(p.Add(a, v(u(d))+32))
	if L != 0 {
		goto q
	}
	w = 810783
r:
	N = 0
	if w == N {
		O = N
		goto s
	}
	aq = Fn9478(m, w)
	a = m.M
	O = aq
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = -1
	*I(p.Add(a, v(u(l))+12)) = O
	*I(p.Add(a, v(u(l))+8)) = w
	*I(p.Add(a, v(u(l))+4)) = 4
	*I(p.Add(a, u(l))) = 232944
	e = b + 52
	goto j
q:
	w = L
	goto r
p:
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 531579, 718, 355813)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 36, 108, aa, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn4450(m, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = r
	goto b
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, c, G, H, h, J, r, K, L, N, j, O, b, s, P, Q i
	var R, S, T, k, U, V, W, d, X, e, Y, Z, aa, ab, ac, ad i
	var ae, t, w, af, f, l, ag, ah, ai, x, aj, ak, n, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, y, aw, ax, ay, z, az, o, aA i
	var A, aB, aC, aD, aE, C, aF, aG, aH, D, aI, aJ, aK, aL, q, aM i
	var aN, aO, aP, E, aQ, aR, g i
	F = m.G0
	c = F - 48
	m.G0 = c
	if l4 != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 525485, 512, 929474)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 34, 124, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = h
d:
	m.G0 = c + 48
	return g
i:
	if l0 != 0 {
		b = l0
		goto f
	}
	r = Fn4987(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto f
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 525485, 521, 929474)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 34, 524301, j, j)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = j
		goto d
	}
a:
	return 0
f:
	switch l3 {
	case 0:
		goto j
	case 1, 2, 6:
		goto k
	default:
	case 4:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 525485, 569, 929474)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 34, 167, z, z)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	if l0 != 0 {
		goto o
	}
	Fn4988(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	g = 0
	goto d
e:
	Fn5604(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn4953(m, l2, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 525485, 557, 929474)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 34, 149, E, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
c:
	*I(p.Add(a, u(b))) = l3
	g = b
	goto d
p:
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 525485, 536, 929474)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l4
	Fn2574(m, 34, 119, 173497, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	o = Fn1163(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	A = 0
	if o == A {
		C = A
		goto q
	}
	aB = Fn9478(m, l4)
	a = m.M
	aC = Fn1068(m, o, l4, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto c
	}
	aE = *I(p.Add(a, v(u(b))+4))
	C = aE
q:
	Fn1164(m, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 525485, 577, 929474)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 34, 524301, D, D)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
j:
	t = 59
	w = Fn9470(m, l4, t)
	a = m.M
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if af == t {
		goto r
	}
	f = 0
s:
	if f == 0 {
		goto g
	}
	l = Fn4983(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	if l == 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn1174(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = Fn1556(m, f+1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = x
	if x == 0 {
		goto h
	}
	n = Fn3748(m, l4, f-l4, 525485, 649)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	am = Fn4142(m, n, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = am
	Fn3734(m, n, 525485, 653)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(b))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar != 0 {
		goto c
	}
h:
	as = *I(p.Add(a, v(u(b))+4))
	Fn4984(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 0
g:
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 525485, 564, 929474)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 34, 147, y, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
l:
	d = Fn5603(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		q = 0
		goto e
	}
	e = Fn4952(m, l2, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 525485, 674, 398660)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l4
	Fn2574(m, 34, 150, 173271, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	goto e
m:
	if l5 == 0 {
		goto u
	}
	Q = Fn5320(m, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	if k != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 525485, 549, 929474)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l4
	Fn2574(m, 34, 118, 173497, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	s = Fn4142(m, l4, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	goto c
u:
	S = Fn5319(m, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
	goto v
t:
	ac = Fn5322(m, d, e, 4097)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		q = e
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	Fn4953(m, l2, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
r:
	f = w
	goto s
}
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, al, b, am, x, an, ao, ap, aq, ar, L, N, as, at, au, av i
	var aw, ax, O, ay, d, y, az, aA, o, q, P, r, z, aB, A, aC i
	var Q, R, aD, T, s, C, aE, D, aF, U, V, aG, W, aH, aI, X i
	var aJ, Y, aK, aL, t, E, aM, F, aN, Z, aa, aO, ab, aP, aQ, ac i
	var aR, ad, aS, aT, aU, g, ae, aV, af, e, h, ag, aW, ah, aX, c i
	var l, aY, aZ, w, G, a0, H, a1, ai, a2, a3, a4, n, a5, a6, a7 i
	var a8, a9, ba, K, aj i
	var bb, bc, bd, be, bf, bg, ak, bh, bi j
	_ = aq
	f = 0
	al = m.G0
	b = al - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = f
	*I(p.Add(a, v(u(b))+152)) = f
	*I(p.Add(a, v(u(b))+148)) = f
	*I(p.Add(a, v(u(b))+144)) = f
	*I(p.Add(a, v(u(b))+140)) = f
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = Fn5701(m, am, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	K = 1
c:
	m.G0 = b + 160
	return K
h:
	ao = Fn4209(m, x, b+156, b+152, b+148, b+144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn1260(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 1
	if ao < L {
		K = L
		goto c
	}
	N = *I(p.Add(a, v(u(b))+152))
	as = Fn9478(m, N)
	a = m.M
	if u(as) < 11 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = l6
	*I(p.Add(a, v(u(b))+12)) = l5
	at = Fn4202(m, N, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto i
	}
	av = *I(p.Add(a, v(u(b))+148))
	aw = Fn4203(m, b+32, av, b+144, 2260, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto d
	}
i:
	n = 0
b:
	a5 = *I(p.Add(a, v(u(b))+156))
	Fn3734(m, a5, 524327, 264)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(b))+152))
	Fn3734(m, a7, 524327, 265)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(b))+148))
	Fn3734(m, a9, 524327, 266)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		K = n
		goto c
	}
a:
	return 0
d:
	O = 0
	ay = *I(p.Add(a, v(u(b))+156))
	d = O
	y = O
j:
	if d == 288 {
		n = 1
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 4)))
	aA = Fn9471(m, ay, az)
	a = m.M
	if aA != 0 {
		d = d + 16
		y = y + 1
		goto j
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 4)))
	if 1 < u(y) {
		goto k
	}
	if l2&1 != 0 {
		goto e
	}
	P = l0 + 4
	r = P
	z = 256564
l:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	A = Fn3556(m, aB)
	a = m.M
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	Q = Fn3556(m, aC)
	a = m.M
	if A != Q {
		T = Q
		goto m
	}
	R = 1
	aD = i(*B(p.Add(a, u(r))))
	if aD != 0 {
		r = r + R
		z = z + R
		goto l
	}
	T = A
m:
	if A-T == 0 {
		goto e
	}
	s = P
	C = 256934
n:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	D = Fn3556(m, aE)
	a = m.M
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	U = Fn3556(m, aF)
	a = m.M
	if D != U {
		W = U
		goto o
	}
	V = 1
	aG = i(*B(p.Add(a, u(s))))
	if aG != 0 {
		s = s + V
		C = C + V
		goto n
	}
	W = D
o:
	if D-W != 0 {
		goto f
	}
e:
	aH = *I(p.Add(a, v(u(b))+148))
	aI = *I(p.Add(a, v(u(b))+144))
	X = *I(p.Add(a, u(l0)))
	if X != 0 {
		goto p
	}
	Y = 0
q:
	aK = Fn6303(m, aH, aI, l2, l3, l4, l5, l6, Y, l0+36)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = aK
	goto b
g:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	*I(p.Add(a, v(u(b))+140)) = aU
	if q != 0 {
		goto r
	}
	e = b + 32
s:
	if o == 0 {
		c = e
		goto t
	}
	h = b + 12
	ag = 0
	if o == ag {
		ah = ag
		goto u
	}
	aW = Fn9478(m, o)
	a = m.M
	ah = aW
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = ah
	*I(p.Add(a, v(u(h))+8)) = o
	*I(p.Add(a, v(u(h))+4)) = 4
	*I(p.Add(a, u(h))) = 384686
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = aX
	aj = 20
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(b+aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = bb
	bc = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = bc
	c = e + aj
t:
	l = b + 12
	aY = *I(p.Add(a, v(u(b))+148))
	aZ = *I(p.Add(a, v(u(b))+144))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = -1
	*I(p.Add(a, v(u(l))+12)) = aZ
	*I(p.Add(a, v(u(l))+8)) = aY
	*I(p.Add(a, v(u(l))+4)) = 5
	*I(p.Add(a, u(l))) = 538467
	w = b + 12
	G = b + 28
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = a0
	H = b + 20
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bd
	be = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = be
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(w))+8)) = b + 140
	*I(p.Add(a, v(u(w))+4)) = 1
	*I(p.Add(a, u(w))) = 392301
	a1 = *I(p.Add(a, u(G)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = a1
	ai = 28
	bf = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8))) = bf
	bg = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = bg
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ai)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ak
	a2 = *I(p.Add(a, u(G)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = a2
	bh = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bh
	bi = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = bi
	a3 = m.T0[l3].(func(*base.Module, i, i) i)(m, b+32, l4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = a3
	goto b
f:
	if l2&2 != 0 {
		goto v
	}
	t = l0 + 4
	E = 257349
w:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	F = Fn3556(m, aM)
	a = m.M
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Z = Fn3556(m, aN)
	a = m.M
	if F != Z {
		ab = Z
		goto x
	}
	aa = 1
	aO = i(*B(p.Add(a, u(t))))
	if aO != 0 {
		t = t + aa
		E = E + aa
		goto w
	}
	ab = F
x:
	if F-ab != 0 {
		goto g
	}
v:
	aP = *I(p.Add(a, v(u(b))+148))
	aQ = *I(p.Add(a, v(u(b))+144))
	ac = *I(p.Add(a, u(l0)))
	if ac != 0 {
		goto y
	}
	ad = 0
z:
	aS = Fn6349(m, aP, aQ, l2, l3, l4, l5, l6, ad, l0+36)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = aS
	goto b
k:
	if d != 32 {
		goto g
	}
	goto f
p:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = aJ
	goto q
y:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = aR
	goto z
r:
	g = b + 32
	ae = 0
	if q == ae {
		af = ae
		goto A
	}
	aV = Fn9478(m, q)
	a = m.M
	af = aV
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = af
	*I(p.Add(a, v(u(g))+8)) = q
	*I(p.Add(a, v(u(g))+4)) = 4
	*I(p.Add(a, u(g))) = 390063
	e = b + 52
	goto s
}
func Fn7407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, c, G, W, e, s, X, Y, t, Z, aa, n, w, x, ab i
	var ac, ad, ae, y, af, ag, f, g, ah, ai, H, aj, ak, z, al, am i
	var an, A, ao, ap, aq, ar, as, K, at, au, av, aw, B, ax, ay, az i
	var aA, h, C, L, aB, N, k, O, aC, P, D, aD, E, aE, aF, aG i
	var aH, aI, aJ, Q, aK, aL, aM, d, aN, aO, aP, aQ, aR, o, aS, aT i
	var aU, aV, aW, F, R, aX, aY, aZ, q, a0, S, T, r, a1, a2, l i
	var a3, a4, U, a5, a6 j
	_, _, _ = X, aN, aU
	V = m.G0
	b = V - 112
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	G = *I(p.Add(a, v(u(l0))+4))
	if G != 0 {
		goto h
	}
	e = 0
i:
	s = Fn3819(m, l1, 155499)
	a = m.M
	X = Fn2576(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	if s == t {
		n = t
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if Z != 4 {
		n = 0
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	n = aa
d:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = w
	*I(p.Add(a, v(u(b))+104)) = w
	if c == w {
		d = t
		goto b
	}
	x = Fn3819(m, l1, 66308)
	a = m.M
	if x == 0 {
		goto j
	}
	ab = Fn3876(m, x, b+108)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 530932, 439, 42543)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 138, y, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = y
b:
	aN = Fn2578(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2603(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn5717(m, c+4, l1, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto l
	}
	l = 0
c:
	m.G0 = b + 112
	return l
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	e = W
	goto i
a:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if F == 0 {
		goto f
	}
	R = 0
	aX = Fn7349(m, l0, e, F)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		l = R
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aZ == 0 {
		goto f
	}
	q = Fn2821(m, F)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if q < 1 {
		l = R
		goto c
	}
	*I(p.Add(a, v(u(l0))+132)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = q
	S = q << 3 & 2147483584
	T = 256
	if u(S) < u(T) {
		goto m
	}
	r = T
n:
	*I(p.Add(a, v(u(l0))+64)) = r
	*I(p.Add(a, v(u(l0))+80)) = i(u(r) >> 4)
	*I(p.Add(a, v(u(l0))+72)) = i(u(r) >> 3)
f:
	a1 = Fn7348(m, l0, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = a1
	goto c
o:
	aU = Fn2580(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn5718(m, c+4, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
g:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn3067(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	aw = *I(p.Add(a, v(u(b))+104))
	B = Fn3080(m, e, aw, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if B == 0 {
		d = g
		goto b
	}
	ay = Fn3066(m, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = ay
	Fn3085(m, B)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = b + 32
	C = *I(p.Add(a, v(u(b))+108))
	L = 0
	if C == L {
		N = L
		goto p
	}
	aB = Fn9478(m, C)
	a = m.M
	N = aB
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = N
	*I(p.Add(a, v(u(h))+8)) = C
	*I(p.Add(a, v(u(h))+4)) = 4
	*I(p.Add(a, u(h))) = 66308
	k = b + 12
	O = 0
	if f == O {
		P = O
		goto q
	}
	aC = Fn9478(m, f)
	a = m.M
	P = aC
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = -1
	*I(p.Add(a, v(u(k))+12)) = P
	*I(p.Add(a, v(u(k))+8)) = f
	*I(p.Add(a, v(u(k))+4)) = 4
	*I(p.Add(a, u(k))) = 155499
	D = b + 28
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = aD
	E = b + 20
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = a3
	a4 = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = a4
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = U
	*I(p.Add(a, u(D))) = 0
	*J(p.Add(a, u(E))) = U
	aE = *I(p.Add(a, u(D)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = aE
	a5 = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = a6
	aF = *I(p.Add(a, u(c)))
	aG = Fn3076(m, aF, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 530932, 478, 42543)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 57, 151, Q, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(c)))
	Fn3067(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	d = g
	goto b
r:
	ap = Fn3876(m, H, b+104)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 530932, 460, 42543)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 57, 138, K, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = g
	goto b
j:
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 530932, 452, 42543)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 122, A, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = A
	goto b
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if n != 0 {
		goto s
	}
	f = 84423
t:
	g = Fn2612(m, e, ag, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	Fn2603(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = Fn3819(m, l1, 520139)
	a = m.M
	if H != 0 {
		goto r
	}
	*I(p.Add(a, v(u(b))+104)) = 1005045
	goto g
u:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 530932, 447, 42543)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 122, z, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = z
	goto b
s:
	f = n
	goto t
l:
	o = 0
	aS = Fn5722(m, c, l1, o, o, o, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto e
	}
	l = o
	goto c
m:
	r = S
	goto n
}
func Fn8367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, c, X, r, Y, Z, aa, s, ab, t, d, ac, ad, w, ae, af i
	var ag, ah, ai, x, y, aj, ak, al, am, an, g, z, ao, A, ap, C i
	var e, D, aq, l, ar, E, F, G, as, at, au, av, n, H, J, h i
	var aw, o, q, ax, ay, K, f, L, az, aA, aB, aC, aD, aE, N, aF i
	var k, O, aG, aH, aI, aJ, aK, aL, aM, aN, P, aO, Q, aP, aQ, aR i
	var aS, R, aT, aU, aV, aW, T, V, aX, aY, aZ i
	var a0, a1 j
	_, _, _, _ = X, ax, aM, aV
	W = m.G0
	c = W - 432
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4))) = l1
	*I(p.Add(a, v(u(c))+12)) = 3643
	*I(p.Add(a, v(u(c))+8)) = c + 16
	X = Fn8422(m, c, l4+28)
	a = m.M
	r = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = 17640408
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if Y == -1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = c + 420
	*I(p.Add(a, v(u(c))+424)) = c + 428
	Fn7918(m, 17640408, c+424, 3642)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aa = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	s = aa + -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = *I(p.Add(a, v(u(r))+8))
	if u((ab-t)>>2) <= u(s) {
		goto k
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t+s<<2)), 0, 4)))
	if d != 0 {
		goto l
	}
k:
	Fn8163(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = *I(p.Add(a, v(u(c))+416))
	aV = Fn8423(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(c))+8))
	V = 0
	*I(p.Add(a, v(u(c))+8)) = V
	if T == V {
		goto m
	}
	aX = *I(p.Add(a, v(u(c))+12))
	m.T0[aX].(func(*base.Module, i))(m, T)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto n
	}
m:
	m.G0 = c + 432
	return aU
d:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = aT | 2
	goto c
e:
	if k^base.B2i32(R == -1) != 0 {
		goto c
	}
	goto d
o:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	R = aS
	goto e
p:
	aO = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = Q
	if P == Q {
		goto q
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	m.T0[aP].(func(*base.Module, i))(m, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
b:
	return 0
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = Fn8423(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto p
l:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 1))) = b(ad)
	w = c + 416
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	af = Fn8364(m, w, l2, l3, c, ae, l5, c+428, d, c+8, c+4, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto s
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < ah {
		goto t
	}
	ai = *I(p.Add(a, u(l6)))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = x
	*I(p.Add(a, v(u(l6))+4)) = x
u:
	aj = i(*B(p.Add(a, v(u(c))+428)))
	if aj != 1 {
		goto v
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 44, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, d, 45)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = i(*S(p.Add(a, v(u(l6))+11)))
	if g < 0 {
		goto w
	}
	z = 1
	if g == z {
		e = z
		goto f
	}
	ao = (g + 1) & 127
	*B(p.Add(a, v(u(l6))+11)) = b(ao)
	E = l6
	F = g
x:
	G = E + F<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 0
	*I(p.Add(a, u(G))) = am
v:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 44, 4)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+8))
	H = *I(p.Add(a, v(u(c))+4))
	J = H + -4
	if u(J) <= u(n) {
		q = n
		goto g
	}
	h = n
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aw != au {
		q = h
		goto g
	}
	o = h + 4
	if u(o) < u(J) {
		h = o
		goto y
	}
	q = o
g:
	ax = Fn8368(m, l6, q, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
s:
	K = 1
	f = *I(p.Add(a, v(u(c))+416))
	if f == 0 {
		k = K
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if L != az {
		goto z
	}
	aA = *I(p.Add(a, u(f)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 36, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = aC
A:
	if N == -1 {
		goto B
	}
	aF = *I(p.Add(a, v(u(c))+416))
	k = base.B2i32(aF == 0)
h:
	if l2 != 0 {
		goto C
	}
	if k != 0 {
		goto d
	}
	goto c
t:
	y = 0
	*B(p.Add(a, v(u(l6))+11)) = b(y)
	*I(p.Add(a, u(l6))) = y
	goto u
i:
	*I(p.Add(a, v(u(l6))+4)) = l + 1
	ar = *I(p.Add(a, u(l6)))
	E = ar
	F = l
	goto x
f:
	D = 0
	Fn7971(m, l6, e, 1, e, e, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = e
	goto i
w:
	A = *I(p.Add(a, v(u(l6))+4))
	ap = *I(p.Add(a, v(u(l6))+8))
	C = ap&2147483647 + -1
	if A != C {
		l = A
		goto i
	}
	e = C
	goto f
z:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = aE
	goto A
B:
	*I(p.Add(a, v(u(c))+416)) = 0
	k = K
	goto h
C:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if O != aG {
		goto o
	}
	aH = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 36, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = aJ
	goto e
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aZ, e, a0, G, a1, ai, R, A, f, S, T, a2, aj, ak, al, U i
	var q, am, V, a3, H, K, an, h, ao, L, r, s, ap, a4, l, N i
	var aq, a5, ar, as, at, t, n, w, a6, a7, au, a8, O, d, c, W i
	var a9, av, aw, ax, X, x, ba, bb, bc, bd, ay, az, be, bf, bg, Y i
	var Z, bh, bi, bj, bk, bl, aA, o, bm, bn, aB, bo, aC, aa, bp, ab i
	var bq, ac, br, ad, bs, aD, aE, aF, ae, y, aG, aH, g, bt, bu, bv i
	var aI, bw, aJ, aK, af, aL, aM, bx, aN, aO, aP, aQ, z, aR, by, aS i
	var C, bz, aT, bA, aU, bB, aV, aW, bC, P, Q, bD, aX, ag, bE, D i
	var ah, aY, E, F i
	var bF j
	_, _, _, _ = a0, a7, bn, bv
	aZ = m.G0
	e = aZ - 32
	m.G0 = e
	a0 = base.B2i32(l2 == l3)
	if l2 == l3 {
		R = l2
		goto e
	}
	G = l2
o:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if a1 == 0 {
		R = G
		goto e
	}
	ai = G + 4
	if ai != l3 {
		G = ai
		goto o
	}
	R = l3
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = l5
	if l2 == l3 {
		E = l2
		goto c
	}
	if l5 == l6 {
		E = l2
		goto c
	}
	A = l2
	f = l5
	S = R
p:
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bF
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a2 = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if T == a2 {
		goto q
	}
	if T == -1 {
		goto r
	}
	ak = T
s:
	*I(p.Add(a, k[11])) = ak
q:
	al = -1
	if aj != 0 {
		goto t
	}
	U = al
u:
	if U == 17643464 {
		goto v
	}
	q = U
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = q
	am = (S - A) >> 2
	V = 0
	a3 = m.G0
	H = a3 - 16
	m.G0 = H
	K = *I(p.Add(a, u(l4)))
	if K == V {
		t = f
		n = V
		w = K
		goto a
	}
	if am == 0 {
		t = f
		n = V
		w = K
		goto a
	}
	if f != 0 {
		goto x
	}
	an = 0
y:
	h = f
	ao = am
	L = 0
	r = K
	s = an
z:
	if u(s) < 4 {
		goto A
	}
	ap = h
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	l = Fn9299(m, ap, a4, 0)
	a = m.M
	if l != -1 {
		goto C
	}
	t = h
	n = -1
	w = r
a:
	if t == 0 {
		goto D
	}
	*I(p.Add(a, u(l4))) = w
D:
	m.G0 = H + 16
	if q == 0 {
		goto f
	}
	a6 = 0
	a7 = *I(p.Add(a, k[11]))
	if q == a6 {
		goto f
	}
	if q == -1 {
		goto E
	}
	au = q
F:
	*I(p.Add(a, k[11])) = au
f:
	switch n + 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	bq = *I(p.Add(a, u(l7)))
	ac = bq + n
	*I(p.Add(a, u(l7))) = ac
	if ac == l6 {
		goto I
	}
	if S != l3 {
		goto J
	}
	br = *I(p.Add(a, u(l4)))
	D = br
	ah = ac
	aY = l3
K:
	if D == l3 {
		E = D
		goto c
	}
	if ah != l6 {
		A = D
		f = ah
		S = aY
		goto p
	}
	E = D
c:
	F = base.B2i32(E != l3)
d:
	m.G0 = e + 32
	return F
r:
	ak = 17643464
	goto s
t:
	U = aj
	goto u
v:
	q = al
	goto w
x:
	an = l6 - f
	goto y
L:
	t = N
	n = ar
	w = as
	goto a
C:
	if h != 0 {
		goto M
	}
	N = 0
	aq = s
N:
	a5 = *I(p.Add(a, u(r)))
	if a5 != 0 {
		goto O
	}
	t = N
	n = L
	w = 0
	goto a
A:
	ap = H + 12
	goto B
M:
	if 3 < u(s) {
		goto g
	}
	if u(s) < u(l) {
		t = h
		n = L
		w = r
		goto a
	}
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, h, H+12, l)
g:
	N = h + l
	aq = s - l
	goto N
O:
	ar = l + L
	as = r + 4
	at = ao + -1
	if at != 0 {
		h = N
		ao = at
		L = ar
		r = as
		s = aq
		goto z
	}
	goto L
E:
	au = 17643464
	goto F
H:
	F = 1
	goto d
G:
	*I(p.Add(a, u(l7))) = f
	a8 = *I(p.Add(a, u(l4)))
	if A == a8 {
		ab = A
		goto h
	}
	O = A
	d = f
P:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	W = *I(p.Add(a, v(u(l0))+8))
	a9 = 0
	av = *I(p.Add(a, k[11]))
	if W == a9 {
		goto Q
	}
	if W == -1 {
		goto R
	}
	aw = W
S:
	*I(p.Add(a, k[11])) = aw
Q:
	ax = -1
	if av != 0 {
		goto T
	}
	X = ax
U:
	if X == 17643464 {
		goto V
	}
	x = X
W:
	*I(p.Add(a, v(u(e))+28)) = x
	if d == 0 {
		aA = 1
		goto i
	}
	if 127 < u(c) {
		goto X
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	o = 1
b:
	if x == 0 {
		goto j
	}
	bm = 0
	bn = *I(p.Add(a, k[11]))
	if x == bm {
		goto j
	}
	if x == -1 {
		goto Y
	}
	aB = x
Z:
	*I(p.Add(a, k[11])) = aB
j:
	if o == -1 {
		ab = O
		goto h
	}
	bo = *I(p.Add(a, u(l7)))
	aC = bo + o
	*I(p.Add(a, u(l7))) = aC
	aa = O + 4
	bp = *I(p.Add(a, u(l4)))
	if aa != bp {
		O = aa
		d = aC
		goto P
	}
	ab = aa
h:
	*I(p.Add(a, u(l4))) = ab
	F = 2
	goto d
R:
	aw = 17643464
	goto S
T:
	X = av
	goto U
V:
	x = ax
	goto W
i:
	o = aA
	goto b
X:
	ba = *I(p.Add(a, k[12]))
	if ba != 0 {
		goto aa
	}
	if c&-128 == 57216 {
		goto ab
	}
	bb = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bb+28)), 0, 4))) = 25
ac:
	aA = -1
	goto i
aa:
	if 2047 < u(c) {
		goto ad
	}
	bc = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(bc)
	bd = i(u(c)>>6) | 192
	*B(p.Add(a, u(d))) = b(bd)
	o = 2
	goto b
ab:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	o = 1
	goto b
ad:
	if u(c) < 55296 {
		goto ae
	}
	if c&-8192 != 57344 {
		goto af
	}
ae:
	ay = 63
	az = 128
	be = c&ay | az
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(be)
	bf = i(u(c)>>12) | 224
	*B(p.Add(a, u(d))) = b(bf)
	bg = i(u(c)>>6)&ay | az
	*B(p.Add(a, v(u(d))+1)) = b(bg)
	o = 3
	goto b
af:
	if !(1048575 < u(c+-65536)) {
		Y = 63
		Z = 128
		bh = c&Y | Z
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(bh)
		bi = i(u(c)>>18) | 240
		*B(p.Add(a, u(d))) = b(bi)
		bj = i(u(c)>>6)&Y | Z
		*B(p.Add(a, v(u(d))+2)) = b(bj)
		bk = i(u(c)>>12)&Y | Z
		*B(p.Add(a, v(u(d))+1)) = b(bk)
		o = 4
		goto b
	}
	bl = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+28)), 0, 4))) = 25
	goto ac
Y:
	aB = 17643464
	goto Z
ag:
	if y == 0 {
		goto k
	}
	bu = 0
	bv = *I(p.Add(a, k[11]))
	if y == bu {
		goto k
	}
	if y == -1 {
		goto ah
	}
	aI = y
ai:
	*I(p.Add(a, k[11])) = aI
k:
	if g != -1 {
		goto aj
	}
	F = 2
	goto d
I:
	bt = *I(p.Add(a, u(l4)))
	E = bt
	goto c
J:
	ad = *I(p.Add(a, v(u(l0))+8))
	bs = 0
	aD = *I(p.Add(a, k[11]))
	if ad == bs {
		goto ak
	}
	if ad == -1 {
		goto al
	}
	aE = ad
am:
	*I(p.Add(a, k[11])) = aE
ak:
	aF = -1
	if aD != 0 {
		goto an
	}
	ae = aF
ao:
	if ae == 17643464 {
		goto ap
	}
	y = ae
aq:
	*I(p.Add(a, v(u(e))+28)) = y
	aG = e + 12
	aH = 0
	if aG == aH {
		goto ar
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(aH)
	g = 1
as:
	goto ag
al:
	aE = 17643464
	goto am
an:
	ae = aD
	goto ao
ap:
	y = aF
	goto aq
ar:
	g = 1
	goto as
ah:
	aI = 17643464
	goto ai
aj:
	bw = *I(p.Add(a, u(l7)))
	if !(u(g) <= u(l6-bw)) {
		F = 1
		goto d
	}
	if g == 0 {
		goto l
	}
	aJ = g & 3
	if aJ != 0 {
		goto at
	}
	aP = e + 12
	aQ = g
au:
	if u(g) < 4 {
		goto l
	}
	z = aP
	aR = aQ
av:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aS = *I(p.Add(a, u(l7)))
	C = 1
	*I(p.Add(a, u(l7))) = aS + C
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(by)
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+C)), 0, 1))))
	aT = *I(p.Add(a, u(l7)))
	*I(p.Add(a, u(l7))) = aT + C
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))) = b(bz)
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+2)), 0, 1))))
	aU = *I(p.Add(a, u(l7)))
	*I(p.Add(a, u(l7))) = aU + C
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(bA)
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+3)), 0, 1))))
	aV = *I(p.Add(a, u(l7)))
	*I(p.Add(a, u(l7))) = aV + C
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))) = b(bB)
	aW = aR + -4
	if aW != 0 {
		z = z + 4
		aR = aW
		goto av
	}
l:
	bC = *I(p.Add(a, u(l4)))
	P = bC + 4
	*I(p.Add(a, u(l4))) = P
	if P == l3 {
		ag = l3
		goto m
	}
	Q = P
aw:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if bD != 0 {
		goto ax
	}
	ag = Q
m:
	bE = *I(p.Add(a, u(l7)))
	D = P
	ah = bE
	aY = ag
	goto K
at:
	aK = aJ
	af = e + 12
ay:
	aL = *I(p.Add(a, u(l7)))
	aM = 1
	*I(p.Add(a, u(l7))) = aL + aM
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(bx)
	aN = af + aM
	aO = aK + -1
	if aO != 0 {
		aK = aO
		af = aN
		goto ay
	}
	aP = aN
	aQ = g & -4
	goto au
n:
	ag = l3
	goto m
ax:
	aX = Q + 4
	if aX != l3 {
		Q = aX
		goto aw
	}
	goto n
	goto n
}
func Fn9819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, N, O, P, o, Q, R, S, T, U, V, W, h, X, Y i
	var Z, aa, ab, ac, ad, ae, af, q, s, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, t, ay, az, aA, w i
	var aB, x, y, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var d, aP, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, f, a7, a8, a9, ba, A, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, e, bk, bl, bm, bn, bo, g, bp, bq, br, bs, bt, bu i
	var bv, bw, bx, by, l i
	var C, D, bz, bA, r, E, F, G, H, K, L j
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = Fn13053(m, N, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		l = n
		goto b
	}
	o = *I(p.Add(a, u(l2)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 98, 1))))
	R = i(*B(p.Add(a, v(u(l1))+98)))
	if Q != R {
		goto l
	}
	S = *I(p.Add(a, u(o)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 196, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		l = n
		goto b
	}
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	h = 0
	*I(p.Add(a, v(u(l0))+v(k[13]))) = h
	C = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = C&-50331649 | 33554432
	D = 0
	X = *I(p.Add(a, v(u(l1))+148))
	if X == h {
		q = h
		r = D
		goto e
	}
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 188, 4)))
	bz = m.T0[Z].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if bz == 0 {
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1689, 1))))
	if ac&2 != 0 {
		q = h
		r = D
		goto e
	}
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 52, 4)))
	bA = m.T0[ae].(func(*base.Module, i) j)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 1
	r = bA
e:
	s = *I(p.Add(a, u(l2)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 244, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto c
	}
	ak = *I(p.Add(a, u(l2)))
	al = Fn13080(m, ak, c, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 1 < u(al) {
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 168, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 8 {
		goto n
	}
	ar = *I(p.Add(a, u(l2)))
	as = Fn13388(m, l0, c, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto c
	}
n:
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 168, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 11 {
		goto o
	}
	t = Fn9798(m, 136)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if t != 0 {
		goto p
	}
f:
	return 1
b:
	return l
a:
	return 0
c:
	if q == 0 {
		goto q
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 32, 4)))
	bx = m.T0[bw].(func(*base.Module, i, j, i) i)(m, c, r, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*B(p.Add(a, u(l3))) = b(base.B2i32(bx != 0))
q:
	*I(p.Add(a, v(u(l0))+v(k[13]))) = W
	*J(p.Add(a, v(u(l0))+1432)) = C
	l = 0
	goto b
d:
	bp = *I(p.Add(a, v(u(l0))+1024))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 1105, 1))))
	if bq != 1 {
		goto g
	}
	br = *I(p.Add(a, v(u(l0))+v(k[14])))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 4)))
	if bs == 3 {
		goto g
	}
	Fn24138(m, l0, l2, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
g:
	bu = 1
	*B(p.Add(a, u(l3))) = b(bu)
	*I(p.Add(a, u(l2))) = g
	goto c
p:
	bc = *I(p.Add(a, u(c)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 208, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 56, 4)))
	K = m.T0[bh].(func(*base.Module, i) j)(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, u(l2)))
	e = Fn12990(m, t)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = K
	*I(p.Add(a, u(e))) = 9948728
	bk = 8
	*B(p.Add(a, v(u(e))+98)) = b(bk)
	*I(p.Add(a, v(u(e))+80)) = 21
	if K < L {
		goto h
	}
	bl = i(*B(p.Add(a, v(u(e))+107)))
	if bl&1 != 0 {
		goto h
	}
	*I(p.Add(a, v(u(e))+80)) = 22
h:
	bm = 1
	*B(p.Add(a, v(u(e))+103)) = b(bm)
	bn = 0
	*B(p.Add(a, v(u(e))+107)) = b(bn)
	bo = 11
	*B(p.Add(a, v(u(e))+98)) = b(bo)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4))) = bj
	*B(p.Add(a, v(u(e))+104)) = b(be)
	*I(p.Add(a, u(e))) = 9937728
	g = e
	goto d
o:
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 168, 4)))
	w = m.T0[aA].(func(*base.Module, i) i)(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 12 < u(w) {
		goto i
	}
	x = 1
	if x<<(uint(w)%32)&5248 == 0 {
		goto i
	}
	y = Fn9798(m, 136)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if y == 0 {
		l = x
		goto b
	}
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 168, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 208, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 60, 4)))
	E = m.T0[aM].(func(*base.Module, i) j)(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(l2)))
	d = Fn12990(m, y)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = E
	*I(p.Add(a, u(d))) = 9948728
	aP = 8
	*B(p.Add(a, v(u(d))+98)) = b(aP)
	*I(p.Add(a, v(u(d))+80)) = 21
	if E < F {
		goto j
	}
	aQ = i(*B(p.Add(a, v(u(d))+107)))
	if aQ&1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(d))+80)) = 22
j:
	aR = 1
	*B(p.Add(a, v(u(d))+103)) = b(aR)
	aS = 1
	*B(p.Add(a, v(u(d))+107)) = b(aS)
	*B(p.Add(a, v(u(d))+98)) = b(aF)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4))) = aO
	*B(p.Add(a, v(u(d))+104)) = b(aJ)
	*I(p.Add(a, u(d))) = 9939072
	g = d
	goto d
i:
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 168, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 13 {
		goto r
	}
	z = Fn9798(m, 136)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	aY = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 168, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(c)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 52, 4)))
	G = m.T0[a3].(func(*base.Module, i) j)(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	a6 = *I(p.Add(a, u(l2)))
	f = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = G
	*I(p.Add(a, u(f))) = 9948728
	a7 = 8
	*B(p.Add(a, v(u(f))+98)) = b(a7)
	*I(p.Add(a, v(u(f))+80)) = 21
	if G < H {
		goto k
	}
	a8 = i(*B(p.Add(a, v(u(f))+107)))
	if a8&1 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(f))+80)) = 22
k:
	a9 = 1
	*B(p.Add(a, v(u(f))+103)) = b(a9)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4))) = a6
	*I(p.Add(a, u(f))) = 9938400
	*B(p.Add(a, v(u(f))+98)) = b(a0)
	ba = i(u(a5)>>5) & 1
	*B(p.Add(a, v(u(f))+107)) = b(ba)
	g = f
	goto d
r:
	A = Fn9822(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	g = A
	goto d
}
func Fn9905(m *base.Module, l0 int32) int64 {
	a := m.M
	var ab, ch, c, ci, bb, cj, ck, aF, cl, bc, cm, bd, cn, be, co, cp i
	var cq, cr, cs, ct, cu, bf, cv, cw, cx, cy, cz, cA, cB, e, cC, bg i
	var cD, cE, bh, cF, bi, aG, aH, cG, bj, aI, ac, cH, bk, bl, ad, cI i
	var ae, af, cJ, cK, cL, bm, bn, bo, H, K, bp, bq, aJ, cM, r, cN i
	var ag, g, aK, aL, cO, s, cP, ah, aM, h, aN, t, br, cQ, aO, w i
	var bs, cR, ai, aP, cS, bt, bu, L, bv, N, bw, aj, ak, al, O, cT i
	var bx, by, cU, aQ, bz, cV, bA, bB, am, aR, an, aS, cW, ao, cX, bC i
	var bD, aT, cY, ap, aq, cZ, c0, c1, bE, bF, bG, P, Q, bH, bI, aU i
	var c2, x, c3, ar, k, aV, aW, c4, y, c5, as, aX, l, aY, z, bJ i
	var c6, aZ, A, bK, c7, at, a0, c8, bL, bM, R, bN, S, bO, au, av i
	var aw, T, c9, bP, bQ, da, a1, bR, db, bS, bT, a2, bU, dc, dd, f i
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, bV, do, dp, U, dq, dr i
	var bW, bX, ds, ax, ay, dt, du, dv, bY, bZ, b0, V, W, b1, b2, a3 i
	var dw, C, dx, az, n, a4, a5, dy, E, dz, aA, a6, o, a7, F, b3 i
	var dA, a8, G, b4, dB, aB, a9, dC, b5, b6, X, b7, Y, b8, aC, aD i
	var aE, Z, dD, b9, ca, dE, ba, cb, dF, cc, cd, dG, dH, dI, dJ, ce i
	var cf, dK, dL, dM, dN i
	var dO, dP, dQ, dR, dS, dT, dU d
	var aa, cg, q j
	_ = cA
	ab = 0
	ch = m.G0
	c = ch - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = ab
	*I(p.Add(a, v(u(c))+80)) = c + 84
	*I(p.Add(a, v(u(c))+72)) = 9
	*B(p.Add(a, v(u(c))+76)) = b(ab)
	*J(p.Add(a, v(u(c))+64)) = 1
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	bb = *I(p.Add(a, v(u(l0))+160))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 536, 4)))
	aF = m.T0[ck].(func(*base.Module, i, i) i)(m, bb, ab)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if ci != 1 {
		goto z
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 152, 4)))
	bd = m.T0[cm].(func(*base.Module, i, i) i)(m, aF, c+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(l0))+160))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 536, 4)))
	cq = m.T0[cp].(func(*base.Module, i, i) i)(m, be, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 106, 1))))
	if cs == 0 {
		goto A
	}
B:
	q = -1
b:
	m.G0 = c + 128
	return q
a:
	return 0
h:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	bg = *I(p.Add(a, v(u(l0))+160))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 532, 4)))
	bh = m.T0[cE].(func(*base.Module, i) i)(m, bg)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cC != 0 {
		goto C
	}
	if 2 <= u(bh) {
		goto D
	}
d:
	q = 0
	goto b
A:
	cA = Fn52025(m, bd, c+120)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e = bd
	goto h
z:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 128, 4)))
	dO = m.T0[ct].(func(*base.Module, i) d)(m, aF)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = dO
	bf = *I(p.Add(a, v(u(l0))+160))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 536, 4)))
	cx = m.T0[cw].(func(*base.Module, i, i) i)(m, bf, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 106, 1))))
	if cz != 0 {
		goto B
	}
	e = ab
	goto h
D:
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	a2 = 1
	aa = 0
E:
	bU = *I(p.Add(a, v(u(l0))+160))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 536, 4)))
	f = m.T0[dd].(func(*base.Module, i, i) i)(m, bU, a2)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = i(*B(p.Add(a, v(u(l0))+164)))
	if df != 1 {
		goto i
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 84, 4)))
	di = m.T0[dh].(func(*base.Module, i) i)(m, f)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 4 {
		goto F
	}
	dk = *I(p.Add(a, u(f)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 84, 4)))
	dm = m.T0[dl].(func(*base.Module, i) i)(m, f)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 2 {
		goto i
	}
F:
	bV = 0
	*I(p.Add(a, v(u(c))+28)) = bV
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(bV)
	*J(p.Add(a, v(u(c))+8)) = 1
	do = *I(p.Add(a, u(f)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 152, 4)))
	U = m.T0[dp].(func(*base.Module, i, i) i)(m, f, c+8)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if dr != 0 {
		goto c
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 1))))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if bW == bX {
		goto G
	}
	if u(bX) < u(bW) {
		goto c
	}
	q = aa
	goto b
C:
	bi = bh + -2
	if bi != 0 {
		goto H
	}
	aS = 0
I:
	cW = *I(p.Add(a, v(u(l0))+168))
	ao = cW + aS*72
	if e == 0 {
		goto j
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cX != 4 {
		goto j
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 28, 1))))
	if bC == bD {
		goto J
	}
	if u(bD) < u(bC) {
		goto d
	}
k:
	q = base.I64_extend_i32_u(aS + 1)
	goto b
H:
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	aG = bi
	aH = 0
K:
	cG = *I(p.Add(a, v(u(l0))+168))
	bj = 1
	aI = i(u(aH+aG+bj) >> (uint(bj) % 32))
	ac = cG + aI*72
	if e == 0 {
		goto l
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if cH != 4 {
		goto l
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if bk != bl {
		goto L
	}
	ad = ac + 16
	cI = *I(p.Add(a, v(u(e))+4))
	ae = 8
	af = 9
	cJ = base.I32_div_s(cI+ae, af)
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	cL = base.I32_div_s(cK+ae, af)
	bm = *I(p.Add(a, u(e)))
	bn = base.I32_div_s(bm+ae, af)
	bo = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	bp = *I(p.Add(a, u(ad)))
	bq = base.I32_div_s(bp+ae, af)
	aJ = K + bq<<(uint(bo)%32)
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if cM != 0 {
		g = K
		aK = bq
		goto M
	}
	if bp < 1 {
		ag = K
		goto m
	}
	r = K + 4
N:
	if u(aJ) <= u(r) {
		ag = r
		goto m
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if cN == 0 {
		r = r + 4
		goto N
	}
	ag = r
m:
	g = ag
	aK = (aJ - ag) >> 2
M:
	aL = H + bn<<(uint(bo)%32)
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if cO != 0 {
		aM = bn
		h = H
		goto O
	}
	if bm < 1 {
		ah = H
		goto n
	}
	s = H + 4
P:
	if u(aL) <= u(s) {
		ah = s
		goto n
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if cP == 0 {
		s = s + 4
		goto P
	}
	ah = s
n:
	aM = (aL - ah) >> 2
	h = ah
O:
	if aM <= aK {
		goto Q
	}
	aQ = 1
o:
	bz = aQ
R:
	cV = i(*B(p.Add(a, v(u(ad))+12)))
	if cV == bz {
		goto S
	}
	bA = -1
T:
	bB = bA
U:
	am = base.B2i32(bB < 1)
p:
	if am != 0 {
		goto V
	}
	aR = aH
W:
	if am != 0 {
		goto X
	}
	an = aI + -1
Y:
	if aR != an {
		aG = an
		aH = aR
		goto K
	}
	aS = an
	goto I
l:
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	am = base.F64_le(dQ, dP)
	goto p
L:
	am = base.B2i32(u(bl) < u(bk))
	goto p
Q:
	if aM != aK {
		goto q
	}
	aN = cL<<2 + -4
Z:
	t = aJ + aN
	br = base.B2i32(u(t) < u(g))
	if u(t) < u(g) {
		goto aa
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cQ == 0 {
		aN = aN + -4
		goto Z
	}
aa:
	aO = cJ<<2 + -4
ab:
	w = aL + aO
	bs = base.B2i32(u(w) < u(h))
	if u(w) < u(h) {
		goto ac
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cR == 0 {
		aO = aO + -4
		goto ab
	}
ac:
	if u(g) <= u(t) {
		goto ad
	}
	aj = g
	ak = h
	al = br
	O = bs
e:
	if al != 0 {
		goto ae
	}
	if O != 0 {
		goto q
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bx = aj
	by = cT
af:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	aQ = base.B2i32(cU < by)
	goto o
q:
	bz = 0
	goto R
ae:
	if O != 0 {
		goto ag
	}
	aQ = 1
	goto o
ad:
	if u(w) < u(h) {
		aj = g
		ak = h
		al = br
		O = bs
		goto e
	}
	ai = g
	aP = h
ah:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if cS != bt {
		bx = ai
		by = bt
		goto af
	}
	bu = 4
	L = aP + bu
	bv = base.B2i32(u(w) < u(L))
	N = ai + bu
	bw = base.B2i32(u(t) < u(N))
	if u(t) < u(N) {
		aj = N
		ak = L
		al = bw
		O = bv
		goto e
	}
	if u(L) <= u(w) {
		ai = N
		aP = L
		goto ah
	}
	aj = N
	ak = L
	al = bw
	O = bv
	goto e
ag:
	bB = 0
	goto U
S:
	bA = 1
	goto T
V:
	aR = aI
	goto W
X:
	an = aG
	goto Y
j:
	dR = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	dS = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	if base.F64_lt(dR, dS) != 0 {
		goto d
	}
	goto k
J:
	aT = ao + 16
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	ap = 8
	aq = 9
	cZ = base.I32_div_s(cY+ap, aq)
	c0 = *I(p.Add(a, v(u(e))+4))
	c1 = base.I32_div_s(c0+ap, aq)
	bE = *I(p.Add(a, u(aT)))
	bF = base.I32_div_s(bE+ap, aq)
	bG = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bH = *I(p.Add(a, u(e)))
	bI = base.I32_div_s(bH+ap, aq)
	aU = Q + bI<<(uint(bG)%32)
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if c2 != 0 {
		k = Q
		aV = bI
		goto ai
	}
	if bH < 1 {
		ar = Q
		goto r
	}
	x = Q + 4
aj:
	if u(aU) <= u(x) {
		ar = x
		goto r
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if c3 == 0 {
		x = x + 4
		goto aj
	}
	ar = x
r:
	k = ar
	aV = (aU - ar) >> 2
ai:
	aW = P + bF<<(uint(bG)%32)
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if c4 != 0 {
		aX = bF
		l = P
		goto ak
	}
	if bE < 1 {
		as = P
		goto s
	}
	y = P + 4
al:
	if u(aW) <= u(y) {
		as = y
		goto s
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if c5 == 0 {
		y = y + 4
		goto al
	}
	as = y
s:
	aX = (aW - as) >> 2
	l = as
ak:
	if aX <= aV {
		goto am
	}
	a1 = 1
t:
	bR = a1
an:
	db = i(*B(p.Add(a, v(u(e))+12)))
	if db == bR {
		goto ao
	}
	bS = -1
ap:
	bT = bS
aq:
	if bT < 0 {
		goto d
	}
	goto k
am:
	if aX != aV {
		goto u
	}
	aY = c1<<2 + -4
ar:
	z = aU + aY
	bJ = base.B2i32(u(z) < u(k))
	if u(z) < u(k) {
		goto as
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if c6 == 0 {
		aY = aY + -4
		goto ar
	}
as:
	aZ = cZ<<2 + -4
at:
	A = aW + aZ
	bK = base.B2i32(u(A) < u(l))
	if u(A) < u(l) {
		goto au
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if c7 == 0 {
		aZ = aZ + -4
		goto at
	}
au:
	if u(k) <= u(z) {
		goto av
	}
	au = k
	av = l
	aw = bJ
	T = bK
f:
	if aw != 0 {
		goto aw
	}
	if T != 0 {
		goto u
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bP = au
	bQ = c9
ax:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	a1 = base.B2i32(da < bQ)
	goto t
u:
	bR = 0
	goto an
aw:
	if T != 0 {
		goto ay
	}
	a1 = 1
	goto t
av:
	if u(A) < u(l) {
		au = k
		av = l
		aw = bJ
		T = bK
		goto f
	}
	at = k
	a0 = l
az:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if c8 != bL {
		bP = at
		bQ = bL
		goto ax
	}
	bM = 4
	R = a0 + bM
	bN = base.B2i32(u(A) < u(R))
	S = at + bM
	bO = base.B2i32(u(z) < u(S))
	if u(z) < u(S) {
		au = S
		av = R
		aw = bO
		T = bN
		goto f
	}
	if u(R) <= u(A) {
		at = S
		a0 = R
		goto az
	}
	au = S
	av = R
	aw = bO
	T = bN
	goto f
ay:
	bT = 0
	goto aq
ao:
	bS = 1
	goto ap
c:
	cg = aa + 1
	ce = a2 + 1
	cf = *I(p.Add(a, v(u(l0))+160))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 532, 4)))
	dM = m.T0[dL].(func(*base.Module, i) i)(m, cf)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if u(ce) < u(dM) {
		a2 = ce
		aa = cg
		goto E
	}
	q = cg
	goto b
i:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 128, 4)))
	dU = m.T0[dH].(func(*base.Module, i) d)(m, f)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if dJ != 0 {
		goto c
	}
	if base.F64_gt(dU, dT) != 0 {
		q = aa
		goto b
	}
	goto c
G:
	ds = *I(p.Add(a, v(u(e))+4))
	ax = 8
	ay = 9
	dt = base.I32_div_s(ds+ax, ay)
	du = *I(p.Add(a, v(u(U))+4))
	dv = base.I32_div_s(du+ax, ay)
	bY = *I(p.Add(a, u(e)))
	bZ = base.I32_div_s(bY+ax, ay)
	b0 = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	b1 = *I(p.Add(a, u(U)))
	b2 = base.I32_div_s(b1+ax, ay)
	a3 = W + b2<<(uint(b0)%32)
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if dw != 0 {
		n = W
		a4 = b2
		goto aA
	}
	if b1 < 1 {
		az = W
		goto v
	}
	C = W + 4
aB:
	if u(a3) <= u(C) {
		az = C
		goto v
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if dx == 0 {
		C = C + 4
		goto aB
	}
	az = C
v:
	n = az
	a4 = (a3 - az) >> 2
aA:
	a5 = V + bZ<<(uint(b0)%32)
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if dy != 0 {
		a6 = bZ
		o = V
		goto aC
	}
	if bY < 1 {
		aA = V
		goto w
	}
	E = V + 4
aD:
	if u(a5) <= u(E) {
		aA = E
		goto w
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if dz == 0 {
		E = E + 4
		goto aD
	}
	aA = E
w:
	a6 = (a5 - aA) >> 2
	o = aA
aC:
	if a6 <= a4 {
		goto aE
	}
	ba = 1
x:
	cb = ba
aF:
	dF = i(*B(p.Add(a, v(u(U))+12)))
	if dF == cb {
		goto aG
	}
	cc = -1
aH:
	cd = cc
aI:
	if cd < 1 {
		goto c
	}
	q = aa
	goto b
aE:
	if a6 != a4 {
		goto y
	}
	a7 = dv<<2 + -4
aJ:
	F = a3 + a7
	b3 = base.B2i32(u(F) < u(n))
	if u(F) < u(n) {
		goto aK
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if dA == 0 {
		a7 = a7 + -4
		goto aJ
	}
aK:
	a8 = dt<<2 + -4
aL:
	G = a5 + a8
	b4 = base.B2i32(u(G) < u(o))
	if u(G) < u(o) {
		goto aM
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if dB == 0 {
		a8 = a8 + -4
		goto aL
	}
aM:
	if u(n) <= u(F) {
		goto aN
	}
	aC = n
	aD = o
	aE = b3
	Z = b4
g:
	if aE != 0 {
		goto aO
	}
	if Z != 0 {
		goto y
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	b9 = aC
	ca = dD
aP:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	ba = base.B2i32(dE < ca)
	goto x
y:
	cb = 0
	goto aF
aO:
	if Z != 0 {
		goto aQ
	}
	ba = 1
	goto x
aN:
	if u(G) < u(o) {
		aC = n
		aD = o
		aE = b3
		Z = b4
		goto g
	}
	aB = n
	a9 = o
aR:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if dC != b5 {
		b9 = aB
		ca = b5
		goto aP
	}
	b6 = 4
	X = a9 + b6
	b7 = base.B2i32(u(G) < u(X))
	Y = aB + b6
	b8 = base.B2i32(u(F) < u(Y))
	if u(F) < u(Y) {
		aC = Y
		aD = X
		aE = b8
		Z = b7
		goto g
	}
	if u(X) <= u(G) {
		aB = Y
		a9 = X
		goto aR
	}
	aC = Y
	aD = X
	aE = b8
	Z = b7
	goto g
aQ:
	cd = 0
	goto aI
aG:
	cc = 1
	goto aH
}
func Fn14568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aj, ak, l, w, x, al, y, z, n, aV, aW, aX, am, an, ao i
	var h, o, A, C, d, D, aY, ap, aZ, a0, a1, aq, a2, ar, a3, a4 i
	var as, a5, at, a6, au, av, aw, ax, E, F, G, K, ay, L, N, O i
	var P, az, aA, Q, R, q, S, a7, aB, a8, r, a9, T, ba, bb, e i
	var bc, s, bd, U, V, be, bf, W, aC, bg, j, X, aD, aE, aF, Y i
	var aG, aH, Z, aI, bh, bi, aJ, aK, bj, aa, ab, ac, aL, aM, aN, k i
	var g, f, ad, bk, aO, bl, ae, aP, aQ, bm, bn, bo, bp, af, ag, aR i
	var aS, aT, aU, bq, ah, ai, t i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if aj == c {
		aA = c
		Q = c
		R = c
		q = c
		goto d
	}
	ak = *I(p.Add(a, v(u(l0))+8))
	l = 0
	w = l
	x = l
	al = l
	y = l
	z = ak
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1688, 1))))
	aW = Fn14569(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto g
	}
	ah = 0
	ai = 5
e:
	*I(p.Add(a, u(l1))) = ai
	t = ah
b:
	return t
d:
	if q|R == 0 {
		t = c
		goto b
	}
	*I(p.Add(a, u(l3))) = aA
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if S != 0 {
		goto h
	}
	a7 = m.G1
	aB = a7 + 380
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	T = *I(p.Add(a, v(u(r))+4))
	if u(a9-T) < 24 {
		goto i
	}
	*I(p.Add(a, v(u(r))+4)) = T + 24
	e = T
j:
	bc = *I(p.Add(a, u(aB)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	U = *I(p.Add(a, v(u(s))+4))
	V = q << 4
	if u(bd-U) < u(V) {
		goto k
	}
	*I(p.Add(a, v(u(s))+4)) = U + V
	W = U
l:
	if e == 0 {
		t = c
		goto b
	}
	if W == 0 {
		t = c
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 1))) = b(aC)
	*J(p.Add(a, u(e))) = base.I64_extend_i32_u(q)<<32 | base.I64_extend_i32_u(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = aC
	*I(p.Add(a, v(u(l0))+88)) = e
	j = e
m:
	X = i(u(R+7) >> 3)
	aD = Q + X
	if u(aD) < u(Q) {
		goto n
	}
	aE = aD
o:
	*I(p.Add(a, u(l2))) = aE
	aF = *I(p.Add(a, v(u(l0))+12))
	if aF == 0 {
		goto p
	}
	Y = *I(p.Add(a, v(u(l0))+8))
	aG = aF << 2
	aH = 0
	Z = Y
	aI = aG
q:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 1688, 1))))
	aJ = aH + bi
	aK = aI + -4
	if aK != 0 {
		aH = aJ
		Z = Z + 4
		aI = aK
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4))) = X
	bj = *I(p.Add(a, u(j)))
	aa = aJ
	ab = Y
	ac = bj
r:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN == 0 {
		aS = aa
		aT = ac
		goto s
	}
	k = aa
	g = aN
	f = ac
	ad = aM + 4
t:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 348, 4)))
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 2))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk+i(u(aO)>>3))), 0, 1))))
	if i(u(bl)>>(uint(aO&7)%32))&1 == 0 {
		af = k
		ag = f
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
	ae = *I(p.Add(a, v(u(g))+12))
	if ae != 0 {
		goto v
	}
	aP = 0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = aP
	if ae != 0 {
		goto x
	}
	aQ = 0
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aQ)
	bm = *I(p.Add(a, u(g)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 296, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+8)) = bo
	af = k + base.B2i32(ae != 0)
	ag = f + 16
u:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if aR != 0 {
		k = af
		g = aR
		f = ag
		ad = ad + 4
		goto t
	}
	aS = af
	aT = ag
s:
	aU = ab + 4
	if aU != Y+aG {
		aa = aS
		ab = aU
		ac = aT
		goto r
	}
	bq = *I(p.Add(a, v(u(l0))+88))
	ah = bq
	ai = 1
	goto e
z:
	aA = L
	Q = N
	R = O
	q = P
	goto d
g:
	am = al + aV
	an = *I(p.Add(a, v(u(n))+48))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if ao == 0 {
		L = w
		N = x
		O = am
		P = y
		goto A
	}
	h = w
	o = x
	A = am
	C = y
	d = ao
	D = an + 4
B:
	aY = *I(p.Add(a, v(u(n))+348))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+i(u(ap)>>3))), 0, 1))))
	if i(u(aZ)>>(uint(ap&7)%32))&1 == 0 {
		E = h
		F = o
		G = A
		K = C
		goto C
	}
	a0 = *I(p.Add(a, u(d)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 296, 4)))
	aq = m.T0[a1].(func(*base.Module, i) i)(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ar = o + aq
	a3 = *I(p.Add(a, u(d)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 168, 4)))
	as = m.T0[a4].(func(*base.Module, i) i)(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(d))+12))
	if at != 0 {
		goto c
	}
	if u(as+-253) < 2 {
		goto c
	}
	if as == 15 {
		goto c
	}
	a6 = i(*B(p.Add(a, v(u(d))+100)))
	if a6&16 == 0 {
		aw = h
		goto D
	}
c:
	au = h + aq
	if u(au) < u(h) {
		goto E
	}
	av = au
F:
	aw = av
D:
	if u(ar) < u(o) {
		goto G
	}
	ax = ar
H:
	E = aw
	F = ax
	G = A + base.B2i32(at != 0)
	K = C + 1
C:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if ay != 0 {
		h = E
		o = F
		A = G
		C = K
		d = ay
		D = D + 4
		goto B
	}
	L = E
	N = F
	O = G
	P = K
A:
	az = z + 4
	if az != ak+aj<<2 {
		w = L
		x = N
		al = O
		y = P
		z = az
		goto f
	}
	goto z
a:
	return 0
E:
	av = -1
	goto F
G:
	ax = -1
	goto H
h:
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 1))) = b(bg)
	j = S
	goto m
i:
	ba = Fn52150(m, r, 24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = ba
	goto j
k:
	be = Fn52150(m, s, V)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	W = be
	goto l
n:
	aE = -1
	goto o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4))) = X
	ah = j
	ai = 1
	goto e
v:
	aP = i(u(k) >> 3)
	goto w
x:
	aQ = i(1) << (uint(k&7) % 32)
	goto y
}
func Fn17252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, at, au, av, aw, ax, O, s, ay, P, az, aA, aB, aC, aD, Q i
	var t, aE, w, aF, aG, aH, aI, aJ, aK, R, aL, aM, c, x, aN, y i
	var aO, S, aP, aQ, z, aR, aS, aT, aU, aV, aW, aX, k, T, U, aY i
	var A, V, C, aZ, e, a0, W, a1, a2, X, D, Y, Z, aa, E, a3 i
	var ab, a4, a5, l, a6, a7, a8, a9, ba, bb, bc, bd, ac, be, bf, f i
	var F, bg, bh, n, o, ad, bi, ae, G, af, bj, bk, ag, ah, bl, bm i
	var bn, g, bo, bp, bq, br, ai, bs, bt, aj, H, bu, ak, bv, bw, bx i
	var al, by, bz, bA, am, bB, bC, bD, K i
	var bE, q, bF, h, an, L, bG, bH, d, bI, r, ao, ap, bJ, aq, ar j
	var as j
	N = 1
	at = Fn17253(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		K = N
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if av != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aw != 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	O = ax + 160
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if s == 0 {
		goto m
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 80, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i) i)(m, P, l1, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		O = s
		goto l
	}
	K = N
e:
	return K
f:
	return 1
a:
	return 0
b:
	aL = *I(p.Add(a, v(u(l0))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 472, 4)))
	if aM == 0 {
		goto n
	}
	return 0
m:
	aD = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 160, 4)))
	if Q == 0 {
		goto b
	}
	t = Q
o:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 416, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i) i)(m, w, aF)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn17254(m, l0, w, base.B2i32(aI == 2))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = *I(p.Add(a, u(t)))
	if R != 0 {
		t = R
		goto o
	}
	goto b
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 0
	bE = *J(p.Add(a, v(u(l0))+48))
	c = l0
	x = l1
	q = bE
g:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if aN != 0 {
		goto p
	}
	g = 0
	r = q
h:
	bo = *I(p.Add(a, v(u(c))+4))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 336, 4)))
	Fn17256(m, c, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(c))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 568, 4)))
	if ai == 0 {
		goto q
	}
	Fn17257(m, c, ai, 0, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
q:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, v(u(c))+56)) = 0
	bt = *I(p.Add(a, v(u(c))+36))
	if u(bt) <= u(g) {
		ar = ao
		goto r
	}
	aj = g
	H = g << 2
	ap = ao
s:
	bu = *I(p.Add(a, v(u(c))+32))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bu+H)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 188, 4)))
	bJ = m.T0[bw].(func(*base.Module, i) j)(m, ak)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aq = bJ | ap
	al = aj + 1
	by = *I(p.Add(a, v(u(c))+36))
	if u(al) < u(by) {
		aj = al
		H = H + 4
		ap = aq
		goto s
	}
	ar = aq
r:
	as = ar & 2305843009213693951
	if as == 0 {
		goto t
	}
	bz = Fn17253(m, c, x)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto f
	}
	q = r & (as ^ -1)
	goto g
u:
	K = am ^ 1
	goto e
p:
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	h = q
	y = 0
v:
	aO = *I(p.Add(a, v(u(c))+32))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aO+y<<2)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 280, 4)))
	z = m.T0[aQ].(func(*base.Module, i) i)(m, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 116, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 1 {
		d = h
		goto c
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 156, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 220, 4)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	if an&h != 0 {
		d = h
		goto c
	}
	L = an | h
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 372, 4)))
	if aY == 0 {
		d = L
		goto c
	}
	A = T
	V = U
	C = 0
w:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	e = aZ + C*112
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if a0&1 == 0 {
		ae = A
		G = V
		goto x
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if W == 0 {
		goto i
	}
	a1 = *I(p.Add(a, v(u(c))+36))
	if a1 != 0 {
		goto y
	}
	n = W
	o = 0
d:
	if o == n {
		goto i
	}
	ad = *I(p.Add(a, v(u(k))+100))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = ad
	G = bi
x:
	af = C + 1
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 372, 4)))
	if u(af) < u(bj) {
		A = ae
		V = G
		C = af
		goto w
	}
	d = L
c:
	ag = y + 1
	ah = *I(p.Add(a, v(u(c))+36))
	if u(ag) < u(ah) {
		h = d
		y = ag
		goto v
	}
	bI = *J(p.Add(a, v(u(c))+48))
	if bF == bI {
		g = ah
		r = d
		goto h
	}
	bl = Fn17253(m, c, x)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto f
	}
	bn = *I(p.Add(a, v(u(c))+36))
	g = bn
	r = d
	goto h
i:
	bG = *J(p.Add(a, v(u(c))+48))
	bH = *J(p.Add(a, v(u(k))+48))
	*J(p.Add(a, v(u(c))+48)) = bG | bH
	Fn17255(m, c, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = L
	goto c
y:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	X = a2
	D = 0
z:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = 0
	aa = Z
	E = Z
A:
	a3 = *I(p.Add(a, v(u(c))+32))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a3+E)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 280, 4)))
	l = m.T0[a5].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 116, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 1 {
		goto j
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4)))
	if bb != Y {
		goto j
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	if bc == 0 {
		goto k
	}
	bd = *I(p.Add(a, v(u(l))+84))
	if bd == 5 {
		goto k
	}
j:
	ac = aa + 1
	be = *I(p.Add(a, v(u(c))+36))
	if u(ac) < u(be) {
		aa = ac
		E = E + 4
		goto A
	}
	bf = *I(p.Add(a, v(u(e))+12))
	n = bf
	o = D
	goto d
B:
	n = F
	o = f
	goto d
k:
	f = D + 1
	F = *I(p.Add(a, v(u(e))+12))
	if u(F) <= u(f) {
		n = F
		o = f
		goto d
	}
	bg = *I(p.Add(a, v(u(e))+52))
	bh = *I(p.Add(a, v(u(c))+36))
	if bh != 0 {
		X = bg + f*24
		D = f
		goto z
	}
	goto B
t:
	am = i(*B(p.Add(a, v(u(c))+8)))
	if am != 0 {
		goto C
	}
	bB = 1
	*B(p.Add(a, v(u(c))+8)) = b(bB)
	bC = Fn17253(m, c, x)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		q = r
		goto g
	}
C:
	goto u
}
func Fn17649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, bd, A, c, be, al, o, bf, am, an, ao, C, bg, bh, bi, d i
	var D, bj, ap, aq, ar, E, bk, bl, F, q, bm, as, at, r, G, bn i
	var bo, bp, e, H, bq, au, av, br, l, aw, ax, j, J, bs, bt, bu i
	var ay, bv, az, aA, K, aB, f, s, L, n, t, aC, N, k, bw, bx i
	var w, aD, by, bz, O, bA, bB, g, aE, bC, aF, aG, bD, aH, bE, P i
	var h, bF, aI, aJ, aK, bG, x, aL, bH, y, Q, bI, bJ, bK, z, R i
	var bL, aM, aN, aO, aP, bM, S, bN, bO, bP, T, bQ, aQ, aR, U, bR i
	var V, W, aS, bS, aT, X, bT, Y, aU, Z, aV, bU, aW, aa, bV, ab i
	var aX, ac, aY, bW, aZ, ad, bX, ae, a0, a1, a2, bY, a3, bZ, af, b0 i
	var a4, a5, ag, b1, ah, ai, a6, b2, a7, aj, b3, ak, a8, a9, ba, b4 i
	var bb, b5 i
	_ = bc
	bc = Fn17650(m, l0, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto k
	}
	A = 0
	if l2 == A {
		d = A
		goto e
	}
	c = 0
l:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	if be == 58 {
		goto m
	}
	al = c + 1
	if l2 != al {
		c = al
		goto l
	}
f:
	d = 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D == 0 {
		ap = A
		goto n
	}
	bj = Fn9478(m, D)
	a = m.M
	ap = bj
n:
	aq = D + ap
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = aq + 1
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 1, 1))) = b(ar)
	if u(l2+-1) <= u(d) {
		goto b
	}
	E = l1 + d
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bk != 47 {
		goto b
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+1)), 0, 1))))
	if bl != 47 {
		goto b
	}
	F = d + 2
	if u(l2) <= u(F) {
		r = F
		goto g
	}
	q = F
o:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))))
	as = bm + -35
	if 28 < u(as) {
		goto p
	}
	if i(1)<<(uint(as)%32)&268439553 != 0 {
		r = q
		goto g
	}
p:
	at = q + 1
	if l2 != at {
		q = at
		goto o
	}
	r = l2
g:
	G = r - d
	if G == 0 {
		goto q
	}
	bn = *I(p.Add(a, v(u(l0))+12))
	base.MemoryCopy(m, bn, E, G)
q:
	bo = *I(p.Add(a, v(u(l0))+12))
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bo+G)), 0, 1))) = b(bp)
	e = r
r:
	H = *I(p.Add(a, v(u(l0))+12))
	if H == 0 {
		au = ar
		goto s
	}
	bq = Fn9478(m, H)
	a = m.M
	au = bq
s:
	av = H + au
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = av + 1
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))) = b(br)
	if u(l2) <= u(e) {
		goto h
	}
	l = e
t:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))))
	if aw == 35 {
		j = l
		goto i
	}
	if aw == 63 {
		j = l
		goto i
	}
	ax = l + 1
	if l2 != ax {
		l = ax
		goto t
	}
	j = l2
i:
	if j == e {
		goto h
	}
	J = j - e
	if J == 0 {
		goto u
	}
	bs = *I(p.Add(a, v(u(l0))+16))
	base.MemoryCopy(m, bs, l1+e, J)
u:
	bt = *I(p.Add(a, v(u(l0))+16))
	bu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bt+J)), 0, 1))) = b(bu)
	ay = *I(p.Add(a, v(u(l0))+16))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bv != 47 {
		P = ay
		h = j
		goto v
	}
	az = 0
	aA = *I(p.Add(a, v(u(l0))+16))
	K = Fn9478(m, aA)
	a = m.M
	if K == az {
		aF = az
		aG = aA
		goto w
	}
	aB = 0
	f = aB
	s = aB
x:
	L = *I(p.Add(a, v(u(l0))+16))
	n = L + s
	t = 0
y:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+t)), 0, 1))))
	if aC == 47 {
		k = t
		goto z
	}
	N = t + 1
	if u(s+N) < u(K) {
		t = N
		goto y
	}
	k = N
z:
	switch k + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
c:
	if k == 0 {
		goto C
	}
	base.MemoryCopy(m, L+f, n, k)
C:
	O = k + f
	if aC != 47 {
		g = O
		goto a
	}
	bA = *I(p.Add(a, v(u(l0))+16))
	bB = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(bA+O)), 0, 1))) = b(bB)
	g = O + 1
a:
	aE = s + k + 1
	if u(aE) < u(K) {
		f = g
		s = aE
		goto x
	}
	bC = *I(p.Add(a, v(u(l0))+16))
	aF = g
	aG = bC
w:
	bD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aG+aF)), 0, 1))) = b(bD)
	aH = j
D:
	bE = *I(p.Add(a, v(u(l0))+16))
	P = bE
	h = aH
v:
	bF = Fn9478(m, P)
	a = m.M
	aI = P + bF
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = aI + 1
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 1, 1))) = b(aJ)
	if u(l2) <= u(h) {
		goto d
	}
	aK = l1 + h
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if bG != 63 {
		goto d
	}
	x = h
E:
	if l2+-1 != x {
		goto F
	}
	y = l2
G:
	if y == h {
		goto d
	}
	Q = y - h
	if Q == 0 {
		goto H
	}
	bI = *I(p.Add(a, v(u(l0))+20))
	base.MemoryCopy(m, bI, aK, Q)
H:
	bJ = *I(p.Add(a, v(u(l0))+20))
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bJ+Q)), 0, 1))) = b(bK)
	z = y
I:
	R = *I(p.Add(a, v(u(l0))+20))
	if R == 0 {
		aM = aJ
		goto J
	}
	bL = Fn9478(m, R)
	a = m.M
	aM = bL
J:
	aN = R + aM
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = aN + 1
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 1, 1))) = b(aO)
	if u(l2) <= u(z) {
		goto j
	}
	aP = l1 + z
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bM != 35 {
		goto j
	}
	S = l2 - z
	if S == 0 {
		goto K
	}
	bN = *I(p.Add(a, v(u(l0))+24))
	base.MemoryCopy(m, bN, aP, S)
K:
	bO = *I(p.Add(a, v(u(l0))+24))
	bP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bO+S)), 0, 1))) = b(bP)
j:
	T = *I(p.Add(a, v(u(l0))+24))
	if T == 0 {
		aQ = aO
		goto L
	}
	bQ = Fn9478(m, T)
	a = m.M
	aQ = bQ
L:
	*I(p.Add(a, v(u(l0))+4)) = T + aQ + 1
	aR = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, v(u(l0))+8))
	if U != 0 {
		goto M
	}
	V = 0
N:
	if V == 0 {
		goto O
	}
	base.MemoryCopy(m, aR, U, V)
O:
	W = 0
	aS = *I(p.Add(a, v(u(l0))+8))
	if aS == W {
		aT = W
		goto P
	}
	bS = Fn9478(m, aS)
	a = m.M
	aT = bS
P:
	X = *I(p.Add(a, v(u(l0))+12))
	if X == 0 {
		Y = W
		goto Q
	}
	bT = Fn9478(m, X)
	a = m.M
	Y = bT
Q:
	aU = aR + aT
	if Y == 0 {
		goto R
	}
	base.MemoryCopy(m, aU, X, Y)
R:
	Z = 0
	aV = *I(p.Add(a, v(u(l0))+12))
	if aV == Z {
		aW = Z
		goto S
	}
	bU = Fn9478(m, aV)
	a = m.M
	aW = bU
S:
	aa = *I(p.Add(a, v(u(l0))+16))
	if aa == 0 {
		ab = Z
		goto T
	}
	bV = Fn9478(m, aa)
	a = m.M
	ab = bV
T:
	aX = aU + aW
	if ab == 0 {
		goto U
	}
	base.MemoryCopy(m, aX, aa, ab)
U:
	ac = 0
	aY = *I(p.Add(a, v(u(l0))+16))
	if aY == ac {
		aZ = ac
		goto V
	}
	bW = Fn9478(m, aY)
	a = m.M
	aZ = bW
V:
	ad = *I(p.Add(a, v(u(l0))+20))
	if ad == 0 {
		ae = ac
		goto W
	}
	bX = Fn9478(m, ad)
	a = m.M
	ae = bX
W:
	a0 = aX + aZ
	if ae == 0 {
		goto X
	}
	base.MemoryCopy(m, a0, ad, ae)
X:
	a1 = 0
	a2 = *I(p.Add(a, v(u(l0))+20))
	if a2 == a1 {
		a3 = a1
		goto Y
	}
	bY = Fn9478(m, a2)
	a = m.M
	a3 = bY
Y:
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a0+a3)), 0, 1))) = b(bZ)
	af = *I(p.Add(a, v(u(l0))+4))
	if af != 0 {
		goto Z
	}
	a4 = 0
aa:
	*I(p.Add(a, u(l0))) = af + a4 + 1
	a5 = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, v(u(l0))+4))
	if ag != 0 {
		goto ab
	}
	ah = 0
ac:
	if ah == 0 {
		goto ad
	}
	base.MemoryCopy(m, a5, ag, ah)
ad:
	ai = 0
	a6 = *I(p.Add(a, v(u(l0))+4))
	if a6 == ai {
		a7 = ai
		goto ae
	}
	b2 = Fn9478(m, a6)
	a = m.M
	a7 = b2
ae:
	aj = *I(p.Add(a, v(u(l0))+24))
	if aj == 0 {
		ak = ai
		goto af
	}
	b3 = Fn9478(m, aj)
	a = m.M
	ak = b3
af:
	a8 = a5 + a7
	if ak == 0 {
		goto ag
	}
	base.MemoryCopy(m, a8, aj, ak)
ag:
	a9 = 0
	ba = *I(p.Add(a, v(u(l0))+24))
	if ba == a9 {
		bb = a9
		goto ah
	}
	b4 = Fn9478(m, ba)
	a = m.M
	bb = b4
ah:
	b5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a8+bb)), 0, 1))) = b(b5)
	return
k:
	return
m:
	if l2 == c {
		goto f
	}
	o = 0
ai:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 1))))
	am = bf + -35
	if 28 < u(am) {
		goto aj
	}
	if i(1)<<(uint(am)%32)&268439553 != 0 {
		ao = o
		goto ak
	}
aj:
	an = o + 1
	if l2 != an {
		o = an
		goto ai
	}
	ao = l2
ak:
	if u(ao) <= u(c) {
		goto f
	}
	C = c + 1
	if C == 0 {
		goto al
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, bg, l1, C)
al:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bh+c+1)), 0, 1))) = b(bi)
	d = C
	goto e
b:
	e = d
	goto r
h:
	aH = e
	goto D
A:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bz == 46 {
		g = f
		goto a
	}
	goto c
B:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bw != 46 {
		goto c
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1)), 0, 1))))
	if bx != 46 {
		goto c
	}
	if u(f) < 2 {
		g = f
		goto a
	}
	w = f
am:
	if w == 1 {
		g = 0
		goto a
	}
	aD = w + -1
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-2+w)), 0, 1))))
	if by != 47 {
		w = aD
		goto am
	}
	g = aD
	goto a
d:
	z = h
	goto I
an:
	y = aL
	goto G
F:
	aL = x + 1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+1+x)), 0, 1))))
	if bH != 35 {
		x = aL
		goto E
	}
	goto an
M:
	bR = Fn9478(m, U)
	a = m.M
	V = bR
	goto N
Z:
	b0 = Fn9478(m, af)
	a = m.M
	a4 = b0
	goto aa
ab:
	b1 = Fn9478(m, ag)
	a = m.M
	ah = b1
	goto ac
}
func Fn18283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, d, an, ao, C, ap, o, aq, ar, as, at, au, D, av, aw, ax i
	var E, ay, az, l, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, aJ, G i
	var H, K, L, aK, N, c, t, O, P, Q, aL, aM, aN, aO, q, aP i
	var R, aQ, aR, aS, e, aT, S, aU, aV, h, aW, aX, aY, aZ, a0, a1 i
	var a2, w, x, r, T, y, a3, V, a4, W, X, a5, a6, Y, Z, n i
	var a7, a8, aa, ab, a9, ba, ac, bb, bc, ad, ae, bd, be, af, bf, bg i
	var g, bh, ag, ah, bi, s, ai, bj, bk, bl, aj, bm, z, f i
	var ak, bn, al, bo, bp, A, bq, br j
	_, _ = aQ, bf
	am = m.G0
	d = am - 592
	m.G0 = d
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if an != 1 {
		goto j
	}
	ao = i(*B(p.Add(a, v(u(l0))+106)))
	if ao != 0 {
		goto k
	}
	C = l0 + 24
l:
	f = C
b:
	m.G0 = d + 592
	return f
j:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	ap = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ap+384)), 0, 4)))
	if ak < 0 {
		goto f
	}
	bn = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 1504, 4))))
	if v(ak) <= v(bn) {
		goto f
	}
	aq = *I(p.Add(a, v(u(l0))+164))
	if aq != 15060140 {
		goto m
	}
	D = 22990
n:
	av = Fn18164(m, l0, o, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = av
	goto b
k:
	C = 0
	goto l
f:
	ax = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 144, 4)))
	l = m.T0[az].(func(*base.Module, i, i) i)(m, E, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l != 0 {
		goto o
	}
	aB = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aB)
	f = 0
	goto b
m:
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 664, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l0)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		D = at
		goto n
	}
a:
	return 0
o:
	aC = i(*B(p.Add(a, v(u(l0))+160)))
	if aC != 0 {
		goto p
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if aD != 0 {
		c = l
		goto g
	}
p:
	F = l0 + 172
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aG = *I(p.Add(a, v(u(l0))+168))
	aH = *I(p.Add(a, v(u(l0))+164))
	aI = Fn28755(m, F, aE, aF, aG, aH, d+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto q
	}
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	H = 0
	if G != H {
		f = H
		goto b
	}
e:
	bk = *I(p.Add(a, v(u(l0))+44))
	bl = i(*B(p.Add(a, v(u(l0))+40)))
	if bl != 1 {
		goto r
	}
	aj = 0
	*I(p.Add(a, v(u(l0))+36)) = aj
	*B(p.Add(a, v(u(l0))+40)) = b(aj)
	bm = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bm)
	a = m.M
r:
	z = 0
	*B(p.Add(a, v(u(l0))+40)) = b(z)
	*I(p.Add(a, v(u(l0))+36)) = z
	*I(p.Add(a, v(u(l0))+28)) = z
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bk
	f = l0 + 24
	goto b
g:
	t = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = t
	al = *J(p.Add(a, v(u(l0))+200))
	if al < 0 {
		s = c
		goto c
	}
	O = *I(p.Add(a, v(u(c))+4))
	P = base.I32_wrap_i64(al)
	if P != 0 {
		goto s
	}
	q = 0
t:
	if u(O) <= u(q) {
		goto u
	}
	aP = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = q
	if aP == 15060140 {
		goto v
	}
	R = 833179
w:
	*I(p.Add(a, v(u(d))+16)) = R
	aQ = Fn9423(m, d+544, 40, 1412604, d+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aS == 0 {
		goto x
	}
	h = c
y:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	aZ = Fn25226(m, d+28, 512, aW, aX, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 540, 4))) = aZ
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1756, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 52, 4)))
	w = 1292
	x = 0
	r = -40
z:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[15]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[16]))), 0, 4)))
	if w < y {
		goto h
	}
	if T+y <= w {
		goto h
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	V = 2
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+(w-y)<<(uint(V)%32)+x<<(uint(V)%32))), 0, 4)))
	X = a4
A:
	*I(p.Add(a, v(u(d))+4)) = d + 28
	*I(p.Add(a, u(d))) = d + 544
	Fn25222(m, o, 1, 1292, X, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+4)) = q
	ai = h
B:
	bj = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bj)
	f = ai
	goto b
q:
	K = 0
	L = Fn13262(m, l0, F, K, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto g
	}
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if N != 0 {
		f = K
		goto b
	}
	goto e
c:
	ai = s
	goto B
s:
	Q = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, t, Q, Q+O, P)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = aN
	goto t
u:
	a6 = *I(p.Add(a, v(u(l0))+164))
	if a6 != 15060140 {
		s = c
		goto c
	}
	A = *J(p.Add(a, v(u(l0))+200))
	Y = *I(p.Add(a, v(u(c))+4))
	if v(A) <= v(base.I64_extend_i32_u(Y)) {
		s = c
		goto c
	}
	bq = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))))
	if v(A) <= v(bq) {
		g = c
		goto d
	}
	Z = base.I32_wrap_i64(A)
	n = l0 + 172
	if c != n {
		goto C
	}
	a7 = *I(p.Add(a, v(u(l0))+184))
	a8 = *I(p.Add(a, v(u(l0))+176))
	aa = a8 + (Z - Y)
	if u(aa) <= u(a7) {
		g = c
		goto d
	}
	ab = 0
	a9 = Fn28751(m, n, aa, ab)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		g = c
		goto d
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac == 0 {
		goto e
	}
	f = ab
	goto b
v:
	R = 752177
	goto w
x:
	e = l0 + 172
	if c == e {
		goto D
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aT != 1 {
		goto E
	}
	S = 0
	*I(p.Add(a, v(u(e))+12)) = S
	*B(p.Add(a, v(u(e))+16)) = b(S)
	aU = *I(p.Add(a, u(e)))
	Fn9058(m, aU)
	a = m.M
	*J(p.Add(a, u(e))) = 0
E:
	aV = 0
	*B(p.Add(a, v(u(e))+16)) = b(aV)
	bo = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = bo
	bp = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(e))+8)) = bp
D:
	h = e
	goto y
F:
	X = 433701
	goto A
h:
	W = r + 4
	if W != 0 {
		x = T + x
		r = W
		goto z
	}
	goto F
d:
	bh = *I(p.Add(a, v(u(l0))+200))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ah = bh - ag
	if ah == 0 {
		goto G
	}
	bi = *I(p.Add(a, u(g)))
	base.MemoryFill(m, bi+ag, i(0), ah)
G:
	br = *J(p.Add(a, v(u(l0))+200))
	*U(p.Add(a, v(u(g))+4)) = u(br)
	s = g
	goto c
C:
	bb = *I(p.Add(a, v(u(l0))+184))
	bc = *I(p.Add(a, v(u(l0))+176))
	ad = bc + Z
	if u(ad) <= u(bb) {
		goto i
	}
	ae = 0
	bd = Fn28751(m, n, ad, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto i
	}
	af = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(af)
	if af == 0 {
		goto e
	}
	f = ae
	goto b
i:
	bf = Fn28758(m, n, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = n
	goto d
}
func Fn20525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, an, c, ao, ap, aq, ar, n, o, d, as, at, A, au, e, f i
	var av, aw, ax, ay, az, C, D, g, aA, E, aB, q, aC, w, aD, F i
	var aE, G, K, aF, aG, L, aH, N, aI, aJ, O, aK, aL, P, aM, aN i
	var aO, aP, l, aQ, aR, Q, aS, R, T, W, aT, aU, aV, aW, aX, aY i
	var X, aZ, a0, a1, a2, a3, a4, a5, Y, a6, a7, r, a8, a9, ba, bb i
	var bc, bd, s, t, Z, aa, ab, be, x, ac, bf, ad, bg, bh, ae, bi i
	var bj, bk, bl, bm, bn i
	var af, bo, bp, bq, ag, y, br, bs, ah, bt, ai, aj, ak, al, am, bu j
	var bv j
	_, _, _, _, _, _ = aq, aC, aJ, aK, aN, aO
	z = 0
	an = m.G0
	c = an - 192
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = 0
	*I(p.Add(a, v(u(c))+168)) = 10212984
	*I(p.Add(a, v(u(c))+172)) = z
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = l0 + 3156
	o = l0 + 3128
	d = c + 140
e:
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	A = m.T0[at].(func(*base.Module, i, i) i)(m, l1, c+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	if A != 1 {
		goto g
	}
	r = 0
c:
	a8 = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	m.T0[a9].(func(*base.Module, i))(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bb {
		goto h
	}
	bc = *I(p.Add(a, v(u(c))+176))
	bd = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
h:
	m.G0 = c + 192
	return r
a:
	bk = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bl {
		goto i
	}
	bm = *I(p.Add(a, v(u(c))+176))
	bn = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	return 0
j:
	ae = *I(p.Add(a, u(d)))
	if ae == 0 {
		goto k
	}
	Fn9058(m, ae)
	a = m.M
	bi = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, bi)
	a = m.M
	bj = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, bj)
	a = m.M
k:
	goto e
b:
	bf = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ad == 0 {
		goto l
	}
	Fn9058(m, ad)
	a = m.M
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn9058(m, bg)
	a = m.M
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, bh)
	a = m.M
l:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
m:
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		goto d
	}
	Z = t + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = 0
	*I(p.Add(a, u(t))) = ab
	be = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = be - Z
	if aa == ab {
		goto d
	}
	x = aa
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	if ac != 0 {
		x = ac
		goto n
	}
d:
	goto j
f:
	az = *I(p.Add(a, v(u(c))+180))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if C < 0 {
		goto o
	}
	D = C
p:
	g = Fn13858(m, l0+4, D+1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 1
	if g == 0 {
		r = E
		goto c
	}
	aB = *I(p.Add(a, v(u(c))+180))
	q = i(*S(p.Add(a, v(u(c))+187)))
	aC = base.B2i32(q < 0)
	if q < 0 {
		goto q
	}
	w = q
r:
	if w == 0 {
		goto s
	}
	aD = *I(p.Add(a, v(u(c))+176))
	if q < 0 {
		goto t
	}
	F = c + 176
u:
	base.MemoryCopy(m, g, F, w)
s:
	aE = *I(p.Add(a, v(u(c))+180))
	G = i(*S(p.Add(a, v(u(c))+187)))
	if G < 0 {
		goto v
	}
	K = G
w:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 1))) = b(aF)
	aG = *I(p.Add(a, v(u(c))+180))
	L = i(*S(p.Add(a, v(u(c))+187)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aH&15 != 0 {
		goto x
	}
	N = 0
	aI = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(N), base.Ui32(i(10))))
	if aI == N {
		goto y
	}
x:
	aJ = Fn9547(m, n, 0)
	a = m.M
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4))) = g
	if L < 0 {
		goto z
	}
	O = L
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4))) = O
	aK = Fn9550(m, n)
	a = m.M
	bo = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(14770832), 8))), base.Ui64(j(1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aL&15 != 0 {
		goto B
	}
	P = 0
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aM == P {
		goto C
	}
B:
	aN = Fn9547(m, o, 0)
	a = m.M
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8))) = bo + 1
	aO = Fn9550(m, o)
	a = m.M
	aP = m.G0
	l = aP - 16
	m.G0 = l
D:
	aQ = Fn9091(m, l, 0)
	a = m.M
	if aQ != 0 {
		goto D
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	bq = *J(p.Add(a, u(l)))
	ag = 0
	*J(p.Add(a, v(u(l0))+v(k[17]))) = ag
	y = bp + bq*1000000
	*J(p.Add(a, v(u(l0))+v(k[18]))) = y
	br = *J(p.Add(a, v(u(l0))+v(k[19])))
	bs = *J(p.Add(a, v(u(l0))+v(k[20])))
	if br|bs == ag {
		goto E
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[19]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[21]))), 0, 8))) = ah
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[20]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[22]))), 0, 8))) = bt
	al = ah
F:
	aR = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aR+544)), 0, 4)))
	if Q == 0 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 2192, 8))) = al
G:
	m.G0 = l + 16
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = am
	*I(p.Add(a, v(u(c))+132)) = -1
	aS = 0
	*H(p.Add(a, v(u(c))+4)) = h(aS)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if R == 0 {
		goto H
	}
	Fn9058(m, R)
	a = m.M
	*I(p.Add(a, u(d))) = 0
H:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if T == 0 {
		goto I
	}
	Fn9058(m, T)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = 0
I:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if W == 0 {
		goto J
	}
	Fn9058(m, W)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
J:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = 12884901889
	aT = 0
	*B(p.Add(a, v(u(c))+164)) = b(aT)
	aU = *I(p.Add(a, v(u(l0))+1032))
	aV = *I(p.Add(a, v(u(l0))+1036))
	aW = Fn25465(m, c+8, l0, aU, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		goto K
	}
	Fn24166(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
L:
	Y = *I(p.Add(a, u(d)))
	if Y == 0 {
		goto M
	}
	Fn9058(m, Y)
	a = m.M
	a6 = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, a6)
	a = m.M
	a7 = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, a7)
	a = m.M
M:
	r = E
	goto c
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = af
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = f
	*I(p.Add(a, v(u(e))+600)) = f
	*I(p.Add(a, v(u(e))+588)) = f
	*B(p.Add(a, v(u(e))+76)) = b(f)
	*I(p.Add(a, v(u(e))+72)) = f
	*H(p.Add(a, v(u(e))+68)) = h(f)
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, l1, 11997)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn24166(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = 1
	goto c
o:
	D = az
	goto p
q:
	w = aB
	goto r
t:
	F = aD
	goto u
v:
	K = aE
	goto w
z:
	O = aG
	goto A
E:
	ai = 1000000
	aj = base.I64_div_u_s(y, ai)
	ak = base.I64_extend32_s(aj)
	*J(p.Add(a, v(u(l0))+v(k[21]))) = ak
	*J(p.Add(a, v(u(l0))+v(k[22]))) = y - aj*ai
	al = ak
	goto F
K:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if X == 0 {
		goto N
	}
	*I(p.Add(a, v(u(c))+172)) = X
N:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = c + 168
	Fn26110(m, l0, c+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(l0))+v(k[23])))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 72, 4)))
	Fn24166(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 != 3 {
		goto m
	}
	*I(p.Add(a, u(c))) = g
	Fn52179(m, 1105, 1561464, 0, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto L
	goto a
}
func Fn21408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c, g, Z, n, C, aa, ab, ac, ad, ae, af, d, ag, D, ah i
	var E, ai, aj, ak, e, F, f, al, am, t, an, ao, ap, aq, ar, as i
	var o, at, au, av, aw, ax, ay, G, K, az, aA, aB, aC, aD, aE, w i
	var aF, aG, q, aH, L, aI, N, aJ, aK, aL, aM, aN, aO, r, O, aP i
	var aQ, x, s, P, y, aR, Q, aS, R, T, aT, aU, aV, aW, aX, aY i
	var aZ, a0, V, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, l i
	var bd, W, X, z, A, be, bf j
	_, _, _, _, _, _ = ap, ar, aH, aK, aM, aT
	Y = m.G0
	c = Y - 64
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	n = *I(p.Add(a, v(u(g))+4))
	C = Z - n
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1168, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 1))))
	if ac != 1 {
		goto h
	}
	if u(C) < 40 {
		goto i
	}
	*I(p.Add(a, v(u(g))+4)) = n + 40
	d = n
j:
	if d == 0 {
		goto d
	}
	ag = *I(p.Add(a, v(u(l0))+1024))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 1168, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 1))))
	if ah == 0 {
		goto k
	}
	bd = *J(p.Add(a, v(u(D))+8))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))) = b(E)
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = E
	*I(p.Add(a, v(u(d))+4)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = bd
	*I(p.Add(a, u(d))) = 10229376
	f = d
l:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = z
	al = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 2))) = h(al)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = z
	am = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = am
	t = Fn9798(m, 128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t == 0 {
		goto m
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ap = Fn14813(m, t, 860631, 78, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(c))+20)) = t
	ar = Fn12335(m, c+32, c+20)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 36, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i, i) i)(m, f, l0, c+32, 5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		l = o
		goto b
	}
	Fn21352(m, c+20, l0, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(c))+24))
	G = i(*S(p.Add(a, v(u(c))+31)))
	if G < 0 {
		goto n
	}
	K = G
o:
	if K != 0 {
		goto p
	}
	*I(p.Add(a, u(c))) = 296524
	Fn52178(m, 1815, 0, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	aA = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aA {
		l = o
		goto b
	}
	aB = *I(p.Add(a, v(u(c))+20))
	aC = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
	l = o
b:
	m.G0 = c + 64
	return l
d:
	l = 1
	goto b
q:
	a6 = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < a6 {
		goto r
	}
	a7 = *I(p.Add(a, v(u(c))+20))
	a8 = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
r:
	if aX != 0 {
		l = o
		goto b
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 44, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = bb
	goto b
k:
	Fn10997(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if u(C) < 32 {
		goto s
	}
	*I(p.Add(a, v(u(g))+4)) = n + 32
	e = n
t:
	if e == 0 {
		goto d
	}
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = X
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(F)
	*I(p.Add(a, u(e))) = 10269440
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = X
	f = e
	goto l
i:
	ad = Fn52150(m, g, 40)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		d = ad
		goto j
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
s:
	ai = Fn52150(m, g, 32)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		e = ai
		goto t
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
e:
	a1 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < a2 {
		goto u
	}
	a3 = *I(p.Add(a, v(u(c))+20))
	a4 = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
p:
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = A
	aD = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 2))) = h(aD)
	*J(p.Add(a, v(u(c))+32)) = A
	aE = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+60)) = aE
	w = Fn9798(m, 128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if w == 0 {
		goto v
	}
	aG = *I(p.Add(a, v(u(c))+20))
	q = i(*S(p.Add(a, v(u(c))+31)))
	aH = base.B2i32(q < 0)
	if q < 0 {
		goto w
	}
	L = c + 20
x:
	aI = *I(p.Add(a, v(u(c))+24))
	if q < 0 {
		goto y
	}
	N = q
z:
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aK = Fn11994(m, w, L, N, aJ, 4, 3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
v:
	*I(p.Add(a, v(u(c))+16)) = w
	aM = Fn12335(m, c+32, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if aO == 0 {
		goto A
	}
	r = 1317
	O = 0
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 52, 4)))
	x = O
	s = -40
B:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[15]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[16]))), 0, 4)))
	if r < y {
		goto f
	}
	if P+y <= r {
		goto f
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	Q = 2
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+(r-y)<<(uint(Q)%32)+x<<(uint(Q)%32))), 0, 4)))
	T = aS
C:
	aT = Fn24115(m, l0, r, O, 1, T, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
A:
	aV = *I(p.Add(a, u(f)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i, i) i)(m, f, l0, c+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	goto q
n:
	K = ay
	goto o
c:
	aZ = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	V = i(u(a0) >> 1)
	*I(p.Add(a, v(u(c))+40)) = V
	*I(p.Add(a, v(u(c))+36)) = V
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto e
w:
	L = aG
	goto x
y:
	N = aI
	goto z
g:
	T = 433701
	goto C
f:
	R = s + 4
	if R != 0 {
		x = P + x
		s = R
		goto B
	}
	goto g
	goto g
}
func Fn22947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, ap, c, aq, ar, w, as, N, at, O, au, av, g, d, P, aw i
	var h, ax, Q, R, k, r, ay, D, x, az, aA, y, aB, T, aC, U i
	var aD, z, aE, V, aF, W, aG, aH, aI, X, s, Y, e, aJ, E, Z i
	var aa, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var ab, aZ, ac, ad, ae, a0, a1, o, af, a2, a3, a4, a5, l, a6, n i
	var A, ag, ah, G, q, a7, ai, C, aj, a8, H, K, a9, L, ak, ba i
	var al, am i
	var bb, bc, bd, be j
	var an, ao f
	_, _, _, _ = as, aB, aE, aQ
	t = 0
	ap = m.G0
	c = ap - 32
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	as = base.B2i32(w < t)
	if w < t {
		goto m
	}
	N = l2
n:
	at = *I(p.Add(a, v(u(l2))+4))
	if w < t {
		goto o
	}
	O = w
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[au].(func(*base.Module, i, i, i, i, i))(m, aq, N, O, c+8, c+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	if d != 0 {
		goto q
	}
	s = t
b:
	Y = l1 + 16
	e = Fn23071(m, Y, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	E = 0
	*I(p.Add(a, u(e))) = E
	*B(p.Add(a, v(u(c))+16)) = b(E)
	*I(p.Add(a, v(u(c))+12)) = Y
	*I(p.Add(a, v(u(c))+8)) = e
	Z = e + 8
	aa = c + 12
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if aK < E {
		goto r
	}
	bb = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = bb
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = aL
s:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = aY
t:
	an = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(ab)
	aZ = *I(p.Add(a, v(u(l1))+20))
	ao = base.F32_convert_i32_u(aZ + ab)
	if d == 0 {
		goto u
	}
	if base.F32_lt(base.F32_mul(an, base.F32_convert_i32_u(d)), ao) == 0 {
		n = d
		A = s
		goto c
	}
u:
	ac = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	ad = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ao, an)))
	if u(ad) < u(ac) {
		goto v
	}
	ae = ad
w:
	Fn23065(m, l1, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto x
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto y
	}
	n = l
	A = (l + -1) & g
c:
	ag = *I(p.Add(a, u(l1)))
	ah = ag + A<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if G != 0 {
		goto z
	}
	q = *I(p.Add(a, v(u(c))+8))
	a7 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = a7
	*I(p.Add(a, v(u(l1))+12)) = q
	*I(p.Add(a, u(ah))) = l1 + 12
	ai = *I(p.Add(a, u(q)))
	if ai == 0 {
		L = q
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = n + -1
	if n&aj != 0 {
		goto A
	}
	H = C & aj
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+H<<2)), 0, 4))) = q
	L = q
e:
	ak = 1
	ba = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ba + ak
	al = L
	am = ak
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(am)
	*I(p.Add(a, u(l0))) = al
	m.G0 = c + 32
	return
m:
	N = ar
	goto n
o:
	O = at
	goto p
a:
	return
q:
	P = base.I32_popcnt(d)
	if 1 < u(P) {
		goto C
	}
	h = (d + -1) & g
g:
	ax = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ax+h<<2)), 0, 4)))
	if Q == 0 {
		s = h
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if R == 0 {
		s = h
		goto b
	}
	k = R
D:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if r == g {
		goto E
	}
	if 1 < u(P) {
		goto F
	}
	D = r & (d + -1)
h:
	if D == h {
		goto i
	}
	s = h
	goto b
C:
	if u(g) < u(d) {
		h = g
		goto g
	}
	aw = base.I32_rem_u_s(g, d)
	h = aw
	goto g
G:
	s = h
	goto b
i:
	X = *I(p.Add(a, u(k)))
	if X != 0 {
		k = X
		goto D
	}
	goto G
E:
	x = 0
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	aB = base.B2i32(y < x)
	if y < x {
		goto H
	}
	T = k + 8
I:
	aC = *I(p.Add(a, v(u(k))+12))
	if y < x {
		goto J
	}
	U = y
K:
	aD = *I(p.Add(a, u(l2)))
	z = i(*S(p.Add(a, v(u(l2))+11)))
	aE = base.B2i32(z < 0)
	if z < 0 {
		goto L
	}
	V = l2
M:
	aF = *I(p.Add(a, v(u(l2))+4))
	if z < 0 {
		goto N
	}
	W = z
O:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i, i) i)(m, az, T, U, V, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		al = k
		am = x
		goto B
	}
	goto i
F:
	if u(r) < u(d) {
		D = r
		goto h
	}
	ay = base.I32_rem_u_s(r, d)
	D = ay
	goto h
H:
	T = aA
	goto I
J:
	U = aC
	goto K
L:
	V = aD
	goto M
N:
	W = aF
	goto O
r:
	aM = *I(p.Add(a, u(l3)))
	aN = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, Z, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto P
	}
	goto s
d:
	aT = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 1))))
	if aU != 1 {
		goto Q
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < aV {
		goto j
	}
	aW = *I(p.Add(a, v(u(e))+8))
	aX = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
j:
	Fn9058(m, e)
	a = m.M
R:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
P:
	aP = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	if aP != 0 {
		m.ExcPending = 1
		goto d
	}
	m.G0 = c
	aQ = Fn9042(m, i(bc))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	goto t
Q:
	if e == 0 {
		goto R
	}
	goto j
x:
	a1 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	af = 0
	*I(p.Add(a, v(u(c))+8)) = af
	if o == af {
		goto k
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 1))))
	if a2 != 1 {
		goto S
	}
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 19, 1))))
	if -1 < a3 {
		goto l
	}
	a4 = *I(p.Add(a, v(u(o))+8))
	a5 = *I(p.Add(a, v(u(o))+16))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
l:
	Fn9058(m, o)
	a = m.M
k:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
v:
	ae = ac
	goto w
S:
	if o == 0 {
		goto k
	}
	goto l
y:
	if !(u(l) <= u(g)) {
		n = l
		A = g
		goto c
	}
	a6 = base.I32_rem_u_s(g, l)
	n = l
	A = a6
	goto c
z:
	K = *I(p.Add(a, v(u(c))+8))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = a9
	*I(p.Add(a, u(G))) = K
	L = K
	goto e
A:
	if u(C) < u(n) {
		H = C
		goto f
	}
	a8 = base.I32_rem_u_s(C, n)
	H = a8
	goto f
}
func Fn23203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, X, g, q, Y, r, Z, c, f, o, x, e, A, aa, ab, ac i
	var C, s, D, y, E, ad, ae, h, af, ag, F, ah, G, ai, aj, ak i
	var t, al, H, am, K, an, ao, L, N, O, ap, z, P, aq, ar, as i
	var Q, at, R, S i
	var l, T, n, U, au, av, aw, V, ax, w, ay, az, aA, W j
	_, _ = ai, aq
	d = 0
	l = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = d
	*B(p.Add(a, v(u(l0))+52)) = b(d)
	*I(p.Add(a, v(u(l0))+48)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+116)) = b(d)
	*B(p.Add(a, v(u(l0))+112)) = b(d)
	*I(p.Add(a, v(u(l0))+108)) = d
	*I(p.Add(a, v(u(l0))+80)) = d
	*B(p.Add(a, v(u(l0))+76)) = b(d)
	q = 14814388
	*I(p.Add(a, v(u(l0))+60)) = q
	*J(p.Add(a, v(u(l0))+92)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = d
	*J(p.Add(a, v(u(l0))+148)) = l
	*B(p.Add(a, v(u(l0))+144)) = b(d)
	*I(p.Add(a, v(u(l0))+140)) = d
	*I(p.Add(a, v(u(l0))+64)) = l0 + 60
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+97)), 0, 8))) = l
	T = *J(p.Add(a, base.MemoryEA(m, 0, 10275256, 8)))
	*J(p.Add(a, v(u(l0))+132)) = T
	*J(p.Add(a, v(u(l0))+124)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = d
	*I(p.Add(a, v(u(l0))+176)) = d
	*J(p.Add(a, v(u(l0))+168)) = l
	*I(p.Add(a, v(u(l0))+160)) = l0 + 156
	*I(p.Add(a, v(u(l0))+156)) = q
	*I(p.Add(a, v(u(l0))+180)) = q
	*I(p.Add(a, v(u(l0))+184)) = l0 + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = d
	*I(p.Add(a, v(u(l0))+192)) = q
	*I(p.Add(a, v(u(l0))+196)) = l0 + 192
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))) = b(d)
	*J(p.Add(a, v(u(l0))+204)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8))) = l
	base.MemoryFill(m, l0+312, i(0), i(36))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17901736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = Y
	r = Fn23105(m, l0+348, 10, g+15, g+14, g+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = l0 + 376
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4))) = f
	*I(p.Add(a, v(u(c))+864)) = f
	*I(p.Add(a, v(u(c))+860)) = 9968728
	*I(p.Add(a, v(u(c))+856)) = f
	*I(p.Add(a, v(u(c))+844)) = f
	n = 0
	*J(p.Add(a, v(u(c))+836)) = n
	*B(p.Add(a, v(u(c))+96)) = b(f)
	*I(p.Add(a, v(u(c))+92)) = f
	o = 15060140
	*I(p.Add(a, v(u(c))+88)) = o
	*J(p.Add(a, v(u(c))+80)) = n
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = f
	*I(p.Add(a, v(u(c))+68)) = o
	*J(p.Add(a, v(u(c))+60)) = n
	*B(p.Add(a, v(u(c))+56)) = b(f)
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+48)) = o
	*J(p.Add(a, v(u(c))+40)) = n
	*B(p.Add(a, v(u(c))+36)) = b(f)
	*I(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = n
	*B(p.Add(a, v(u(c))+16)) = b(f)
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, u(c))) = n
	Fn15629(m, c)
	a = m.M
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1296, 4))) = x
	U = 0
	*J(p.Add(a, v(u(l0))+1264)) = U
	*J(p.Add(a, v(u(l0))+1252)) = U
	*I(p.Add(a, v(u(l0))+1272)) = l0 + 1268
	*I(p.Add(a, v(u(l0))+1260)) = l0 + 1256
	e = l0 + 1300
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = aw
	A = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(e))+16)) = A
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(aa)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = ac
	C = 18399584
	*I(p.Add(a, v(u(l1))+4)) = C
	*I(p.Add(a, v(u(l1))+12)) = A
	*I(p.Add(a, v(u(l1))+24)) = x
	*I(p.Add(a, u(l1))) = x
	*I(p.Add(a, v(u(l1))+8)) = C
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1356, 4))) = s
	V = 0
	*J(p.Add(a, v(u(l0))+1348)) = V
	*I(p.Add(a, v(u(l0))+1344)) = e
	*I(p.Add(a, v(u(l0))+1340)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 4))) = 1065353216
	*I(p.Add(a, v(u(l0))+1380)) = s
	*I(p.Add(a, v(u(l0))+1372)) = s
	*J(p.Add(a, v(u(l0))+1360)) = V
	D = *I(p.Add(a, k[24]))
	*I(p.Add(a, v(u(l0))+1376)) = D
	*I(p.Add(a, v(u(l0))+1368)) = D
	y = *I(p.Add(a, k[25]))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	ae = *I(p.Add(a, v(u(E))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 4))) = ae
	*I(p.Add(a, v(u(l0))+1396)) = y
	*I(p.Add(a, v(u(l0))+1388)) = ad
	*I(p.Add(a, v(u(l0))+1384)) = y
	h = l0 + 1360
	Fn23204(m, h, 10)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1404, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1428)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1420)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1412)), 0, 8))) = w
	*I(p.Add(a, v(u(l0))+344)) = l0
	*I(p.Add(a, v(u(l0))+340)) = l0
	*I(p.Add(a, v(u(l0))+336)) = l0
	ai = Fn23206(m, l0+1344, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	W = 0
	*J(p.Add(a, v(u(l0))+1288)) = W
	S = 0
	*I(p.Add(a, v(u(l0))+1284)) = S
	*J(p.Add(a, v(u(l0))+240)) = W
	*I(p.Add(a, v(u(l0))+72)) = S
	base.MemoryFill(m, l0+252, i(0), i(40))
	m.G0 = g + 16
	return l0
a:
	return 0
b:
	as = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Q = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	Fn15338(m, r, at)
	a = m.M
	R = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = Q
	if R == Q {
		goto f
	}
	Fn9058(m, R)
	a = m.M
f:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
c:
	an = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if ao == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+1352)) = 0
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if L == 0 {
		goto h
	}
	N = 0
	*I(p.Add(a, u(e))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = N
	O = 18399584
	*I(p.Add(a, v(u(e))+8)) = O
	*I(p.Add(a, v(u(e))+4)) = O
	ap = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(e))+12)) = ap
	z = L
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	if P != 0 {
		z = P
		goto i
	}
h:
	aq = Fn15630(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
d:
	ag = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	F = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn23209(m, ah)
	a = m.M
	G = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = F
	if G == F {
		goto j
	}
	Fn9058(m, G)
	a = m.M
j:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto c
e:
	ak = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1404)), 0, 4)))
	if t == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 4))) = t
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1412, 4)))
	Fn9018(m, t, al-t)
	a = m.M
k:
	H = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn23209(m, am)
	a = m.M
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = H
	if K == H {
		goto l
	}
	Fn9058(m, K)
	a = m.M
l:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto c
}
func Fn23894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, au, b, av, n, L, aw, N, ax, ay, O, c, az, aA, aB, aC i
	var P, aD, aE, aF, o, Q, aG, aH, aI, q, R, aJ, T, aK, aL, aM i
	var aN, V, r, aO, W, aP, X, Y, aQ, s, aR, aS, aT, t, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, Z, a4, a5, a6, a7, w, aa, a8 i
	var ab, a9, ba, d, bb, bc, bd, be, x, bf, ac, f, bg, bh, y, bi i
	var bj, bk, z, A, bl, ad, bm, ae, bn, af, bo, bp, ag, bq, ah, br i
	var bs, bt, bu, ai, bv, C, aj, bw, ak, g, bx, by, D, bz, bA, bB i
	var al, bC, am, E, bD, bE, bF, e, bG, bH, bI, an, ao, F, bJ, bK i
	var ap, G, bL, h i
	var bM, H, bN, bO, bP, K, l, aq, bQ, bR, ar, as, bS j
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aH, aJ, aV, a6, a8, bb, bc, bs, bC, bE
	at = 0
	au = m.G0
	b = au - 416
	m.G0 = b
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if av == at {
		goto k
	}
	n = 18362016
	L = 0
l:
	aw = Fn9546(m, n)
	a = m.M
	N = L + 1
	ax = *I(p.Add(a, k[26]))
	if u(N) < u(ax) {
		n = n + 56
		L = N
		goto l
	}
k:
	ay = Fn9546(m, 17903192)
	a = m.M
	if l1 == 0 {
		goto m
	}
	O = 0
	c = l1
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aB = Fn23895(m, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		o = O
		goto o
	}
	P = 1
	aD = *I(p.Add(a, v(u(c))+12))
	aE = *I(p.Add(a, v(u(c))+16))
	Fn23896(m, l0, 2, aD, aE, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = P
o:
	Q = *I(p.Add(a, u(c)))
	if Q != 0 {
		O = o
		c = Q
		goto n
	}
	aG = 0
	aH = Fn9550(m, 17903192)
	a = m.M
	aI = *I(p.Add(a, k[26]))
	if aI == aG {
		goto p
	}
	q = 18362016
	R = 0
q:
	aJ = Fn9550(m, q)
	a = m.M
	T = R + 1
	aK = *I(p.Add(a, k[26]))
	if u(T) < u(aK) {
		q = q + 56
		R = T
		goto q
	}
p:
	if l2&o != 0 {
		goto f
	}
	h = 0
b:
	m.G0 = b + 416
	return h
f:
	H = base.I64_extend_i32_u(l3) * 1000000000
	ba = m.G0
	d = ba - 16
	m.G0 = d
	if H != -2 {
		goto r
	}
	bb = 0
	bN = *J(p.Add(a, k[27]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = bN
	bO = *J(p.Add(a, k[28]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = bO
s:
	m.G0 = d + 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if bd == 0 {
		goto c
	}
	if l1 == 0 {
		goto t
	}
	Fn25363(m, l0, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = l1
u:
	f = ac
v:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	y = Fn23898(m, l0, bg, bh, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	bj = Fn23899(m, l0, y, 21)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto w
	}
	e = 1
d:
	bG = *I(p.Add(a, v(u(l0))+64))
	if bG == 0 {
		G = e
		goto h
	}
	bH = Fn23836(m, l0+6388, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	an = e | bH
	ao = *I(p.Add(a, v(u(l0))+48))
	if ao == 0 {
		G = an
		goto h
	}
	F = ao
x:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1808, 4)))
	Fn15036(m, bJ, 9)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(F))+8))
	if ap != 0 {
		F = ap
		goto x
	}
	G = an
h:
	if G == 0 {
		goto y
	}
	h = 1
	goto b
m:
	aL = 0
	aM = *I(p.Add(a, k[29]))
	*I(p.Add(a, k[29])) = aM + 1
	aN = *I(p.Add(a, k[26]))
	if aN == aL {
		goto z
	}
	V = 0
	r = 18362016
A:
	Fn28235(m, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = V + 1
	aP = *I(p.Add(a, k[26]))
	if u(W) < u(aP) {
		V = W
		r = r + 56
		goto A
	}
z:
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17903176, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 100, 4)))
	if aQ == X {
		goto B
	}
	s = Y
C:
	aR = *I(p.Add(a, k[30]))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 192, 4)))
	t = Fn9782(m, b+16, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn23897(m, aR, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto D
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < a1 {
		goto E
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a3 = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
E:
	Z = *I(p.Add(a, k[31]))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 100, 4)))
	if a4 != 0 {
		s = Z
		goto C
	}
B:
	a5 = 0
	a6 = Fn9550(m, 17903192)
	a = m.M
	a7 = *I(p.Add(a, k[26]))
	if a7 == a5 {
		goto F
	}
	w = 18362016
	aa = 0
G:
	a8 = Fn9550(m, w)
	a = m.M
	ab = aa + 1
	a9 = *I(p.Add(a, k[26]))
	if u(ab) < u(a9) {
		w = w + 56
		aa = ab
		goto G
	}
F:
	if l2 == 0 {
		h = X
		goto b
	}
	goto f
a:
	return 0
D:
	aX = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aY {
		goto H
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a0 = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
r:
	bc = Fn9092(m, 0, d)
	a = m.M
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	K = 10000000
	l = 100
	aq = base.I64_div_u_s(H, l)
	bQ = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	bR = base.I64_div_u_s(bQ, l)
	ar = bP*K + aq + bR
	as = base.I64_div_u_s(ar, K)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = as
	bS = (ar-as*K)*l + (H - aq*l)
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(bS)
	goto s
c:
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if bo != 0 {
		goto i
	}
I:
	Fn25365(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ag = 17903192
	bq = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if bq&15 != 0 {
		goto J
	}
	ah = 0
	br = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(4), 4))), base.Ui32(ah), base.Ui32(i(10))))
	if br == ah {
		goto K
	}
J:
	bs = Fn9547(m, ag, 0)
	a = m.M
K:
	if l1 != 0 {
		goto L
	}
	bt = 0
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 12, 4)))
	if ai == bt {
		goto e
	}
	bv = *I(p.Add(a, k[29]))
	C = ai
M:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 580, 4)))
	if bw != bv {
		am = aj
		goto j
	}
	ak = *I(p.Add(a, u(C)))
	if ak == 0 {
		goto e
	}
	C = ak
	goto M
t:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6428, 4)))
	Fn25363(m, l0, x)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	ac = x
	goto u
g:
	af = *I(p.Add(a, v(u(f))+4))
	if af != 0 {
		f = af
		goto v
	}
	goto c
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 192, 4)))
	if A == 0 {
		goto N
	}
	bl = *I(p.Add(a, v(u(z))+188))
	base.MemoryCopy(m, b+16, bl, A)
N:
	ad = b + 16
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 200, 4)))
	ae = 0
	Fn23900(m, l0, ad, A, ad, b+16|1+bm, ae, ae)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto g
i:
	e = 0
	goto d
j:
	E = Fn28115(m, am, l0, b, 100)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9550(m, 17903192)
	a = m.M
	if E != 0 {
		e = E
		goto d
	}
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if bF != 0 {
		e = E
		goto d
	}
	goto I
e:
	bC = Fn9550(m, 17903192)
	a = m.M
	goto i
L:
	g = l1
O:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	D = Fn23895(m, bx, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if D == 0 {
		goto P
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 580, 4)))
	bB = *I(p.Add(a, k[29]))
	if bA != bB {
		am = D
		goto j
	}
P:
	al = *I(p.Add(a, u(g)))
	if al != 0 {
		g = al
		goto O
	}
	goto e
y:
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	h = base.B2i32(bL != 0)
	goto b
}
func Fn25888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, c, t, H, f, e, ah, K, L, N, ai, aj, w, g, ak, al i
	var O, h, P, x, am, an, ao, y, Q, R, k, S, ap, T, U, z i
	var l, aq, V, n, A, o, W, ar, as, at, au, av, aw, ax, X, q i
	var r, Y, ay, az, aA, aB, aC, aD, Z, C, aE, aF, D, aa, ab, s i
	var ac, aG, ad, ae, E, d, aH, aI, aJ, af, F, G i
	var aK, aL, aM, aN, aO, aP j
	_, _, _, _ = aq, au, aB, aH
	ag = m.G0
	c = ag - 64
	m.G0 = c
	t = l1 - l0
	H = base.I32_div_s(t, i(80))
	if t < 160 {
		goto b
	}
	f = H
f:
	e = Fn9013(m, f*80, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	N = f
h:
	Fn25940(m, l0, l1, H, e, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	if e != 0 {
		Fn9058(m, e)
		a = m.M
	}
	if l0 == l1 {
		goto b
	}
	w = t
	g = l0
j:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 111, 1))))
	if al&1 == 0 {
		goto k
	}
	O = w
	h = l1 + -80
l:
	if g == h {
		goto c
	}
	P = -80
	x = O + P
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 111, 1))))
	if an&1 != 0 {
		O = x
		h = h + P
		goto l
	}
	F = 0
	ao = base.I32_div_s(x, i(80))
	y = ao + 1
	if x < 161 {
		z = F
		l = F
		goto d
	}
	Q = 26843545
	if u(y) < u(Q) {
		goto m
	}
	R = Q
n:
	k = R
o:
	S = Fn9013(m, k*80, 9685386)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	z = k
	l = S
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = z
	*I(p.Add(a, v(u(c))+56)) = l
	aL = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = aL
	aq = Fn25941(m, g, h+F, y, c+32)
	a = m.M
	if l != 0 {
		Fn9058(m, l)
		a = m.M
	}
c:
	n = l0
	A = l1 - l0
q:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = o + 99
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 99, 1))))
	if ar != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	*I(p.Add(a, v(u(c))+56)) = 13417
	as = *I(p.Add(a, u(o)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 300, 4)))
	aM = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = aM
	au = m.T0[at].(func(*base.Module, i, i, i, i) i)(m, o, c+24, 2, c+52)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 1
	*B(p.Add(a, v(u(o))+99)) = b(aw)
r:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	if ax&1 == 0 {
		goto s
	}
	X = A
	q = l1 + -80
t:
	if n == q {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Y = r + 99
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 99, 1))))
	if ay != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	*I(p.Add(a, v(u(c))+56)) = 13417
	az = *I(p.Add(a, u(r)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 300, 4)))
	aN = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = aN
	aB = m.T0[aA].(func(*base.Module, i, i, i, i) i)(m, r, c+16, 2, c+52)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 1
	*B(p.Add(a, v(u(r))+99)) = b(aD)
u:
	Z = -80
	C = X + Z
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 1, 1))))
	if aE&1 != 0 {
		X = C
		q = q + Z
		goto t
	}
	G = 0
	aF = base.I32_div_s(C, i(80))
	D = aF + 1
	if C < 161 {
		E = G
		d = G
		goto e
	}
	aa = 26843545
	if u(D) < u(aa) {
		goto v
	}
	ab = aa
w:
	s = ab
x:
	ac = Fn9013(m, s*80, 9685386)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ac == 0 {
		goto y
	}
	E = s
	d = ac
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = E
	*I(p.Add(a, v(u(c))+40)) = d
	aO = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = aO
	aH = Fn25942(m, n, q+G, D, c+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto z
	}
	if d != 0 {
		Fn9058(m, d)
		a = m.M
	}
b:
	m.G0 = c + 64
	return
A:
	N = L
	goto h
g:
	K = 1
	L = i(u(f) >> (uint(K) % 32))
	if u(K) < u(f) {
		f = L
		goto f
	}
	goto A
a:
	return
i:
	aj = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e != 0 {
		Fn9058(m, e)
		a = m.M
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
k:
	V = g + 80
	if V != l1 {
		w = w + -80
		g = V
		goto j
	}
	goto c
m:
	R = y
	goto n
B:
	z = U
	l = 0
	goto d
p:
	T = 1
	U = i(u(k) >> (uint(T) % 32))
	if u(T) < u(k) {
		k = U
		goto o
	}
	goto B
s:
	af = n + 80
	if af != l1 {
		n = af
		A = A + -80
		goto q
	}
	goto b
v:
	ab = D
	goto w
C:
	E = ae
	d = 0
	goto e
y:
	ad = 1
	ae = i(u(s) >> (uint(ad) % 32))
	if u(ad) < u(s) {
		s = ae
		goto x
	}
	goto C
z:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d != 0 {
		Fn9058(m, d)
		a = m.M
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
}
func Fn25976(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var a0, b, a1, N, O, a2, g, P, Q, R, h, S, a3, T, E, a4 i
	var U, V, a5, a6, k, W, X, Y, l, Z, a7, aa, F, a8, ab, ac i
	var a9, ba, bb, bc, bd, be, ad, ae, af, ag, ah, bf, n, ai, aj, ak i
	var o, al, bg, am, G, bh, an, ao, bi, ap, bj, q, aq, ar, as, r i
	var at, bk, au, H, bl, av, aw, bm, bn, e, ax, ay, az, s, aA, bo i
	var aB, K, bp, aC, aD, bq, br, f, aE, aF, aG, aH, t, aI, bs, aJ i
	var L, bt, aK, aL, bu, w, aM, aN, aO, aP, bv i
	var c, x, d, aQ, y, aR, aS, z, aT, aU, A, aV, aW, B, aX, C j
	var aY, D, aZ, bw, bx j
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	N = a1 + l1<<4
	c = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	x = 1
	d = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	O = base.B2i32(base.I64_popcnt(c) == x) & base.B2i32(base.I64_popcnt(d) == x)
	if base.B2i32(base.I64_popcnt(l2) == x)&base.B2i32(base.I64_popcnt(l3) == x) != 0 {
		goto b
	}
	if O != 0 {
		goto b
	}
	aQ = c & (l2 ^ -1)
	if aQ == 0 {
		goto j
	}
	y = aQ
k:
	a2 = *I(p.Add(a, v(u(l0))+4))
	g = a2 + base.I32_wrap_i64(base.I64_ctz(y))<<6
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	R = (Q - P) >> 2
	if R == 0 {
		goto c
	}
	h = P
	S = R
l:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if a3 != l1 {
		goto m
	}
	E = h
n:
	a4 = *I(p.Add(a, v(u(g))+4))
	U = a4 + -4
	*I(p.Add(a, v(u(g))+4)) = U
	if E != 0 {
		goto o
	}
	V = Q
p:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = a5
	aR = (y + -1) & y
	if base.B2i32(aR == 0) == 0 {
		y = aR
		goto k
	}
j:
	aS = d & (l3 ^ -1)
	if aS == 0 {
		goto q
	}
	z = aS
r:
	a6 = *I(p.Add(a, v(u(l0))+4))
	k = a6 + base.I32_wrap_i64(base.I64_ctz(z))<<6
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Y = (X - W) >> 2
	if Y == 0 {
		goto d
	}
	l = W
	Z = Y
s:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if a7 != l1^1 {
		goto t
	}
	F = l
u:
	a8 = *I(p.Add(a, v(u(k))+4))
	ab = a8 + -4
	*I(p.Add(a, v(u(k))+4)) = ab
	if F != 0 {
		goto v
	}
	ac = X
w:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a9
	aT = (z + -1) & z
	if base.B2i32(aT == 0) == 0 {
		z = aT
		goto r
	}
q:
	aU = l2 & (c ^ -1)
	if aU == 0 {
		goto x
	}
	A = aU
y:
	ba = *I(p.Add(a, v(u(l0))+4))
	Fn22735(m, ba+base.I32_wrap_i64(base.I64_ctz(A))<<6, b+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aV = (A + -1) & A
	if base.B2i32(aV == 0) == 0 {
		A = aV
		goto y
	}
x:
	aW = l3 & (d ^ -1)
	if aW == 0 {
		goto z
	}
	B = aW
A:
	bc = *I(p.Add(a, v(u(l0))+4))
	bd = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+8)) = bd ^ 1
	Fn25975(m, bc+base.I32_wrap_i64(base.I64_ctz(B))<<6, b+8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aX = (B + -1) & B
	if base.B2i32(aX == 0) == 0 {
		B = aX
		goto A
	}
z:
	ad = *I(p.Add(a, v(u(l0))+20))
	ae = *I(p.Add(a, v(u(b))+12))
	af = 4
	ag = ad + ae<<(uint(af)%32)
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = l3
	*J(p.Add(a, u(ag))) = l2
	ah = ad + (ae^1)<<(uint(af)%32)
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8))) = l2
	*J(p.Add(a, u(ah))) = l3
B:
	m.G0 = b + 16
	return
b:
	if O != 0 {
		goto C
	}
	if c == 0 {
		goto D
	}
	C = c
E:
	bf = *I(p.Add(a, v(u(l0))+4))
	n = bf + base.I32_wrap_i64(base.I64_ctz(C))<<6
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ak = (aj - ai) >> 2
	if ak == 0 {
		goto e
	}
	o = ai
	al = ak
F:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bg != l1 {
		goto G
	}
	G = o
H:
	bh = *I(p.Add(a, v(u(n))+4))
	an = bh + -4
	*I(p.Add(a, v(u(n))+4)) = an
	if G != 0 {
		goto I
	}
	ao = aj
J:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bi
	aY = (C + -1) & C
	if base.B2i32(aY == 0) == 0 {
		C = aY
		goto E
	}
D:
	if d != 0 {
		goto K
	}
	w = l1 ^ 1
f:
	aM = *I(p.Add(a, v(u(l0))+20))
	aN = 4
	aO = aM + l1<<(uint(aN)%32)
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 8))) = l3
	aP = aM + w<<(uint(aN)%32)
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8))) = l2
	Fn25973(m, l0, l1, w, l2, l3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto B
c:
	E = 0
	goto n
m:
	T = S + -1
	if T != 0 {
		h = h + 4
		S = T
		goto l
	}
	goto c
o:
	V = E
	goto p
d:
	F = 0
	goto u
t:
	aa = Z + -1
	if aa != 0 {
		l = l + 4
		Z = aa
		goto s
	}
	goto d
v:
	ac = F
	goto w
a:
	return
C:
	bn = *I(p.Add(a, v(u(l0))+4))
	e = bn + base.I32_wrap_i64(base.I64_ctz(c))<<6
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(e))+24)) = bw & (d ^ -1)
	ax = *I(p.Add(a, v(u(e))+12))
	ay = *I(p.Add(a, v(u(e))+16))
	az = (ay - ax) >> 2
	if az == 0 {
		goto g
	}
	s = ax
	aA = az
L:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bo != l1 {
		goto M
	}
	K = s
N:
	bp = *I(p.Add(a, v(u(e))+16))
	aC = bp + -4
	*I(p.Add(a, v(u(e))+16)) = aC
	if K != 0 {
		goto O
	}
	aD = ay
P:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = bq
	br = *I(p.Add(a, v(u(l0))+4))
	f = br + base.I32_wrap_i64(base.I64_ctz(d))<<6
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, v(u(f))+24)) = bx & (c ^ -1)
	aE = *I(p.Add(a, v(u(f))+12))
	aF = l1 ^ 1
	aG = *I(p.Add(a, v(u(f))+16))
	aH = (aG - aE) >> 2
	if aH == 0 {
		goto h
	}
	t = aE
	aI = aH
Q:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bs != aF {
		goto R
	}
	L = t
S:
	bt = *I(p.Add(a, v(u(f))+16))
	aK = bt + -4
	*I(p.Add(a, v(u(f))+16)) = aK
	if L != 0 {
		goto T
	}
	aL = aG
U:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = bu
	w = aF
	goto f
e:
	G = 0
	goto H
G:
	am = al + -1
	if am != 0 {
		o = o + 4
		al = am
		goto F
	}
	goto e
I:
	ao = G
	goto J
K:
	ap = l1 ^ 1
	D = d
V:
	bj = *I(p.Add(a, v(u(l0))+4))
	q = bj + base.I32_wrap_i64(base.I64_ctz(D))<<6
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	as = (ar - aq) >> 2
	if as == 0 {
		goto i
	}
	r = aq
	at = as
W:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bk != ap {
		goto X
	}
	H = r
Y:
	bl = *I(p.Add(a, v(u(q))+4))
	av = bl + -4
	*I(p.Add(a, v(u(q))+4)) = av
	if H != 0 {
		goto Z
	}
	aw = ar
aa:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = bm
	aZ = (D + -1) & D
	if aZ != 0 {
		D = aZ
		goto V
	}
	w = ap
	goto f
i:
	H = 0
	goto Y
X:
	au = at + -1
	if au != 0 {
		r = r + 4
		at = au
		goto W
	}
	goto i
Z:
	aw = H
	goto aa
g:
	K = 0
	goto N
M:
	aB = aA + -1
	if aB != 0 {
		s = s + 4
		aA = aB
		goto L
	}
	goto g
O:
	aD = K
	goto P
h:
	L = 0
	goto S
R:
	aJ = aI + -1
	if aJ != 0 {
		t = t + 4
		aI = aJ
		goto Q
	}
	goto h
T:
	aL = L
	goto U
}
func Fn26043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, o, e, aj, A, ak, al, q, B, am, an, ao, C, ap i
	var N, g, r, aq, O, P, s, E, F, ar, Q, as, at, au, R, av i
	var aw, h, S, T, G, U, V, W, k, t, ax, w, ay, H, az, aA i
	var x, X, Y, b, Z, K, aa, L, aB, aC, f, aD, y, aE, ab, aF i
	var aG, aH, aI, aJ, ac, aK, aL, ad, ae, aM, aN, aO, aP, af, aQ, aR i
	var aS, ag, aT, aU, aV, aW i
	var ah, aX, aY, ai, aZ, a0, a1, z, a2, a3, a4, a5, a6 j
	var a7, a8 d
	_ = as
	l = 0
	ah = 0
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	*J(p.Add(a, v(u(l0))+24)) = ah
	*I(p.Add(a, v(u(l0))+16)) = l
	*J(p.Add(a, v(u(l0))+8)) = ah
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 308, 4)))
	e = o << 4
	if u(e) < u(o) {
		B = l
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	A = *I(p.Add(a, v(u(c))+4))
	if u(aj-A) < u(e) {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = A + e
	q = A
j:
	if q == 0 {
		B = l
		goto c
	}
	if o == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, q, i(0), e)
d:
	B = q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l2
	*I(p.Add(a, v(u(l0))+40)) = o
	*I(p.Add(a, v(u(l0))+36)) = B
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	ao = *I(p.Add(a, v(u(l2))+24))
	C = Fn26073(m, l0+48, an, i(u(ao)>>1))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l2))+24))
	if u(N) < 2 {
		goto k
	}
	g = 0
	r = N
l:
	if u(r) < 2 {
		G = r
		goto m
	}
	aq = *I(p.Add(a, v(u(l2))+20))
	O = aq + g<<5
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	ai = aX | aY
	P = 0
	s = P
	E = P
	F = r
n:
	if g == s {
		h = F
		goto e
	}
	ar = *I(p.Add(a, v(u(l2))+20))
	Q = ar + E
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 8)))
	if (aZ|a0)&ai != ai {
		h = F
		goto e
	}
	as = Fn26080(m, C, g, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
	aw = *I(p.Add(a, v(u(l2))+24))
	h = aw
e:
	S = 1
	T = s + S
	if u(T) < u(i(u(h)>>(uint(S)%32))) {
		s = T
		E = E + 32
		F = h
		goto n
	}
	G = h
m:
	U = 1
	V = g + U
	if u(V) < u(i(u(G)>>(uint(U)%32))) {
		g = V
		r = G
		goto l
	}
k:
	W = 0
	k = *I(p.Add(a, v(u(l2))+308))
	t = k << 5
	if u(t) < u(k) {
		L = W
		goto f
	}
	ax = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	H = *I(p.Add(a, v(u(w))+4))
	if u(ay-H) < u(t) {
		goto p
	}
	*I(p.Add(a, v(u(w))+4)) = H + t
	x = H
q:
	X = 0
	if x == X {
		L = X
		goto f
	}
	if k == 0 {
		goto r
	}
	Y = k
	b = x
s:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = z
	Z = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = z
	K = -1
	*I(p.Add(a, u(b))) = K
	*I(p.Add(a, u(Z))) = K
	aa = Y + K
	if aa != 0 {
		Y = aa
		b = b + 32
		goto s
	}
r:
	L = x
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = k
	*I(p.Add(a, v(u(l0))+116)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = 0
	*J(p.Add(a, v(u(l0))+124)) = 0
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = aC
	f = W
t:
	aD = *I(p.Add(a, v(u(l2))+308))
	if u(f) < u(aD) {
		goto u
	}
	y = 0
v:
	aE = *I(p.Add(a, v(u(l2))+308))
	if u(aE) <= u(y) {
		goto w
	}
	ab = y + 1
	aF = *I(p.Add(a, v(u(l0))+44))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 308, 4)))
	Fn26044(m, l0, y, ab, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	y = ab
	goto v
a:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if aV == 0 {
		goto x
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
x:
	aW = *I(p.Add(a, v(u(l0))+12))
	if aW == 0 {
		goto y
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
y:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return 0
i:
	ak = Fn52150(m, c, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = ak
	goto j
o:
	au = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = R
	av = *I(p.Add(a, v(u(l0))+80))
	if av == R {
		goto z
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
z:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
g:
	aS = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = ag
	aT = *I(p.Add(a, v(u(l0))+80))
	if aT == ag {
		goto A
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
A:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
p:
	az = Fn52150(m, w, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	x = az
	goto q
h:
	aQ = *I(p.Add(a, v(u(l0))+36))
	*D(p.Add(a, base.MemoryEA(m, v(u(aQ+ae)), 8, 8))) = a8
	aR = *I(p.Add(a, v(u(l0))+116))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR+ac)), 8, 8))) = -4503599627370496
	f = f + 1
	goto t
w:
	return l0
b:
	aP = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if af == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = af
B:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto g
u:
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, v(u(l2))+20))
	ac = f << 5
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(aJ+ac)), 0, 8)))
	a7 = Fn26045(m, aI, a2, l2, C)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+36))
	ad = 4
	ae = f << (uint(ad) % 32)
	*D(p.Add(a, base.MemoryEA(m, v(u(aL+ae)), 0, 8))) = a7
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, v(u(l2))+20))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aN+f<<1<<(uint(ad)%32))), 8, 8)))
	a8 = Fn26045(m, aM, a3, l2, C)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn26247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, S, c, T, x, y, z, U, A, C, D, q, g, E, F, G i
	var V, W, X, H, Y, Z, aa, ab, r, ac, ad, J, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, h, ap, s, aq, ar, as, e, at, au i
	var K, l, L, t, N, O, av, aw, ax, P, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, n, aJ, w, aK, aL, aM, f, aN, aO, aP, d i
	var aQ, Q, aR, aS, aT, R, aU i
	var aV j
	o = 0
	S = m.G0
	c = S - 288
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = o
	*I(p.Add(a, v(u(l1))+4)) = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	*I(p.Add(a, v(u(c))+24)) = 256
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = T
	*I(p.Add(a, v(u(c))+12)) = c + 29
	*I(p.Add(a, v(u(c))+16)) = o
	x = m.G1
	y = x + 380
	z = x + 384
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if U == 0 {
		goto d
	}
	A = 0
	C = l0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if q != 0 {
		goto f
	}
	d = 0
b:
	aQ = i(*B(p.Add(a, v(u(c))+28)))
	if aQ != 1 {
		goto g
	}
	Q = 0
	*I(p.Add(a, v(u(c))+24)) = Q
	*B(p.Add(a, v(u(c))+28)) = b(Q)
	aR = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aR)
	a = m.M
g:
	m.G0 = c + 288
	return d
a:
	aS = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aT != 1 {
		goto h
	}
	R = 0
	*I(p.Add(a, v(u(c))+24)) = R
	*B(p.Add(a, v(u(c))+28)) = b(R)
	aU = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aU)
	a = m.M
h:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
c:
	aP = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = 0
	d = 1
	goto b
d:
	K = l0
	l = 0
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = 0
	O = base.B2i32(t != N)
	if t == N {
		d = O
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+132))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+i(u(l)>>3))), 0, 1))))
	if i(u(aw)>>(uint(l&7)%32))&1 == 0 {
		goto j
	}
	ax = 0
	*I(p.Add(a, v(u(c))+16)) = ax
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	ay = Fn9478(m, P)
	a = m.M
	az = *I(p.Add(a, k[25]))
	aA = Fn28767(m, c+12, P, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		d = O
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aE = *I(p.Add(a, v(u(c))+12))
	aF = *I(p.Add(a, v(u(c))+16))
	aG = Fn52155(m, aD, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(aJ-w) < 8 {
		goto k
	}
	*I(p.Add(a, v(u(n))+4)) = w + 8
	f = w
l:
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = aG
	aN = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = f
	aO = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = aO + 1
j:
	K = L
	l = l + 1
	goto i
f:
	g = A
	E = q
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == 0 {
		A = g
		C = D
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+132))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(u(g)>>3))), 0, 1))))
	if i(u(W)>>(uint(g&7)%32))&1 == 0 {
		goto n
	}
	X = 0
	*I(p.Add(a, v(u(c))+16)) = X
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	Y = Fn9478(m, H)
	a = m.M
	Z = *I(p.Add(a, k[25]))
	aa = Fn28767(m, c+12, H, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 1
	if aa != 0 {
		d = r
		goto b
	}
	ac = Fn9813(m, c+12, 95)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = r
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	ae = Fn9478(m, J)
	a = m.M
	af = *I(p.Add(a, k[25]))
	ag = Fn28767(m, c+12, J, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = r
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = *I(p.Add(a, v(u(c))+12))
	al = *I(p.Add(a, v(u(c))+16))
	am = Fn52155(m, aj, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = *I(p.Add(a, v(u(h))+4))
	if u(ap-s) < 8 {
		goto o
	}
	*I(p.Add(a, v(u(h))+4)) = s + 8
	e = s
p:
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = am
	at = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = e
	au = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = au + 1
n:
	g = g + 1
	E = F
	goto m
o:
	aq = Fn52150(m, h, 8)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		e = aq
		goto p
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = Fn52150(m, n, 8)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		f = aK
		goto l
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, c, e, T, U, V, W, t, g, w, x, y, X, Y, z, Z i
	var aa, h, d, ab, ac, ad, ae, af, l, n, A, C, D, ag, ah, E i
	var F, o, ai, aj, ak, G, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, H, K, aw, L, N, q, O, ax, ay, P, az, aA, f, aB, Q i
	var aC, aD, aE, aF, R, aG, aH, aI i
	var r, aJ, aK, s j
	_, _ = ar, au
	S = m.G0
	c = S - 80
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	T = Fn14661(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	t = 10818552
	g = 15221
	w = 15222
	x = 10818456
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = w
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = t
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	Y = *I(p.Add(a, k[32]))
	if Y < y {
		goto i
	}
	z = 17821000
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z+Z<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if d != 0 {
		goto k
	}
	m.T0[g].(func(*base.Module, i, i))(m, c+40|4, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	f = 0
c:
	aB = *I(p.Add(a, v(u(c))+72))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if Q == 0 {
		goto l
	}
	aC = *I(p.Add(a, v(u(c))+60))
	m.T0[Q].(func(*base.Module, i))(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
l:
	aF = *I(p.Add(a, v(u(c))+56))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if R == 0 {
		goto n
	}
	aG = *I(p.Add(a, v(u(c))+44))
	m.T0[R].(func(*base.Module, i))(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto o
	}
n:
	m.G0 = c + 80
	return f
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O == 0 {
		goto p
	}
	m.T0[O].(func(*base.Module, i))(m, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto q
	}
p:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if P == 0 {
		f = q
		goto c
	}
	m.T0[P].(func(*base.Module, i))(m, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto r
	}
	f = q
	goto c
e:
	H = c + 56
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = 0
	K = 9916788
	*I(p.Add(a, u(H))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = K
	*I(p.Add(a, v(u(c))+68)) = 15225
	aw = 1
	*B(p.Add(a, v(u(c))+40)) = b(aw)
	*I(p.Add(a, v(u(c))+52)) = 15226
	f = e
	goto c
g:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
	if V&1 == 0 {
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 192, 1))))
	if W&64 == 0 {
		goto e
	}
	t = 10818744
	g = 15223
	w = 15224
	x = 10818648
	goto h
a:
	return 0
i:
	z = X
	goto j
b:
	at = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn26986(m, c+40)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
k:
	ac = Fn14661(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto s
	}
	l = 10818456
	n = 10818552
	A = 15222
	C = 15221
t:
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+28)) = A
	*I(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+12)) = C
	D = 0
	*B(p.Add(a, u(c))) = b(D)
	ag = *I(p.Add(a, v(u(c))+52))
	m.T0[ag].(func(*base.Module, i, i))(m, c+40|4, h)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		L = l
		N = n
		q = D
		goto d
	}
u:
	aq = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn26986(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto b
f:
	E = c + 16
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = r
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	o = 9916788
	*I(p.Add(a, u(E))) = o
	*J(p.Add(a, u(c))) = r
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+28)) = 15225
	ai = 1
	*B(p.Add(a, u(c))) = b(ai)
	*I(p.Add(a, v(u(c))+12)) = 15226
	aj = *I(p.Add(a, k[33]))
	ak = *I(p.Add(a, k[32]))
	if ak < F {
		goto v
	}
	G = 17821000
w:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(G+al<<2)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, v(u(c))+68))
	m.T0[ao].(func(*base.Module, i, i, i, i, i))(m, c+60, l0, h, an, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto u
	}
	L = 9916788
	N = o
	q = d
	goto d
s:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
	if ae&1 == 0 {
		goto f
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 1))))
	if af&64 == 0 {
		goto f
	}
	l = 10818648
	n = 10818744
	A = 15224
	C = 15223
	goto t
v:
	G = aj
	goto w
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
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
	aA = m.ExcPending
	if aA != 0 {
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
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, ab, b, ac, ad, ae, o, d, af, ag, ah, D, ai, aj, q, ak i
	var al, am, an, ao, r, ap, aq, ar, as, E, F, G, at, au, av, e i
	var aw, s, ax, ay, h, az, H, aA, c, t, J, aB, aC, K, aD, aE i
	var w, aF, aG, aH, L, N, aI, aJ, O, aK, aL, x, aM, aN, aO, P i
	var aP, aQ, aR, aS, k, Q, aT, R, l, y, T, U, V, z, aU, aV i
	var aW, W, aX, aY, A, aZ, a0, a1, X, Y, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, Z, bd, be, C, bf, bg, bh, aa, f, bi, bj i
	var bk, bl, bm, bn, bo, g, bp, bq, br, bs, bt, bu, bv, bw, bx, by i
	var bz i
	var bA, bB j
	_, _ = aA, aT
	n = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	if l5 == n {
		o = n
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 1))))
	if ac&8 == 0 {
		o = n
		goto c
	}
	ad = Fn27039(m, l1, l2, l6)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = ad
c:
	d = Fn27040(m, l0, l1, o, l2, l6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	if l3 != 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-48)), 0, 4)))
	D = l6 + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	q = m.T0[aj].(func(*base.Module, i) i)(m, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	am = *I(p.Add(a, u(q)))
	an = *I(p.Add(a, u(l6)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 92, 4)))
	r = m.T0[ao].(func(*base.Module, i) i)(m, l6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 1))))
	if al < 0 {
		goto i
	}
	E = q
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = E
	if ar < 0 {
		goto k
	}
	F = r
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = F
	if as != 0 {
		goto m
	}
	G = 1822
n:
	Fn52178(m, G, 0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return base.B2i32(d == 0)
a:
	return 0
g:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 116, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 1 {
		goto o
	}
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 116, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 2 {
		goto p
	}
o:
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+-48)), 0, 4)))
	Z = d + bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	C = m.T0[be].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto d
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if bh < 0 {
		goto q
	}
	aa = C
r:
	f = Fn11138(m, b+20, aa)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 48, 4)))
	m.T0[bk].(func(*base.Module, i, i))(m, l6, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto s
	}
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < by {
		goto b
	}
	bz = *I(p.Add(a, u(f)))
	Fn9058(m, bz)
	a = m.M
	goto b
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 316, 4)))
	e = m.T0[av].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = *I(p.Add(a, u(l4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 316, 4)))
	h = m.T0[ay].(func(*base.Module, i) i)(m, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aA = base.B2i32(e != h)
	if e != h {
		goto t
	}
	if s == H {
		y = s
		goto e
	}
t:
	c = s
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-48)), 0, 4)))
	K = l6 + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	w = m.T0[aE].(func(*base.Module, i) i)(m, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if aH < 0 {
		goto u
	}
	L = w
v:
	if t != 0 {
		goto w
	}
	N = 0
x:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+-48)), 0, 4)))
	O = N + aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	x = m.T0[aL].(func(*base.Module, i) i)(m, O)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aO < 0 {
		goto y
	}
	P = x
z:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, J, L, P)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		y = c
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Q = c + 4
	aT = base.B2i32(c == k)
	if c == k {
		goto A
	}
	R = Q
B:
	if c == k {
		goto C
	}
	l = Q
D:
	if e != h {
		c = l
		goto f
	}
	if R != H {
		c = l
		goto f
	}
	y = l
e:
	T = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if U != 0 {
		goto E
	}
	V = T
F:
	z = Fn27040(m, l0, l1, T, l3, V)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if z != 0 {
		goto G
	}
	Y = 1017475
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = Y
	Fn52178(m, 1553, 0, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
i:
	E = am
	goto j
k:
	F = aq
	goto l
m:
	G = 6125
	goto n
u:
	L = aG
	goto v
w:
	N = t + 32
	goto x
y:
	P = aN
	goto z
A:
	R = k
	goto B
C:
	l = c
	goto D
G:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+-48)), 0, 4)))
	W = z + aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4)))
	A = m.T0[aY].(func(*base.Module, i) i)(m, W)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if a1 < 0 {
		goto I
	}
	X = A
J:
	Y = X
	goto H
E:
	V = U + 32
	goto F
I:
	X = a0
	goto J
p:
	g = Fn11138(m, b+20, 9359917)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 48, 4)))
	m.T0[br].(func(*base.Module, i, i))(m, l6, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto K
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bw {
		goto b
	}
	bx = *I(p.Add(a, u(g)))
	Fn9058(m, bx)
	a = m.M
	goto b
s:
	bm = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bn {
		goto L
	}
	bo = *I(p.Add(a, u(f)))
	Fn9058(m, bo)
	a = m.M
L:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
q:
	aa = bg
	goto r
K:
	bt = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bu {
		goto M
	}
	bv = *I(p.Add(a, u(g)))
	Fn9058(m, bv)
	a = m.M
M:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn27563(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, O, o, e, P, q, r, s, t, Q, R, T, w, U, V i
	var g, x, W, X, y, z, Y, Z, h, aa, ab, A, ac, ad, C, ae i
	var af, ag, ah, ai, aj, ak, al, am, l, D, an, ao, ap, aq, d, ar i
	var E, as, at, F, au, av, aw, ax, ay, G, az, aA, H, aB, aC, aD i
	var aE, n, aF, aG, aH, aI, K, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, L, f, aW, aX, aY, aZ i
	var a0, a1, a2, a3 j
	_, _, _, _ = af, aG, aP, aR
	N = m.G0
	c = N - 176
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if O != 0 {
		goto c
	}
	L = 0
f:
	m.G0 = c + 176
	return L
a:
	aW = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(f) {
		goto g
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	return 0
c:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 0
	e = Fn9646(m, c, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		f = o
		goto a
	}
	q = 0
	*I(p.Add(a, v(u(c))+104)) = q
	r = 9687192
	*I(p.Add(a, v(u(c))+76)) = r
	s = 9687172
	*I(p.Add(a, v(u(c))+20)) = s
	t = *I(p.Add(a, base.MemoryEA(m, 8, 9687200, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	Q = 12
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 12, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+Q+R)), 0, 4))) = T
	*I(p.Add(a, v(u(c))+16)) = q
	w = c + 76
	U = *I(p.Add(a, v(u(c))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-12)), 0, 4)))
	g = c + 12 + V
	x = c + 24
	Fn8070(m, g, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		C = g
		goto d
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))) = b(X)
	*J(p.Add(a, v(u(g))+72)) = -4294967296
	y = *I(p.Add(a, base.MemoryEA(m, 16, 9687200, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	aZ = 20
	z = -12
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, 20, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aZ+Y)), 0, 4))) = Z
	h = *I(p.Add(a, base.MemoryEA(m, 4, 9687200, 4)))
	*I(p.Add(a, v(u(c))+12)) = h
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h+z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, 24, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12+aa)), 0, 4))) = ab
	*I(p.Add(a, v(u(c))+76)) = r
	*I(p.Add(a, v(u(c))+12)) = 9687152
	*I(p.Add(a, v(u(c))+20)) = s
	A = Fn12431(m, x, e, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ak {
		goto i
	}
	al = *I(p.Add(a, u(e)))
	am = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
i:
	l = h
e:
	D = Fn16246(m, c+12, c+160, 44)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		n = l
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-12)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D+ap)), 16, 4)))
	d = aq & 5
	if d != 0 {
		goto j
	}
	ar = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	as = *I(p.Add(a, v(u(c))+160))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if at < ar {
		goto k
	}
	F = c + 160
l:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i) i)(m, E, F, 1068570)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		n = d
		goto b
	}
	if aw == 0 {
		l = d
		goto e
	}
	ay = 0
	G = *I(p.Add(a, k[25]))
	az = *I(p.Add(a, v(u(c))+160))
	aA = i(*S(p.Add(a, v(u(c))+171)))
	if aA < ay {
		goto m
	}
	H = c + 160
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i) i)(m, G, H, 1061699)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		n = d
		goto b
	}
	if aD == 0 {
		l = d
		goto e
	}
j:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(c))+12)) = K
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K+-12)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12+aJ)), 0, 4))) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 9686584
	aL = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+20)) = aL
	aM = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < aM {
		goto o
	}
	aN = *I(p.Add(a, v(u(c))+56))
	aO = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
o:
	*I(p.Add(a, u(A))) = 9686480
	aP = Fn8423(m, c+28)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		f = d
		goto a
	}
	aR = Fn8075(m, w)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		f = d
		goto a
	}
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < aT {
		goto p
	}
	aU = *I(p.Add(a, v(u(c))+160))
	aV = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
p:
	L = base.B2i32(d == 0)
	goto f
d:
	ae = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn8075(m, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		f = C
		goto a
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if 0 <= ah {
		goto q
	}
	ai = *I(p.Add(a, u(e)))
	aj = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	f = 0
	goto a
h:
	ad = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	C = h
	goto d
b:
	aF = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn15197(m, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		f = n
		goto a
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	f = aI
	goto a
k:
	F = as
	goto l
m:
	H = az
	goto n
}
func Fn28254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, c, n, J, K, L, N, O, o, q, P, r, l, s, d, Q i
	var R, S, t, T, U, V, W, w, X, Y, k, Z, aa, ab, ac, ad i
	var ae, e, x, af, ag, ah, ai, aj, h, ak, al, am, an, ao, ap, aq i
	var ar, as, at, y, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, z, aI, aJ, aK, aL, aM, A, aN, C, aO, aP, aQ, aR, g i
	var aS, D, aT, aU, aV, aW, aX, aY, E, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, F, a9, ba, f i
	var bb j
	G = m.G0
	c = G - 112
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 228, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 220, 4)))
	m.T0[K].(func(*base.Module, i, i, i, i))(m, n, l0, l4, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn28764(m, l4, 1476389, 10)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l2))+224))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if q == r {
		goto i
	}
	l = q
	s = 1
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if s&1 != 0 {
		goto k
	}
	Q = Fn28764(m, l4, 1553880, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
	switch S {
	case 0:
		goto l
	case 1, 2:
		goto m
	case 3:
		goto n
	default:
	}
f:
	F = *I(p.Add(a, u(l)))
	if F != r {
		l = F
		s = 0
		goto j
	}
i:
	a9 = Fn9813(m, l4, 41)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = a9
c:
	m.G0 = c + 112
	return f
a:
	return 0
e:
	f = 1
	goto c
h:
	aU = *I(p.Add(a, v(u(d))+136))
	if aU != 2 {
		goto o
	}
	aV = Fn28764(m, l4, 105096, 7)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		f = k
		goto c
	}
o:
	aX = Fn28764(m, l4, 1519764, 6)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		f = k
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 228, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 220, 4)))
	m.T0[a0].(func(*base.Module, i, i, i, i))(m, E, l0, l4, l3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(d))+136))
	if a2 == 2 {
		goto f
	}
	a3 = i(*H(p.Add(a, v(u(d))+142)))
	a4 = *I(p.Add(a, v(u(d))+144))
	Fn28252(m, l0, l4, l3, 1, a3, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = i(*H(p.Add(a, v(u(d))+140)))
	a7 = *I(p.Add(a, v(u(d))+184))
	Fn28252(m, l0, l4, l3, 0, a6, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto f
d:
	aS = i(*B(p.Add(a, v(u(c))+28)))
	if aS != 1 {
		goto p
	}
	D = 0
	*I(p.Add(a, v(u(c))+24)) = D
	*B(p.Add(a, v(u(c))+28)) = b(D)
	aT = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aT)
	a = m.M
p:
	if g != 0 {
		goto e
	}
	goto h
g:
	g = 0
	goto d
q:
	if aJ != 0 {
		g = h
		goto d
	}
	goto g
n:
	C = 1
	aO = Fn28764(m, l4, 1519758, 12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		f = C
		goto c
	}
	aQ = Fn28254(m, l0, l1, d, l3, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		f = C
		goto c
	}
	goto f
m:
	w = *I(p.Add(a, v(u(d))+4))
	X = Fn9478(m, w)
	a = m.M
	Fn26873(m, l0, l4, w, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 1
	Z = Fn9813(m, l4, 32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		f = k
		goto c
	}
	if l1 != 0 {
		goto r
	}
	ab = Fn28764(m, l4, 1016925, 30)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto h
	}
	f = k
	goto c
l:
	t = *I(p.Add(a, v(u(d))+4))
	T = Fn9478(m, t)
	a = m.M
	Fn26873(m, l0, l4, t, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn28764(m, l4, 12918, 15)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	goto f
r:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 332, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<2)), 0, 4)))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(x)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+12)) = c + 29
	*I(p.Add(a, v(u(c))+16)) = x
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 216, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, e, c+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn28763(m, l4, c+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	h = 1
	if ai != 0 {
		g = h
		goto d
	}
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 316, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto g
	}
	ao = Fn28764(m, l4, 1512217, 15)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		g = h
		goto d
	}
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 308, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	au = Fn9478(m, y)
	a = m.M
	av = Fn28764(m, l4, y, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		g = h
		goto d
	}
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 308, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 1))))
	if aB&32 != 0 {
		goto g
	}
	aC = Fn28764(m, l4, 1521518, 9)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		g = h
		goto d
	}
	aE = *I(p.Add(a, u(e)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 308, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	aI = Fn9478(m, z)
	a = m.M
	aJ = Fn28764(m, l4, z, aI)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		goto q
	}
b:
	aL = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aM != 1 {
		goto s
	}
	A = 0
	*I(p.Add(a, v(u(c))+24)) = A
	*B(p.Add(a, v(u(c))+28)) = b(A)
	aN = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aN)
	a = m.M
s:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
}
func Fn29191(m *base.Module, l0 int32) {
	var aF u
	a := m.M
	var aG, b, ac, ad, ae, af, aH, aI, o, r, w, aJ, f, aK, aL, aM i
	var aN, aO, ag, ah, ai, aj, x, ak, y, z, aP, A, al, q, aQ, am i
	var C, an, D, aR, aS, E, g, aT, F, ao, aU, ap, G, aq, aV, s i
	var d, aW, aX, aY, aZ, a0, a1, a2, H, a3, a4, a5, a6, a7, a8, h i
	var a9, K, ar, ba, as, L, at, c, bb, bc, N, au, bd, O, av, e i
	var aw, P, be, bf, bg, ax, l, bh, Q, R, bi, bj, S, ay, t, az i
	var T, aA, V, bk, W, X, bl, Y, Z, bm, aB, bn, bo, bp, bq, br i
	var bs, n, bt, aa, aC, bu, aD, ab, aE, bv, bw i
	var bx, by, bz j
	_, _, _, _, _, _ = aM, aS, a4, bn, bq, bv
	aG = m.G0
	b = aG - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	ac = b + 12
	*I(p.Add(a, v(u(b))+16)) = ac
	*I(p.Add(a, v(u(b))+12)) = ac
	ad = Fn9563(m, 18367328, 0)
	a = m.M
	if ad != 0 {
		goto l
	}
	ae = 18367328
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18367312, 4)))
	if af == 18367316 {
		goto n
	}
	aH = *I(p.Add(a, v(u(b))+12))
	aI = *I(p.Add(a, v(u(b))+20))
	o = af
	r = aH
	w = aI
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if aJ != l0 {
		ah = r
		ai = w
		goto p
	}
	f = Fn9012(m, 12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = r
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = aO
	*I(p.Add(a, v(u(f))+4)) = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = f
	*I(p.Add(a, v(u(b))+12)) = f
	ag = w + 1
	*I(p.Add(a, v(u(b))+20)) = ag
	ah = f
	ai = ag
p:
	aj = *I(p.Add(a, v(u(o))+4))
	if aj == 0 {
		goto r
	}
	x = aj
s:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ak != 0 {
		x = ak
		goto s
	}
	A = x
t:
	if A != 18367316 {
		o = A
		r = ah
		w = ai
		goto o
	}
n:
	if ad != 0 {
		goto b
	}
	al = 18367328
u:
	aF++
	if aF&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, 18367328, 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, 18367328, 4, 4)))
	am = 0
	C = q & 2147483647
	if C == 1 {
		goto v
	}
	an = q + -1
w:
	if C == 2147483647 {
		goto x
	}
	D = an
y:
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, al, i(0), 4))), base.Ui32(q), base.Ui32(D)))
	if q != aR {
		goto u
	}
	if D != 0 {
		goto b
	}
	if aQ != 0 {
		goto z
	}
	if -1 < q {
		goto b
	}
z:
	aS = Fn9368(m, al, C)
	a = m.M
b:
	E = *I(p.Add(a, v(u(b))+20))
	if E != 0 {
		goto A
	}
	g = b + 12
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if aT == 0 {
		goto c
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	F = *I(p.Add(a, v(u(g))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aU = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = ao
	if F == g {
		goto c
	}
	G = F
B:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Fn9018(m, G, 12)
	a = m.M
	if aq != g {
		G = aq
		goto B
	}
c:
	m.G0 = b + 32
	return
C:
	bv = Fn9629(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	goto c
a:
	bs = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 12
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if bt == 0 {
		goto f
	}
	*I(p.Add(a, v(u(n))+8)) = 0
	aa = *I(p.Add(a, v(u(n))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bu = *I(p.Add(a, u(n)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4))) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = aC
	if aa == n {
		goto f
	}
	ab = aa
D:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	Fn9018(m, ab, 12)
	a = m.M
	if aE != n {
		ab = aE
		goto D
	}
f:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
d:
	return
l:
	ae = 0
	goto m
q:
	aL = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = Fn22857(m, b+28)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
r:
	y = o
E:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != aP {
		y = z
		goto E
	}
	A = z
	goto t
v:
	an = am
	goto w
x:
	D = am
	goto y
A:
	aV = *I(p.Add(a, v(u(b))+16))
	s = aV
F:
	if s == b+12 {
		goto G
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 772, 4)))
	if aW == 2 {
		goto H
	}
g:
	a4 = Fn29193(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn29194(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9018(m, a6, 792)
	a = m.M
	a8 = *I(p.Add(a, v(u(s))+4))
	s = a8
	goto F
G:
	h = b + 12
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if a9 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(h))+8)) = 0
	K = *I(p.Add(a, v(u(h))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ba = *I(p.Add(a, u(h)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = ar
	if K == h {
		goto h
	}
	L = K
I:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn9018(m, L, 12)
	a = m.M
	if at != h {
		L = at
		goto I
	}
h:
	c = Fn9626(m, b+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto d
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = 0
	au = Fn64572(m, bc, 65536, N, N)
	a = m.M
	if au == N {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1
J:
	bd = *I(p.Add(a, u(c)))
	O = 0
	av = Fn64572(m, bd, 2, O, O)
	a = m.M
	if av == O {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 10470
K:
	e = 0
L:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[34]))), 0, 1))))
	if aw == 47 {
		goto i
	}
	if aw == 92 {
		goto i
	}
	e = e + -1
	goto L
H:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 780, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 6204, 4)))
	aZ = Fn9565(m)
	a = m.M
	a0 = Fn9535(m, aY, aZ)
	a = m.M
	if a0 == 0 {
		goto g
	}
	a1 = *I(p.Add(a, v(u(d))+780))
	Fn24125(m, a1)
	a = m.M
	a2 = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(a2+544)), 0, 4)))
	if H == 0 {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 3752, 8))) = 0
	*I(p.Add(a, v(u(H))+520)) = 0
M:
	*I(p.Add(a, v(u(d))+772)) = 3
	a3 = *I(p.Add(a, v(u(d))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 3380, 4))) = 0
	goto g
i:
	P = 0
	if e != -14 {
		l = P
		goto e
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[35]))), 0, 1))))
	if be != 112 {
		l = P
		goto e
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[36]))), 0, 1))))
	if bf != 108 {
		l = P
		goto e
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[37]))), 0, 1))))
	if bg == 95 {
		goto N
	}
	ax = 0
O:
	l = ax
e:
	if l == 0 {
		goto j
	}
	bh = *I(p.Add(a, u(c)))
	Q = 0
	R = Fn64572(m, bh, 512, Q, Q)
	a = m.M
	if R == Q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = l
	bi = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = bi
j:
	bj = *I(p.Add(a, u(c)))
	S = 0
	ay = Fn64572(m, bj, 128, S, S)
	a = m.M
	if ay == S {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 680
P:
	t = 31
Q:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[38]))), 0, 1))))
	if az == 47 {
		goto k
	}
	if az == 92 {
		goto k
	}
	T = -1
	aA = t + T
	if aA != T {
		t = aA
		goto Q
	}
	V = T
R:
	bk = *I(p.Add(a, u(c)))
	W = 0
	X = Fn64572(m, bk, 64, W, W)
	a = m.M
	if X == W {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 30 - V
	*I(p.Add(a, u(X))) = V + 511052
S:
	bl = *I(p.Add(a, u(c)))
	Y = 0
	Z = Fn64572(m, bl, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 35
	*I(p.Add(a, u(Z))) = 23541
T:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = bm
	*I(p.Add(a, u(b))) = E
	if E == 1 {
		goto U
	}
	aB = 202487
V:
	*I(p.Add(a, v(u(b))+4)) = aB
	bn = Fn9627(m, c, 10470, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto W
	}
	goto C
N:
	ax = 305676
	goto O
W:
	bp = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bq = Fn9629(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto d
k:
	V = t
	goto R
U:
	aB = 9359917
	goto V
}
func Fn29588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var ao, x, F, ap, bh, G, bi, aq, ar, I, as, bj, K, bk, at, y d
	var au, L, av, bl, N, bm, aw, ax, O, ay, bn, P, bo, az, z, Q d
	var R, A, S, T, B, U, V, C, W, X, aA, Y, aB, bp, Z, bq d
	var aC, aD, aa, aE, br, ab, bs, aF, aG, ac, aH, bt, ad, bu, aI, aJ d
	var ae, aK, bv, af, bw, aL, aM, ag, aN, bx, ah, by, aO, aP, ai, aQ d
	var bz, aj, bA, aR d
	var bB, b, k, l, n, ak, aS, aT, bC, bD, aU, aV, c, al, aW, aX i
	var bE, bF, aY, aZ, e, am, a0, a1, bG, bH, a2, a3, t, an, a4, a5 i
	var bI, bJ, a6, a7, w, o, q, f, r, bK, E, a8, bL, s, g, a9 i
	var ba, bb, bc, bM i
	var bd, be, bf, bg j
	ao = d(0)
	bB = m.G0
	b = bB - 128
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = l6
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = l5
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = l4
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = l3
	x = base.F64_sub(l6, l5)
	*D(p.Add(a, v(u(b))+80)) = x
	*D(p.Add(a, v(u(b))+72)) = base.F64_sub(l3, l5)
	k = b + 72
	F = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(F, ao) == 0 {
		G = F
		goto l
	}
	ap = base.F64_neg(F)
	*D(p.Add(a, v(u(k))+8)) = ap
	bh = *D(p.Add(a, u(k)))
	*D(p.Add(a, u(k))) = base.F64_neg(bh)
	G = ap
l:
	if base.F64_eq(G, d(0)) != 0 {
		aq = ao
		goto m
	}
	bi = *D(p.Add(a, u(k)))
	aq = base.F64_div(base.F64_mul(bi, d(1e+06)), G)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = aq
	*D(p.Add(a, v(u(b))+56)) = x
	*D(p.Add(a, v(u(b))+48)) = base.F64_sub(l4, l5)
	l = b + 48
	ar = d(0)
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(I, ar) == 0 {
		K = I
		goto n
	}
	as = base.F64_neg(I)
	*D(p.Add(a, v(u(l))+8)) = as
	bj = *D(p.Add(a, u(l)))
	*D(p.Add(a, u(l))) = base.F64_neg(bj)
	K = as
n:
	if base.F64_eq(K, d(0)) != 0 {
		at = ar
		goto o
	}
	bk = *D(p.Add(a, u(l)))
	at = base.F64_div(base.F64_mul(bk, d(1e+06)), K)
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = at
	y = base.F64_sub(l4, l3)
	*D(p.Add(a, v(u(b))+32)) = y
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(l5, l3)
	n = b + 24
	au = d(0)
	L = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_lt(L, au) == 0 {
		N = L
		goto p
	}
	av = base.F64_neg(L)
	*D(p.Add(a, v(u(n))+8)) = av
	bl = *D(p.Add(a, u(n)))
	*D(p.Add(a, u(n))) = base.F64_neg(bl)
	N = av
p:
	if base.F64_eq(N, d(0)) != 0 {
		aw = au
		goto q
	}
	bm = *D(p.Add(a, u(n)))
	aw = base.F64_div(base.F64_mul(bm, d(1e+06)), N)
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = aw
	*D(p.Add(a, v(u(b))+8)) = y
	*D(p.Add(a, u(b))) = base.F64_sub(l6, l3)
	ax = d(0)
	O = *D(p.Add(a, v(u(b))+8))
	if base.F64_lt(O, ax) == 0 {
		P = O
		goto r
	}
	ay = base.F64_neg(O)
	*D(p.Add(a, v(u(b))+8)) = ay
	bn = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(b))) = base.F64_neg(bn)
	P = ay
r:
	if base.F64_eq(P, d(0)) != 0 {
		az = ax
		goto s
	}
	bo = *D(p.Add(a, u(b)))
	az = base.F64_div(base.F64_mul(bo, d(1e+06)), P)
s:
	*D(p.Add(a, v(u(b))+16)) = az
	ak = b + 120
	aS = b + 104
	aT = b + 96
	bC = Fn29370(m, ak, aS)
	a = m.M
	if bC == 0 {
		goto t
	}
	c = 1
a:
	al = b + 112
	aW = b + 104
	aX = b + 96
	bE = Fn29370(m, al, aW)
	a = m.M
	if bE == 0 {
		goto u
	}
	e = 1
b:
	am = b + 104
	a0 = b + 120
	a1 = b + 112
	bG = Fn29370(m, am, a0)
	a = m.M
	if bG == 0 {
		goto v
	}
	t = 1
c:
	an = b + 96
	a4 = b + 120
	a5 = b + 112
	bI = Fn29370(m, an, a4)
	a = m.M
	if bI == 0 {
		goto w
	}
	w = 1
d:
	switch c + -1 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
z:
	switch e + -1 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	if 0 < c {
		goto C
	}
	if e < 1 {
		goto D
	}
C:
	if c < 4 {
		goto e
	}
	if e < 4 {
		goto e
	}
D:
	bK = m.G0
	E = bK - 48
	m.G0 = E
	a8 = Fn29583(m, l0)
	a = m.M
	base.MemoryFill(m, E+8, i(0), i(40))
	bL = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 152, 2))) = h(bL)
	base.MemoryCopy(m, a8+154, E+6, i(42))
	m.G0 = E + 48
E:
	m.G0 = b + 128
	return
t:
	bD = Fn29370(m, ak, aT)
	a = m.M
	if bD != 0 {
		c = 3
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	if base.F64_lt(Q, R) == 0 {
		goto F
	}
	if base.F64_lt(z, Q) != 0 {
		goto f
	}
	if base.F64_gt(z, R) != 0 {
		goto G
	}
	aU = 2
H:
	c = aU
	goto a
f:
	c = 0
	goto a
F:
	if base.F64_gt(z, Q) != 0 {
		goto f
	}
	if base.F64_lt(z, R) != 0 {
		goto I
	}
	aV = 2
J:
	c = aV
	goto a
G:
	aU = 4
	goto H
I:
	aV = 4
	goto J
u:
	bF = Fn29370(m, al, aX)
	a = m.M
	if bF != 0 {
		e = 3
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(S, T) == 0 {
		goto K
	}
	if base.F64_lt(A, S) != 0 {
		goto g
	}
	if base.F64_gt(A, T) != 0 {
		goto L
	}
	aY = 2
M:
	e = aY
	goto b
g:
	e = 0
	goto b
K:
	if base.F64_gt(A, S) != 0 {
		goto g
	}
	if base.F64_lt(A, T) != 0 {
		goto N
	}
	aZ = 2
O:
	e = aZ
	goto b
L:
	aY = 4
	goto M
N:
	aZ = 4
	goto O
v:
	bH = Fn29370(m, am, a1)
	a = m.M
	if bH != 0 {
		t = 3
		goto c
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	if base.F64_lt(U, V) == 0 {
		goto P
	}
	if base.F64_lt(B, U) != 0 {
		goto h
	}
	if base.F64_gt(B, V) != 0 {
		goto Q
	}
	a2 = 2
R:
	t = a2
	goto c
h:
	t = 0
	goto c
P:
	if base.F64_gt(B, U) != 0 {
		goto h
	}
	if base.F64_lt(B, V) != 0 {
		goto S
	}
	a3 = 2
T:
	t = a3
	goto c
Q:
	a2 = 4
	goto R
S:
	a3 = 4
	goto T
w:
	bJ = Fn29370(m, an, a5)
	a = m.M
	if bJ != 0 {
		w = 3
		goto d
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	if base.F64_lt(W, X) == 0 {
		goto U
	}
	if base.F64_lt(C, W) != 0 {
		goto i
	}
	if base.F64_gt(C, X) != 0 {
		goto V
	}
	a6 = 2
W:
	w = a6
	goto d
i:
	w = 0
	goto d
U:
	if base.F64_gt(C, W) != 0 {
		goto i
	}
	if base.F64_lt(C, X) != 0 {
		goto X
	}
	a7 = 2
Y:
	w = a7
	goto d
V:
	a6 = 4
	goto W
X:
	a7 = 4
	goto Y
j:
	aG = d(0)
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ac, aG) == 0 {
		ad = ac
		goto Z
	}
	aH = base.F64_neg(ac)
	*D(p.Add(a, v(u(f))+8)) = aH
	bt = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(f))) = base.F64_neg(bt)
	ad = aH
Z:
	if base.F64_eq(ad, d(0)) != 0 {
		aI = aG
		goto aa
	}
	bu = *D(p.Add(a, u(f)))
	aI = base.F64_div(base.F64_mul(bu, d(1e+06)), ad)
aa:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aI
	goto z
y:
	bd = 4607182418800017408
	*J(p.Add(a, v(u(b))+80)) = bd
	*J(p.Add(a, v(u(b))+72)) = bd
	q = b + 72
	aD = d(0)
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(aa, aD) == 0 {
		ab = aa
		goto ab
	}
	aE = base.F64_neg(aa)
	*D(p.Add(a, v(u(q))+8)) = aE
	br = *D(p.Add(a, u(q)))
	*D(p.Add(a, u(q))) = base.F64_neg(br)
	ab = aE
ab:
	if base.F64_eq(ab, d(0)) != 0 {
		aF = aD
		goto ac
	}
	bs = *D(p.Add(a, u(q)))
	aF = base.F64_div(base.F64_mul(bs, d(1e+06)), ab)
ac:
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = aF
	*J(p.Add(a, v(u(b))+8)) = 4607182418800017408
	*J(p.Add(a, u(b))) = 0
	f = b
	goto j
x:
	*J(p.Add(a, v(u(b))+80)) = 4607182418800017408
	*J(p.Add(a, v(u(b))+72)) = 0
	o = b + 72
	aA = d(0)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_lt(Y, aA) == 0 {
		Z = Y
		goto ad
	}
	aB = base.F64_neg(Y)
	*D(p.Add(a, v(u(o))+8)) = aB
	bp = *D(p.Add(a, u(o)))
	*D(p.Add(a, u(o))) = base.F64_neg(bp)
	Z = aB
ad:
	if base.F64_eq(Z, d(0)) != 0 {
		aC = aA
		goto ae
	}
	bq = *D(p.Add(a, u(o)))
	aC = base.F64_div(base.F64_mul(bq, d(1e+06)), Z)
ae:
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = aC
	*J(p.Add(a, v(u(b))+32)) = 4607182418800017408
	*J(p.Add(a, v(u(b))+24)) = 0
	f = b + 24
	goto j
e:
	if base.F64_lt(y, d(0)) != 0 {
		goto af
	}
	a9 = 0
ag:
	if base.F64_gt(y, d(0)) != 0 {
		goto ah
	}
	ba = a9
ai:
	if base.F64_lt(x, d(0)) != 0 {
		goto aj
	}
	bb = 0
ak:
	if base.F64_gt(x, d(0)) != 0 {
		goto al
	}
	bc = bb
am:
	Fn29599(m, l0, l1, l2, base.B2i32(ba != bc), c, e, t, w, b+72, b+48, b+24, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto an
	}
	goto E
k:
	aP = d(0)
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(ai, aP) == 0 {
		aj = ai
		goto ao
	}
	aQ = base.F64_neg(ai)
	*D(p.Add(a, v(u(g))+8)) = aQ
	bz = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_neg(bz)
	aj = aQ
ao:
	if base.F64_eq(aj, d(0)) != 0 {
		aR = aP
		goto ap
	}
	bA = *D(p.Add(a, u(g)))
	aR = base.F64_div(base.F64_mul(bA, d(1e+06)), aj)
ap:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aR
	goto e
A:
	*J(p.Add(a, v(u(b))+56)) = 4607182418800017408
	*J(p.Add(a, v(u(b))+48)) = 0
	s = b + 48
	aM = d(0)
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if base.F64_lt(ag, aM) == 0 {
		ah = ag
		goto aq
	}
	aN = base.F64_neg(ag)
	*D(p.Add(a, v(u(s))+8)) = aN
	bx = *D(p.Add(a, u(s)))
	*D(p.Add(a, u(s))) = base.F64_neg(bx)
	ah = aN
aq:
	if base.F64_eq(ah, d(0)) != 0 {
		aO = aM
		goto ar
	}
	by = *D(p.Add(a, u(s)))
	aO = base.F64_div(base.F64_mul(by, d(1e+06)), ah)
ar:
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = aO
	bg = 4607182418800017408
	*J(p.Add(a, v(u(b))+32)) = bg
	*J(p.Add(a, v(u(b))+24)) = bg
	g = b + 24
	goto k
B:
	be = 4607182418800017408
	*J(p.Add(a, v(u(b))+56)) = be
	*J(p.Add(a, v(u(b))+48)) = be
	r = b + 48
	aJ = d(0)
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_lt(ae, aJ) == 0 {
		af = ae
		goto as
	}
	aK = base.F64_neg(ae)
	*D(p.Add(a, v(u(r))+8)) = aK
	bv = *D(p.Add(a, u(r)))
	*D(p.Add(a, u(r))) = base.F64_neg(bv)
	af = aK
as:
	if base.F64_eq(af, d(0)) != 0 {
		aL = aJ
		goto at
	}
	bw = *D(p.Add(a, u(r)))
	aL = base.F64_div(base.F64_mul(bw, d(1e+06)), af)
at:
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = aL
	bf = 4607182418800017408
	*J(p.Add(a, v(u(b))+8)) = bf
	*J(p.Add(a, u(b))) = bf
	g = b
	goto k
af:
	a9 = -1
	goto ag
ah:
	ba = 1
	goto ai
aj:
	bb = -1
	goto ak
al:
	bc = 1
	goto am
an:
	return
}
func Fn38014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, P, Q, d, s, R, t, w, S, x, T, U, y, o, V i
	var e, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, f, z, ah i
	var A, ai, aj, ak, g, al, k, am, an, ao, ap, aq, ar, as, at, au i
	var av, h, C, l, D, aw, ax, ay, az, E, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, G, a9 i
	var ba, H, q, bb, bc, bd, J, be, bf, bg, bh, bi, bj, K, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, n, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, L, bP i
	var N, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, O, cb, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm i
	_, _, _ = W, al, bl
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto o
	}
	d = 1
p:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	s = -4
	if u(s) < u(c+s) {
		goto q
	}
	if c != 4 {
		goto d
	}
	R = *I(p.Add(a, v(u(l2))+16))
	if R != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto r
	}
	x = 1
s:
	if x == 0 {
		goto d
	}
	Fn38040(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if U != 2 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = base.B2i32(P != Q)
	goto p
d:
	return
q:
	y = l2 + 32
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	V = *I(p.Add(a, u(l0)))
	switch V + -1 {
	case 0:
		goto t
	default:
		l = o
	case 2:
		goto u
	}
h:
	if c != 2 {
		goto v
	}
	D = l
w:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = *I(p.Add(a, v(u(l0))+8))
	Fn29386(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if E == 70 {
		goto x
	}
	if E != 48 {
		goto y
	}
x:
	aA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aA)
z:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if aD != 1 {
		goto j
	}
	aE = Fn37831(m, l2, y, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto j
	}
	aG = Fn37831(m, l2, l2+96, l6)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto A
	}
	aI = *I(p.Add(a, v(u(l1))+12))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))))
	if aJ != 70 {
		goto B
	}
	aK = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aK)
c:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a8)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto d
r:
	S = Fn29698(m, t, w, l2+100)
	a = m.M
	x = S
	goto s
b:
	return
v:
	switch c + -1 {
	case 0, 2:
		goto C
	default:
		goto a
	}
u:
	switch c + -2 {
	case 0:
		goto D
	case 1:
		goto d
	default:
		C = 0
	}
E:
	*I(p.Add(a, u(l0))) = 0
	l = C
	goto h
t:
	e = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	j = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if X != Y {
		f = j
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if Z != aa {
		f = j
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if ab == ac {
		goto F
	}
	ad = Fn29699(m, l2+56)
	a = m.M
	if ad == 0 {
		f = j
		goto e
	}
	ae = *I(p.Add(a, v(u(e))+48))
	af = *I(p.Add(a, v(u(l2))+48))
	if ae+1 != af {
		f = j
		goto e
	}
F:
	ag = Fn29651(m, e, l2)
	a = m.M
	f = ag
e:
	if f != 0 {
		goto G
	}
	z = 0
	*I(p.Add(a, u(l0))) = z
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 2, 1))))
	if A == 70 {
		goto H
	}
	if A != 48 {
		goto I
	}
H:
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
J:
	l = z
	goto h
G:
	if c != 2 {
		l = o
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	D = 1
	goto w
I:
	aj = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aj+-58)&255) {
		goto K
	}
	ak = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ak)
K:
	goto J
D:
	g = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if am != an {
		h = k
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if ao != ap {
		h = k
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aq == ar {
		goto L
	}
	as = Fn29699(m, l2+56)
	a = m.M
	if as == 0 {
		h = k
		goto f
	}
	at = *I(p.Add(a, v(u(g))+48))
	au = *I(p.Add(a, v(u(l2))+48))
	if at+1 != au {
		h = k
		goto f
	}
L:
	av = Fn29651(m, g, l2)
	a = m.M
	h = av
f:
	C = h
	goto E
y:
	aB = i(*B(p.Add(a, u(l1))))
	if 246 < u((aB+-58)&255) {
		goto M
	}
	aC = 49
	*B(p.Add(a, u(l1))) = b(aC)
M:
	goto z
j:
	if D|base.B2i32(ax != aw) != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l2))+88))
	if aS == 1 {
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aT&1 != 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 2, 1))))
	if F == 70 {
		goto N
	}
	if F != 48 {
		goto O
	}
N:
	aV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aV)
P:
	if d == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+40))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ*20)), 4, 4)))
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
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 5, 1))))
	if a4 != 70 {
		goto Q
	}
	a5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a5)
R:
	goto c
A:
	aN = *I(p.Add(a, v(u(l1))+12))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 3, 1))))
	if aO != 70 {
		goto S
	}
	aP = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aP)
T:
	goto c
B:
	aL = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aL+-58)&255) {
		goto U
	}
	aM = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aM)
U:
	goto c
S:
	aQ = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((aQ+-58)&255) {
		goto V
	}
	aR = 48
	*B(p.Add(a, v(u(l1))+3)) = b(aR)
V:
	goto T
O:
	aW = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aW+-58)&255) {
		goto W
	}
	aX = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aX)
W:
	goto P
Q:
	a6 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a6+-58)&255) {
		goto X
	}
	a7 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a7)
X:
	goto R
C:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	a9 = *I(p.Add(a, v(u(l0))+8))
	ba = *I(p.Add(a, v(u(l0))+12))
	if a9 != ba {
		goto Y
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		goto Z
	}
	if G&1 != 0 {
		goto k
	}
Z:
	if H != 0 {
		goto l
	}
	q = 1
	bb = *I(p.Add(a, v(u(l2))+88))
	if bb == q {
		n = q
		goto i
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bc&1 != 0 {
		n = q
		goto i
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 2, 1))))
	if J == 70 {
		goto aa
	}
	if J != 48 {
		goto ab
	}
aa:
	be = 1
	*B(p.Add(a, v(u(l1))+9)) = b(be)
ac:
	n = 1
i:
	bE = *I(p.Add(a, v(u(l2))+16))
	if bE != 2 {
		goto ad
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if bG != 70 {
		goto ae
	}
	bH = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bH)
af:
	if d == 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bL = *I(p.Add(a, v(u(l2))+40))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bL*20)), 4, 4)))
	bN = Fn29384(m, l5, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN != 0 {
		goto m
	}
	goto a
k:
	bh = *I(p.Add(a, v(u(l2))+32))
	bi = *I(p.Add(a, v(u(l0))+8))
	bj = *I(p.Add(a, v(u(l0))+12))
	K = Fn29701(m, bi, bj, l2+100)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+12))
	if K == bk {
		goto n
	}
	bl = Fn29702(m, l0+8, K)
	a = m.M
	bm = *I(p.Add(a, v(u(l0))+8))
	bn = *I(p.Add(a, v(u(l0))+12))
	if bm != bn {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = bh
n:
	bo = *I(p.Add(a, v(u(l2))+88))
	if bo != 2 {
		goto ag
	}
	if c != 3 {
		goto a
	}
	bp = Fn29383(m, l5, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		goto a
	}
	br = Fn37831(m, l2, l2+96, l6)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br == 0 {
		goto ah
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 1))))
	if bu != 70 {
		goto ai
	}
	bv = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bv)
aj:
	goto a
l:
	n = 0
	goto i
Y:
	if G&1 != 0 {
		goto k
	}
	goto l
ab:
	bf = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((bf+-58)&255) {
		goto ak
	}
	bg = 49
	*B(p.Add(a, v(u(l1))+2)) = b(bg)
ak:
	goto ac
ag:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bD)
	goto a
ah:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 3, 1))))
	if bz != 70 {
		goto al
	}
	bA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bA)
am:
	goto a
ai:
	bw = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bw+-58)&255) {
		goto an
	}
	bx = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bx)
an:
	goto aj
al:
	bB = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bB+-58)&255) {
		goto ao
	}
	bC = 48
	*B(p.Add(a, v(u(l1))+3)) = b(bC)
ao:
	goto am
m:
	ci = *I(p.Add(a, v(u(l1))+12))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 5, 1))))
	if cj != 70 {
		goto ap
	}
	ck = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ck)
aq:
	goto a
ad:
	L = Fn37831(m, l2, y, l5)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	N = Fn37831(m, l2, l2+96, l6)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if L == 0 {
		goto ar
	}
	if N == 0 {
		goto as
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 1))))
	if bS != 70 {
		goto at
	}
	bT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bT)
g:
	if d == 0 {
		goto a
	}
	O = 1
	if n&(base.B2i32(c == 3)|(L^O)) != O {
		goto a
	}
	cb = *I(p.Add(a, v(u(l2))+88))
	if cb == 1 {
		goto a
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if cc&1 != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ce = *I(p.Add(a, v(u(l2))+40))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(cd+ce*20)), 4, 4)))
	cg = Fn29384(m, l5, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg == 0 {
		goto a
	}
	goto m
ae:
	bI = i(*B(p.Add(a, u(l1))))
	if 245 < u((bI+-58)&255) {
		goto au
	}
	bJ = 48
	*B(p.Add(a, u(l1))) = b(bJ)
au:
	goto af
ar:
	if N == 0 {
		goto av
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 1, 1))))
	if b2 != 70 {
		goto aw
	}
	b3 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b3)
ax:
	goto g
as:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 3, 1))))
	if bX != 70 {
		goto ay
	}
	bY = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bY)
az:
	goto g
at:
	bU = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bU+-58)&255) {
		goto aA
	}
	bV = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bV)
aA:
	goto g
ay:
	bZ = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bZ+-58)&255) {
		goto aB
	}
	b0 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b0)
aB:
	goto az
av:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	if b7 != 70 {
		goto aC
	}
	b8 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b8)
aD:
	goto g
aw:
	b4 = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((b4+-58)&255) {
		goto aE
	}
	b5 = 48
	*B(p.Add(a, v(u(l1))+1)) = b(b5)
aE:
	goto ax
aC:
	b9 = i(*B(p.Add(a, u(l1))))
	if 245 < u((b9+-58)&255) {
		goto aF
	}
	ca = 48
	*B(p.Add(a, u(l1))) = b(ca)
aF:
	goto aD
ap:
	cl = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((cl+-58)&255) {
		goto aG
	}
	cm = 48
	*B(p.Add(a, v(u(l1))+5)) = b(cm)
aG:
	goto aq
}
func Fn38016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, s, Q, R, d, t, S, w, x, T, y, U, V, z, o, q i
	var W, e, X, j, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, f, A i
	var ai, C, aj, ak, al, g, am, k, an, ao, ap, aq, ar, as, at, au i
	var av, aw, h, D, l, E, ax, ay, az, aA, F, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var G, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, H i
	var ba, bb, J, r, bc, bd, be, K, bf, bg, bh, bi, bj, bk, L, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, n, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, N i
	var bQ, O, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, P, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm, cn i
	_, _, _ = X, am, bm
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s != 0 {
		goto o
	}
	d = 1
p:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 100
	t = -4
	if u(t) < u(c+t) {
		goto q
	}
	if c != 4 {
		goto d
	}
	S = *I(p.Add(a, v(u(l2))+16))
	if S != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+12))
	if w != x {
		goto r
	}
	y = 1
s:
	if y == 0 {
		goto d
	}
	Fn38043(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if V != 2 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	d = base.B2i32(Q != R)
	goto p
d:
	return
q:
	z = l2 + 96
	o = l2 + 32
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = q
	W = *I(p.Add(a, u(l0)))
	switch W + -1 {
	case 0:
		goto t
	default:
		l = q
	case 2:
		goto u
	}
h:
	if c != 2 {
		goto v
	}
	E = l
w:
	ax = *I(p.Add(a, v(u(l0))+12))
	ay = *I(p.Add(a, v(u(l0))+8))
	Fn29393(m, l0, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if F == 70 {
		goto x
	}
	if F != 48 {
		goto y
	}
x:
	aB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aB)
z:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aE != 1 {
		goto j
	}
	aF = Fn37831(m, l2, z, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		goto j
	}
	aH = Fn37831(m, l2, o, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		goto A
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 1))))
	if aK != 70 {
		goto B
	}
	aL = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aL)
c:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a9)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto d
r:
	T = Fn29698(m, w, x, l2+36)
	a = m.M
	y = T
	goto s
b:
	return
v:
	switch c + -1 {
	case 0, 2:
		goto C
	default:
		goto a
	}
u:
	switch c + -2 {
	case 0:
		goto D
	case 1:
		goto d
	default:
		D = 0
	}
E:
	*I(p.Add(a, u(l0))) = 0
	l = D
	goto h
t:
	e = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	j = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if Y != Z {
		f = j
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aa != ab {
		f = j
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ac == ad {
		goto F
	}
	ae = Fn29699(m, l2+120)
	a = m.M
	if ae == 0 {
		f = j
		goto e
	}
	af = *I(p.Add(a, v(u(e))+112))
	ag = *I(p.Add(a, v(u(l2))+112))
	if af+1 != ag {
		f = j
		goto e
	}
F:
	ah = Fn29651(m, e, l2)
	a = m.M
	f = ah
e:
	if f != 0 {
		goto G
	}
	A = 0
	*I(p.Add(a, u(l0))) = A
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 6, 1))))
	if C == 70 {
		goto H
	}
	if C != 48 {
		goto I
	}
H:
	aj = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aj)
J:
	l = A
	goto h
G:
	if c != 2 {
		l = q
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	E = 1
	goto w
I:
	ak = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((ak+-58)&255) {
		goto K
	}
	al = 49
	*B(p.Add(a, v(u(l1))+6)) = b(al)
K:
	goto J
D:
	g = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	k = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if an != ao {
		h = k
		goto f
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ap != aq {
		h = k
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ar == as {
		goto L
	}
	at = Fn29699(m, l2+120)
	a = m.M
	if at == 0 {
		h = k
		goto f
	}
	au = *I(p.Add(a, v(u(g))+112))
	av = *I(p.Add(a, v(u(l2))+112))
	if au+1 != av {
		h = k
		goto f
	}
L:
	aw = Fn29651(m, g, l2)
	a = m.M
	h = aw
f:
	D = h
	goto E
y:
	aC = i(*B(p.Add(a, u(l1))))
	if 246 < u((aC+-58)&255) {
		goto M
	}
	aD = 49
	*B(p.Add(a, u(l1))) = b(aD)
M:
	goto z
j:
	if E|base.B2i32(ay != ax) != 0 {
		goto c
	}
	aT = *I(p.Add(a, v(u(l2))+152))
	if aT == 1 {
		goto c
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aU&1 != 0 {
		goto c
	}
	aV = *I(p.Add(a, v(u(l1))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 6, 1))))
	if G == 70 {
		goto N
	}
	if G != 48 {
		goto O
	}
N:
	aW = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aW)
P:
	if d == 0 {
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l2))+104))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+a0*20)), 4, 4)))
	a2 = Fn29384(m, l5, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+12))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 7, 1))))
	if a5 != 70 {
		goto Q
	}
	a6 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a6)
R:
	goto c
A:
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 1, 1))))
	if aP != 70 {
		goto S
	}
	aQ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aQ)
T:
	goto c
B:
	aM = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aM+-58)&255) {
		goto U
	}
	aN = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aN)
U:
	goto c
S:
	aR = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((aR+-58)&255) {
		goto V
	}
	aS = 48
	*B(p.Add(a, v(u(l1))+1)) = b(aS)
V:
	goto T
O:
	aX = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aX+-58)&255) {
		goto W
	}
	aY = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aY)
W:
	goto P
Q:
	a7 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a7+-58)&255) {
		goto X
	}
	a8 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a8)
X:
	goto R
C:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
	ba = *I(p.Add(a, v(u(l0))+8))
	bb = *I(p.Add(a, v(u(l0))+12))
	if ba != bb {
		goto Y
	}
	J = *I(p.Add(a, u(l0)))
	if J == 0 {
		goto Z
	}
	if H&1 != 0 {
		goto k
	}
Z:
	if J != 0 {
		goto l
	}
	r = 1
	bc = *I(p.Add(a, v(u(l2))+152))
	if bc == r {
		n = r
		goto i
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bd&1 != 0 {
		n = r
		goto i
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 6, 1))))
	if K == 70 {
		goto aa
	}
	if K != 48 {
		goto ab
	}
aa:
	bf = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bf)
ac:
	n = 1
i:
	bF = *I(p.Add(a, v(u(l2))+16))
	if bF != 2 {
		goto ad
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	if bH != 70 {
		goto ae
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bI)
af:
	if d == 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bM = *I(p.Add(a, v(u(l2))+104))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+bM*20)), 4, 4)))
	bO = Fn29384(m, l5, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if bO != 0 {
		goto m
	}
	goto a
k:
	bi = *I(p.Add(a, v(u(l2))+96))
	bj = *I(p.Add(a, v(u(l0))+8))
	bk = *I(p.Add(a, v(u(l0))+12))
	L = Fn29701(m, bj, bk, l2+36)
	a = m.M
	bl = *I(p.Add(a, v(u(l0))+12))
	if L == bl {
		goto n
	}
	bm = Fn29702(m, l0+8, L)
	a = m.M
	bn = *I(p.Add(a, v(u(l0))+8))
	bo = *I(p.Add(a, v(u(l0))+12))
	if bn != bo {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = bi
n:
	bp = *I(p.Add(a, v(u(l2))+152))
	if bp != 2 {
		goto ag
	}
	if c != 3 {
		goto a
	}
	bq = Fn29383(m, l5, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq == 0 {
		goto a
	}
	bs = Fn37831(m, l2, o, l6)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto ah
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 1))))
	if bv != 70 {
		goto ai
	}
	bw = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bw)
aj:
	goto a
l:
	n = 0
	goto i
Y:
	if H&1 != 0 {
		goto k
	}
	goto l
ab:
	bg = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((bg+-58)&255) {
		goto ak
	}
	bh = 49
	*B(p.Add(a, v(u(l1))+6)) = b(bh)
ak:
	goto ac
ag:
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bE)
	goto a
ah:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 1, 1))))
	if bA != 70 {
		goto al
	}
	bB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bB)
am:
	goto a
ai:
	bx = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bx+-58)&255) {
		goto an
	}
	by = 48
	*B(p.Add(a, v(u(l1))+4)) = b(by)
an:
	goto aj
al:
	bC = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((bC+-58)&255) {
		goto ao
	}
	bD = 48
	*B(p.Add(a, v(u(l1))+1)) = b(bD)
ao:
	goto am
m:
	cj = *I(p.Add(a, v(u(l1))+12))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 7, 1))))
	if ck != 70 {
		goto ap
	}
	cl = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cl)
aq:
	goto a
ad:
	N = Fn37831(m, l2, z, l5)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	O = Fn37831(m, l2, o, l6)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if N == 0 {
		goto ar
	}
	if O == 0 {
		goto as
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 1))))
	if bT != 70 {
		goto at
	}
	bU = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bU)
g:
	if d == 0 {
		goto a
	}
	P = 1
	if n&(base.B2i32(c == 3)|(N^P)) != P {
		goto a
	}
	cc = *I(p.Add(a, v(u(l2))+152))
	if cc == 1 {
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if cd&1 != 0 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cf = *I(p.Add(a, v(u(l2))+104))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce+cf*20)), 4, 4)))
	ch = Fn29384(m, l5, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ch == 0 {
		goto a
	}
	goto m
ae:
	bJ = i(*B(p.Add(a, u(l1))))
	if 245 < u((bJ+-58)&255) {
		goto au
	}
	bK = 48
	*B(p.Add(a, u(l1))) = b(bK)
au:
	goto af
ar:
	if O == 0 {
		goto av
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 3, 1))))
	if b3 != 70 {
		goto aw
	}
	b4 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b4)
ax:
	goto g
as:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 1, 1))))
	if bY != 70 {
		goto ay
	}
	bZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bZ)
az:
	goto g
at:
	bV = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bV+-58)&255) {
		goto aA
	}
	bW = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bW)
aA:
	goto g
ay:
	b0 = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((b0+-58)&255) {
		goto aB
	}
	b1 = 48
	*B(p.Add(a, v(u(l1))+1)) = b(b1)
aB:
	goto az
av:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if b8 != 70 {
		goto aC
	}
	b9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b9)
aD:
	goto g
aw:
	b5 = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((b5+-58)&255) {
		goto aE
	}
	b6 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b6)
aE:
	goto ax
aC:
	ca = i(*B(p.Add(a, u(l1))))
	if 245 < u((ca+-58)&255) {
		goto aF
	}
	cb = 48
	*B(p.Add(a, u(l1))) = b(cb)
aF:
	goto aD
ap:
	cm = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((cm+-58)&255) {
		goto aG
	}
	cn = 48
	*B(p.Add(a, v(u(l1))+7)) = b(cn)
aG:
	goto aq
}
func Fn38335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, P, Q, d, s, R, t, w, S, x, T, U, y, o, V i
	var e, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, f, z, ah i
	var A, ai, aj, ak, g, al, k, am, an, ao, ap, aq, ar, as, at, au i
	var av, h, C, l, D, aw, ax, ay, az, E, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, G, a9 i
	var ba, H, q, bb, bc, bd, J, be, bf, bg, bh, bi, bj, K, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, n, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, L, bP i
	var N, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, O, cb, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm i
	_, _, _ = W, al, bl
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto o
	}
	d = 1
p:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	s = -4
	if u(s) < u(c+s) {
		goto q
	}
	if c != 4 {
		goto d
	}
	R = *I(p.Add(a, v(u(l2))+16))
	if R != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto r
	}
	x = 1
s:
	if x == 0 {
		goto d
	}
	Fn38352(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if U != 2 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = base.B2i32(P != Q)
	goto p
d:
	return
q:
	y = l2 + 32
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	V = *I(p.Add(a, u(l0)))
	switch V + -1 {
	case 0:
		goto t
	default:
		l = o
	case 2:
		goto u
	}
h:
	if c != 2 {
		goto v
	}
	D = l
w:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = *I(p.Add(a, v(u(l0))+8))
	Fn29339(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if E == 70 {
		goto x
	}
	if E != 48 {
		goto y
	}
x:
	aA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aA)
z:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if aD != 1 {
		goto j
	}
	aE = Fn37794(m, l2, y, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto j
	}
	aG = Fn37794(m, l2, l2+96, l6)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto A
	}
	aI = *I(p.Add(a, v(u(l1))+12))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))))
	if aJ != 70 {
		goto B
	}
	aK = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aK)
c:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a8)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto d
r:
	S = Fn30137(m, t, w, l2+100)
	a = m.M
	x = S
	goto s
b:
	return
v:
	switch c + -1 {
	case 0, 2:
		goto C
	default:
		goto a
	}
u:
	switch c + -2 {
	case 0:
		goto D
	case 1:
		goto d
	default:
		C = 0
	}
E:
	*I(p.Add(a, u(l0))) = 0
	l = C
	goto h
t:
	e = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	j = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if X != Y {
		f = j
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if Z != aa {
		f = j
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if ab == ac {
		goto F
	}
	ad = Fn29699(m, l2+56)
	a = m.M
	if ad == 0 {
		f = j
		goto e
	}
	ae = *I(p.Add(a, v(u(e))+48))
	af = *I(p.Add(a, v(u(l2))+48))
	if ae+1 != af {
		f = j
		goto e
	}
F:
	ag = Fn30112(m, e, l2)
	a = m.M
	f = ag
e:
	if f != 0 {
		goto G
	}
	z = 0
	*I(p.Add(a, u(l0))) = z
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 2, 1))))
	if A == 70 {
		goto H
	}
	if A != 48 {
		goto I
	}
H:
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
J:
	l = z
	goto h
G:
	if c != 2 {
		l = o
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	D = 1
	goto w
I:
	aj = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aj+-58)&255) {
		goto K
	}
	ak = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ak)
K:
	goto J
D:
	g = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if am != an {
		h = k
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if ao != ap {
		h = k
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aq == ar {
		goto L
	}
	as = Fn29699(m, l2+56)
	a = m.M
	if as == 0 {
		h = k
		goto f
	}
	at = *I(p.Add(a, v(u(g))+48))
	au = *I(p.Add(a, v(u(l2))+48))
	if at+1 != au {
		h = k
		goto f
	}
L:
	av = Fn30112(m, g, l2)
	a = m.M
	h = av
f:
	C = h
	goto E
y:
	aB = i(*B(p.Add(a, u(l1))))
	if 246 < u((aB+-58)&255) {
		goto M
	}
	aC = 49
	*B(p.Add(a, u(l1))) = b(aC)
M:
	goto z
j:
	if D|base.B2i32(ax != aw) != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l2))+88))
	if aS == 1 {
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aT&1 != 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 2, 1))))
	if F == 70 {
		goto N
	}
	if F != 48 {
		goto O
	}
N:
	aV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aV)
P:
	if d == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+40))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ*20)), 4, 4)))
	a1 = Fn29337(m, l5, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 == 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 5, 1))))
	if a4 != 70 {
		goto Q
	}
	a5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a5)
R:
	goto c
A:
	aN = *I(p.Add(a, v(u(l1))+12))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 3, 1))))
	if aO != 70 {
		goto S
	}
	aP = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aP)
T:
	goto c
B:
	aL = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aL+-58)&255) {
		goto U
	}
	aM = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aM)
U:
	goto c
S:
	aQ = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((aQ+-58)&255) {
		goto V
	}
	aR = 48
	*B(p.Add(a, v(u(l1))+3)) = b(aR)
V:
	goto T
O:
	aW = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aW+-58)&255) {
		goto W
	}
	aX = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aX)
W:
	goto P
Q:
	a6 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a6+-58)&255) {
		goto X
	}
	a7 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a7)
X:
	goto R
C:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	a9 = *I(p.Add(a, v(u(l0))+8))
	ba = *I(p.Add(a, v(u(l0))+12))
	if a9 != ba {
		goto Y
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		goto Z
	}
	if G&1 != 0 {
		goto k
	}
Z:
	if H != 0 {
		goto l
	}
	q = 1
	bb = *I(p.Add(a, v(u(l2))+88))
	if bb == q {
		n = q
		goto i
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bc&1 != 0 {
		n = q
		goto i
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 2, 1))))
	if J == 70 {
		goto aa
	}
	if J != 48 {
		goto ab
	}
aa:
	be = 1
	*B(p.Add(a, v(u(l1))+9)) = b(be)
ac:
	n = 1
i:
	bE = *I(p.Add(a, v(u(l2))+16))
	if bE != 2 {
		goto ad
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if bG != 70 {
		goto ae
	}
	bH = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bH)
af:
	if d == 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bL = *I(p.Add(a, v(u(l2))+40))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bL*20)), 4, 4)))
	bN = Fn29337(m, l5, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN != 0 {
		goto m
	}
	goto a
k:
	bh = *I(p.Add(a, v(u(l2))+32))
	bi = *I(p.Add(a, v(u(l0))+8))
	bj = *I(p.Add(a, v(u(l0))+12))
	K = Fn30139(m, bi, bj, l2+100)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+12))
	if K == bk {
		goto n
	}
	bl = Fn30140(m, l0+8, K)
	a = m.M
	bm = *I(p.Add(a, v(u(l0))+8))
	bn = *I(p.Add(a, v(u(l0))+12))
	if bm != bn {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = bh
n:
	bo = *I(p.Add(a, v(u(l2))+88))
	if bo != 2 {
		goto ag
	}
	if c != 3 {
		goto a
	}
	bp = Fn29336(m, l5, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		goto a
	}
	br = Fn37794(m, l2, l2+96, l6)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br == 0 {
		goto ah
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 1))))
	if bu != 70 {
		goto ai
	}
	bv = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bv)
aj:
	goto a
l:
	n = 0
	goto i
Y:
	if G&1 != 0 {
		goto k
	}
	goto l
ab:
	bf = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((bf+-58)&255) {
		goto ak
	}
	bg = 49
	*B(p.Add(a, v(u(l1))+2)) = b(bg)
ak:
	goto ac
ag:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bD)
	goto a
ah:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 3, 1))))
	if bz != 70 {
		goto al
	}
	bA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bA)
am:
	goto a
ai:
	bw = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bw+-58)&255) {
		goto an
	}
	bx = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bx)
an:
	goto aj
al:
	bB = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bB+-58)&255) {
		goto ao
	}
	bC = 48
	*B(p.Add(a, v(u(l1))+3)) = b(bC)
ao:
	goto am
m:
	ci = *I(p.Add(a, v(u(l1))+12))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 5, 1))))
	if cj != 70 {
		goto ap
	}
	ck = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ck)
aq:
	goto a
ad:
	L = Fn37794(m, l2, y, l5)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	N = Fn37794(m, l2, l2+96, l6)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if L == 0 {
		goto ar
	}
	if N == 0 {
		goto as
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 1))))
	if bS != 70 {
		goto at
	}
	bT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bT)
g:
	if d == 0 {
		goto a
	}
	O = 1
	if n&(base.B2i32(c == 3)|(L^O)) != O {
		goto a
	}
	cb = *I(p.Add(a, v(u(l2))+88))
	if cb == 1 {
		goto a
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if cc&1 != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ce = *I(p.Add(a, v(u(l2))+40))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(cd+ce*20)), 4, 4)))
	cg = Fn29337(m, l5, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg == 0 {
		goto a
	}
	goto m
ae:
	bI = i(*B(p.Add(a, u(l1))))
	if 245 < u((bI+-58)&255) {
		goto au
	}
	bJ = 48
	*B(p.Add(a, u(l1))) = b(bJ)
au:
	goto af
ar:
	if N == 0 {
		goto av
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 1, 1))))
	if b2 != 70 {
		goto aw
	}
	b3 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b3)
ax:
	goto g
as:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 3, 1))))
	if bX != 70 {
		goto ay
	}
	bY = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bY)
az:
	goto g
at:
	bU = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bU+-58)&255) {
		goto aA
	}
	bV = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bV)
aA:
	goto g
ay:
	bZ = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bZ+-58)&255) {
		goto aB
	}
	b0 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b0)
aB:
	goto az
av:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	if b7 != 70 {
		goto aC
	}
	b8 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b8)
aD:
	goto g
aw:
	b4 = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((b4+-58)&255) {
		goto aE
	}
	b5 = 48
	*B(p.Add(a, v(u(l1))+1)) = b(b5)
aE:
	goto ax
aC:
	b9 = i(*B(p.Add(a, u(l1))))
	if 245 < u((b9+-58)&255) {
		goto aF
	}
	ca = 48
	*B(p.Add(a, u(l1))) = b(ca)
aF:
	goto aD
ap:
	cl = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((cl+-58)&255) {
		goto aG
	}
	cm = 48
	*B(p.Add(a, v(u(l1))+5)) = b(cm)
aG:
	goto aq
}
func Fn38337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, s, Q, R, d, t, S, w, x, T, y, U, V, z, o, q i
	var W, e, X, j, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, f, A i
	var ai, C, aj, ak, al, g, am, k, an, ao, ap, aq, ar, as, at, au i
	var av, aw, h, D, l, E, ax, ay, az, aA, F, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var G, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, H i
	var ba, bb, J, r, bc, bd, be, K, bf, bg, bh, bi, bj, bk, L, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, n, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, N i
	var bQ, O, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, P, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm, cn i
	_, _, _ = X, am, bm
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s != 0 {
		goto o
	}
	d = 1
p:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 100
	t = -4
	if u(t) < u(c+t) {
		goto q
	}
	if c != 4 {
		goto d
	}
	S = *I(p.Add(a, v(u(l2))+16))
	if S != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+12))
	if w != x {
		goto r
	}
	y = 1
s:
	if y == 0 {
		goto d
	}
	Fn38353(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if V != 2 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	d = base.B2i32(Q != R)
	goto p
d:
	return
q:
	z = l2 + 96
	o = l2 + 32
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = q
	W = *I(p.Add(a, u(l0)))
	switch W + -1 {
	case 0:
		goto t
	default:
		l = q
	case 2:
		goto u
	}
h:
	if c != 2 {
		goto v
	}
	E = l
w:
	ax = *I(p.Add(a, v(u(l0))+12))
	ay = *I(p.Add(a, v(u(l0))+8))
	Fn29346(m, l0, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if F == 70 {
		goto x
	}
	if F != 48 {
		goto y
	}
x:
	aB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aB)
z:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aE != 1 {
		goto j
	}
	aF = Fn37794(m, l2, z, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		goto j
	}
	aH = Fn37794(m, l2, o, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		goto A
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 1))))
	if aK != 70 {
		goto B
	}
	aL = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aL)
c:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a9)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto d
r:
	T = Fn30137(m, w, x, l2+36)
	a = m.M
	y = T
	goto s
b:
	return
v:
	switch c + -1 {
	case 0, 2:
		goto C
	default:
		goto a
	}
u:
	switch c + -2 {
	case 0:
		goto D
	case 1:
		goto d
	default:
		D = 0
	}
E:
	*I(p.Add(a, u(l0))) = 0
	l = D
	goto h
t:
	e = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	j = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if Y != Z {
		f = j
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aa != ab {
		f = j
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ac == ad {
		goto F
	}
	ae = Fn29699(m, l2+120)
	a = m.M
	if ae == 0 {
		f = j
		goto e
	}
	af = *I(p.Add(a, v(u(e))+112))
	ag = *I(p.Add(a, v(u(l2))+112))
	if af+1 != ag {
		f = j
		goto e
	}
F:
	ah = Fn30112(m, e, l2)
	a = m.M
	f = ah
e:
	if f != 0 {
		goto G
	}
	A = 0
	*I(p.Add(a, u(l0))) = A
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 6, 1))))
	if C == 70 {
		goto H
	}
	if C != 48 {
		goto I
	}
H:
	aj = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aj)
J:
	l = A
	goto h
G:
	if c != 2 {
		l = q
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	E = 1
	goto w
I:
	ak = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((ak+-58)&255) {
		goto K
	}
	al = 49
	*B(p.Add(a, v(u(l1))+6)) = b(al)
K:
	goto J
D:
	g = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	k = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if an != ao {
		h = k
		goto f
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ap != aq {
		h = k
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ar == as {
		goto L
	}
	at = Fn29699(m, l2+120)
	a = m.M
	if at == 0 {
		h = k
		goto f
	}
	au = *I(p.Add(a, v(u(g))+112))
	av = *I(p.Add(a, v(u(l2))+112))
	if au+1 != av {
		h = k
		goto f
	}
L:
	aw = Fn30112(m, g, l2)
	a = m.M
	h = aw
f:
	D = h
	goto E
y:
	aC = i(*B(p.Add(a, u(l1))))
	if 246 < u((aC+-58)&255) {
		goto M
	}
	aD = 49
	*B(p.Add(a, u(l1))) = b(aD)
M:
	goto z
j:
	if E|base.B2i32(ay != ax) != 0 {
		goto c
	}
	aT = *I(p.Add(a, v(u(l2))+152))
	if aT == 1 {
		goto c
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aU&1 != 0 {
		goto c
	}
	aV = *I(p.Add(a, v(u(l1))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 6, 1))))
	if G == 70 {
		goto N
	}
	if G != 48 {
		goto O
	}
N:
	aW = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aW)
P:
	if d == 0 {
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l2))+104))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+a0*20)), 4, 4)))
	a2 = Fn29337(m, l5, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+12))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 7, 1))))
	if a5 != 70 {
		goto Q
	}
	a6 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a6)
R:
	goto c
A:
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 1, 1))))
	if aP != 70 {
		goto S
	}
	aQ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aQ)
T:
	goto c
B:
	aM = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aM+-58)&255) {
		goto U
	}
	aN = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aN)
U:
	goto c
S:
	aR = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((aR+-58)&255) {
		goto V
	}
	aS = 48
	*B(p.Add(a, v(u(l1))+1)) = b(aS)
V:
	goto T
O:
	aX = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aX+-58)&255) {
		goto W
	}
	aY = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aY)
W:
	goto P
Q:
	a7 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a7+-58)&255) {
		goto X
	}
	a8 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a8)
X:
	goto R
C:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
	ba = *I(p.Add(a, v(u(l0))+8))
	bb = *I(p.Add(a, v(u(l0))+12))
	if ba != bb {
		goto Y
	}
	J = *I(p.Add(a, u(l0)))
	if J == 0 {
		goto Z
	}
	if H&1 != 0 {
		goto k
	}
Z:
	if J != 0 {
		goto l
	}
	r = 1
	bc = *I(p.Add(a, v(u(l2))+152))
	if bc == r {
		n = r
		goto i
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bd&1 != 0 {
		n = r
		goto i
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 6, 1))))
	if K == 70 {
		goto aa
	}
	if K != 48 {
		goto ab
	}
aa:
	bf = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bf)
ac:
	n = 1
i:
	bF = *I(p.Add(a, v(u(l2))+16))
	if bF != 2 {
		goto ad
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	if bH != 70 {
		goto ae
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bI)
af:
	if d == 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bM = *I(p.Add(a, v(u(l2))+104))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+bM*20)), 4, 4)))
	bO = Fn29337(m, l5, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if bO != 0 {
		goto m
	}
	goto a
k:
	bi = *I(p.Add(a, v(u(l2))+96))
	bj = *I(p.Add(a, v(u(l0))+8))
	bk = *I(p.Add(a, v(u(l0))+12))
	L = Fn30139(m, bj, bk, l2+36)
	a = m.M
	bl = *I(p.Add(a, v(u(l0))+12))
	if L == bl {
		goto n
	}
	bm = Fn30140(m, l0+8, L)
	a = m.M
	bn = *I(p.Add(a, v(u(l0))+8))
	bo = *I(p.Add(a, v(u(l0))+12))
	if bn != bo {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = bi
n:
	bp = *I(p.Add(a, v(u(l2))+152))
	if bp != 2 {
		goto ag
	}
	if c != 3 {
		goto a
	}
	bq = Fn29336(m, l5, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq == 0 {
		goto a
	}
	bs = Fn37794(m, l2, o, l6)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto ah
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 1))))
	if bv != 70 {
		goto ai
	}
	bw = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bw)
aj:
	goto a
l:
	n = 0
	goto i
Y:
	if H&1 != 0 {
		goto k
	}
	goto l
ab:
	bg = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((bg+-58)&255) {
		goto ak
	}
	bh = 49
	*B(p.Add(a, v(u(l1))+6)) = b(bh)
ak:
	goto ac
ag:
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bE)
	goto a
ah:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 1, 1))))
	if bA != 70 {
		goto al
	}
	bB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bB)
am:
	goto a
ai:
	bx = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bx+-58)&255) {
		goto an
	}
	by = 48
	*B(p.Add(a, v(u(l1))+4)) = b(by)
an:
	goto aj
al:
	bC = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((bC+-58)&255) {
		goto ao
	}
	bD = 48
	*B(p.Add(a, v(u(l1))+1)) = b(bD)
ao:
	goto am
m:
	cj = *I(p.Add(a, v(u(l1))+12))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 7, 1))))
	if ck != 70 {
		goto ap
	}
	cl = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cl)
aq:
	goto a
ad:
	N = Fn37794(m, l2, z, l5)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	O = Fn37794(m, l2, o, l6)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if N == 0 {
		goto ar
	}
	if O == 0 {
		goto as
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 1))))
	if bT != 70 {
		goto at
	}
	bU = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bU)
g:
	if d == 0 {
		goto a
	}
	P = 1
	if n&(base.B2i32(c == 3)|(N^P)) != P {
		goto a
	}
	cc = *I(p.Add(a, v(u(l2))+152))
	if cc == 1 {
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if cd&1 != 0 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cf = *I(p.Add(a, v(u(l2))+104))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce+cf*20)), 4, 4)))
	ch = Fn29337(m, l5, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ch == 0 {
		goto a
	}
	goto m
ae:
	bJ = i(*B(p.Add(a, u(l1))))
	if 245 < u((bJ+-58)&255) {
		goto au
	}
	bK = 48
	*B(p.Add(a, u(l1))) = b(bK)
au:
	goto af
ar:
	if O == 0 {
		goto av
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 3, 1))))
	if b3 != 70 {
		goto aw
	}
	b4 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b4)
ax:
	goto g
as:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 1, 1))))
	if bY != 70 {
		goto ay
	}
	bZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bZ)
az:
	goto g
at:
	bV = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bV+-58)&255) {
		goto aA
	}
	bW = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bW)
aA:
	goto g
ay:
	b0 = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((b0+-58)&255) {
		goto aB
	}
	b1 = 48
	*B(p.Add(a, v(u(l1))+1)) = b(b1)
aB:
	goto az
av:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if b8 != 70 {
		goto aC
	}
	b9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b9)
aD:
	goto g
aw:
	b5 = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((b5+-58)&255) {
		goto aE
	}
	b6 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b6)
aE:
	goto ax
aC:
	ca = i(*B(p.Add(a, u(l1))))
	if 245 < u((ca+-58)&255) {
		goto aF
	}
	cb = 48
	*B(p.Add(a, u(l1))) = b(cb)
aF:
	goto aD
ap:
	cm = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((cm+-58)&255) {
		goto aG
	}
	cn = 48
	*B(p.Add(a, v(u(l1))+7)) = b(cn)
aG:
	goto aq
}
func Fn40779(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var ah, b, z, A, B, C, E, F, o, ai, G, l, H, aj, K, L i
	var N, O, ak, P, w, al, Q, R, S, T, am, U, c, an, ao, ap i
	var aq, V, W, X, Y, ar, Z, e i
	var as, at, au, av j
	var aw, ax, ay, az, g, q, h, r, s, f, aA, aB, aC, aD, aa, n d
	var t, aE, aF, aG, aH, aI, aJ, aK, aL, ab, x, ac, y, ad, ae, af d
	var ag, aM, aN, aO, aP, aQ, aR, aS, aT, aU, k d
	ah = m.G0
	b = ah - 160
	m.G0 = b
	z = 8
	A = b + z
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l2+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = at
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ax
	C = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = C
	*I(p.Add(a, v(u(b))+16)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ay
	az = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = az
	F = 16
	o = b + 40
	ai = m.G0
	G = 32
	l = ai - G
	m.G0 = l
	H = l + F
	Fn29839(m, b+F, H)
	a = m.M
	Fn29839(m, o, l)
	a = m.M
	aj = Fn29840(m, H, l)
	a = m.M
	m.G0 = l + G
	if aj == 0 {
		goto f
	}
	au = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = au
	av = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = av
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = g
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = q
	*D(p.Add(a, v(u(b))+136)) = q
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+128)) = h
	*D(p.Add(a, v(u(b))+112)) = g
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, v(u(b))+120)) = r
	*D(p.Add(a, v(u(b))+104)) = r
	*D(p.Add(a, v(u(b))+96)) = h
	s = *D(p.Add(a, v(u(b))+32))
	f = *D(p.Add(a, v(u(b))+24))
	if base.F64_le(base.F64_add(f, d(6.283185307179586)), h) != 0 {
		goto g
	}
	K = 1
	L = base.F64_le(f, h)
	if base.F64_ge(f, g)^K|(L^K) != 0 {
		goto h
	}
g:
	if base.F64_gt(s, r) == 0 {
		goto i
	}
	N = b + 64
	aA = Fn40155(m, r, N)
	a = m.M
	aB = Fn40155(m, s, N)
	a = m.M
	k = base.F64_abs(base.F64_sub(aA, aB))
a:
	m.G0 = b + 160
	return k
b:
	V = 16
	W = b + V
	X = b + 128
	Y = b + 96
	ar = m.G0
	Z = 80
	e = ar - Z
	m.G0 = e
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = aO
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*D(p.Add(a, v(u(e))+40)) = aP
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*D(p.Add(a, v(u(e))+32)) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	*D(p.Add(a, v(u(e))+24)) = aR
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	*D(p.Add(a, v(u(e))+16)) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	*D(p.Add(a, v(u(e))+8)) = aT
	Fn40731(m, e+56, e+48, e+40, e+32, e+24, e+V, e+8, b+64)
	a = m.M
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	m.G0 = e + Z
	k = aU
	goto a
f:
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = ab
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = x
	*D(p.Add(a, v(u(b))+104)) = x
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+96)) = ac
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = ab
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = y
	*D(p.Add(a, v(u(b))+136)) = y
	*D(p.Add(a, v(u(b))+128)) = ac
	ad = *D(p.Add(a, v(u(b))+32))
	ae = *D(p.Add(a, v(u(b))+56))
	if base.F64_lt(base.F64_add(ad, ae), d(0)) == 0 {
		goto j
	}
	*D(p.Add(a, v(u(b))+56)) = base.F64_neg(ae)
	*D(p.Add(a, v(u(b))+32)) = base.F64_neg(ad)
	af = base.F64_neg(y)
	*D(p.Add(a, v(u(b))+120)) = af
	ag = base.F64_neg(x)
	*D(p.Add(a, v(u(b))+152)) = ag
	*D(p.Add(a, v(u(b))+104)) = af
	*D(p.Add(a, v(u(b))+136)) = ag
j:
	an = Fn30381(m, b+16, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	if an == 0 {
		goto k
	}
	aM = Fn40813(m, b+16, o, b+144, b+128, b+112, b+96, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	k = aM
	goto a
h:
	if base.F64_gt(h, d(3.141592653589793)) == 0 {
		goto l
	}
	if base.F64_gt(f, base.F64_add(base.F64_mul(base.F64_sub(g, h), d(0.5)), d(3.141592653589793))) == 0 {
		goto b
	}
c:
	Q = 16
	R = b + Q
	S = b + 144
	T = b + 112
	am = m.G0
	U = 80
	c = am - U
	m.G0 = c
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*D(p.Add(a, v(u(c))+32)) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = aI
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = aK
	Fn40731(m, c+56, c+48, c+40, c+32, c+24, c+Q, c+8, b+64)
	a = m.M
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	m.G0 = c + U
	k = aL
	goto a
i:
	if base.F64_lt(s, q) == 0 {
		k = d(0)
		goto a
	}
	O = b + 64
	aC = Fn40155(m, s, O)
	a = m.M
	aD = Fn40155(m, q, O)
	a = m.M
	k = base.F64_abs(base.F64_sub(aC, aD))
	goto a
l:
	aa = base.F64_add(g, h)
	*D(p.Add(a, v(u(b))+88)) = aa
	*J(p.Add(a, v(u(b))+80)) = 0
	ak = m.G0
	P = 16
	w = ak - P
	m.G0 = w
	al = Fn29441(m, b+88, b+80, w+15)
	a = m.M
	m.G0 = w + P
	if al == 0 {
		goto m
	}
	if base.F64_lt(f, g) == 0 {
		goto b
	}
	goto c
m:
	n = base.F64_add(base.F64_mul(aa, d(0.5)), d(-3.141592653589793))
	if base.F64_gt(n, d(3.141592653589793)) == 0 {
		goto n
	}
	t = base.F64_add(n, d(-6.283185307179586))
e:
	aE = *D(p.Add(a, v(u(b))+88))
	if base.F64_gt(aE, d(0)) == 0 {
		goto o
	}
	if base.F64_lt(f, g) == 0 {
		goto b
	}
	if base.F64_ge(f, t) != 0 {
		goto c
	}
	goto b
n:
	if base.F64_lt(n, d(-3.141592653589793)) == 0 {
		t = n
		goto e
	}
	t = base.F64_add(n, d(6.283185307179586))
	goto e
o:
	if L != 0 {
		goto c
	}
	if base.F64_gt(f, t) == 0 {
		goto b
	}
	goto c
k:
	aN = Fn40813(m, o, b+16, b+144, b+128, b+112, b+96, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		k = aN
		goto a
	}
d:
	return d(0)
}
func Fn41098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, c, Q, e, f, aD, k, R, s, aE, E, t, S, aF, T, aG i
	var aH, aI, aJ, aK, aL, aM, w, U, aN, F, V, W, X, aO, Y, Z i
	var aa, ab, ac, x, y, G, ad, ae, aP, af, l, aQ, K, ag, o, z i
	var aR, aS, aT, aU, L, ah, ai, aj, aV, ak, al, A, N, am, an, aW i
	var ao, n, aX, O, ap, q, C, aY, r, aZ, aq, g, a0, ar, a1, a2 i
	var as i
	var at, au, av, P, aw, a3, ax, ay, az, aA, a4, a5, a6, a7, a8, a9 d
	var ba, bb d
	var bc, bd, be, bf, aB, bg, bh j
	_, _ = a0, a1
	aC = m.G0
	c = aC - 336
	m.G0 = c
	Q = 24
	e = l1 + Q
	f = l2 + Q
	aD = m.G0
	k = aD - 16
	m.G0 = k
	at = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(k))) = av
	if base.F64_lt(base.F64_sub(au, at), d(6.283185307179586)) == 0 {
		goto b
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	aw = base.F64_sub(P, av)
	if base.F64_lt(aw, d(6.283185307179586)) == 0 {
		goto b
	}
	a3 = Fn29993(m, k+8, k)
	a = m.M
	ax = *D(p.Add(a, v(u(k))+8))
	ay = base.F64_add(a3, ax)
	if base.F64_gt(ay, au) == 0 {
		goto b
	}
	az = base.F64_add(aw, base.F64_add(ay, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(az, P)), d(3.141592653589793)) != 0 {
		goto e
	}
	aA = az
f:
	if base.F64_lt(aA, ax) != 0 {
		s = 1
		goto c
	}
b:
	R = 1
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(a4, a5) != 0 {
		s = R
		goto c
	}
	a6 = *D(p.Add(a, v(u(e))+16))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(a6, a7) != 0 {
		s = R
		goto c
	}
	s = 0
c:
	m.G0 = k + 16
	if s != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	S = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if aH != 1 {
		goto g
	}
	aI = *I(p.Add(a, v(u(l1))+80))
	aJ = *I(p.Add(a, v(u(l1))+84))
	if u(aI+1) < u(aJ) {
		goto a
	}
g:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aK != 1 {
		goto h
	}
	aL = *I(p.Add(a, v(u(l2))+80))
	aM = *I(p.Add(a, v(u(l2))+84))
	if u(aL+1) < u(aM) {
		goto a
	}
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto i
	}
	F = S + 4
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	W = *I(p.Add(a, v(u(l1))+72))
	X = 24
	aO = *I(p.Add(a, v(u(l1))+76))
	Y = aO * X
	Z = w + Y
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	x = *I(p.Add(a, v(u(F))+4))
	y = W * X
	G = W
k:
	if Y != y {
		goto l
	}
	K = Z
m:
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 1))) = b(ag)
	*I(p.Add(a, v(u(c))+328)) = V
	*I(p.Add(a, v(u(c))+324)) = w
	*I(p.Add(a, v(u(c))+320)) = K
	Fn30113(m, c+320, ag)
	a = m.M
	Fn30113(m, c+320, 1)
	a = m.M
	o = K
	z = G
n:
	if o == Z {
		goto a
	}
	aR = Fn32925(m, 0-ab, o, e, f, E)
	a = m.M
	if aR != 0 {
		goto a
	}
	aS = 0
	*B(p.Add(a, v(u(c))+288)) = b(aS)
	aT = 1
	*B(p.Add(a, v(u(c))+284)) = b(aT)
	*I(p.Add(a, v(u(c))+280)) = V
	*I(p.Add(a, v(u(c))+276)) = w
	aU = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+272)) = aU
	L = 24
	ah = o + L
	*I(p.Add(a, v(u(c))+268)) = ah
	*I(p.Add(a, v(u(c))+264)) = o
	*I(p.Add(a, v(u(c))+260)) = z
	*I(p.Add(a, v(u(c))+256)) = l1
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bc
	ai = t + 8
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bd
	aj = *I(p.Add(a, v(u(l2))+72))
	aV = *I(p.Add(a, v(u(l2))+76))
	ak = aV * L
	al = x + ak
	A = aj * L
	N = aj
o:
	if ak != A {
		goto p
	}
	O = al
q:
	ap = 1
	*B(p.Add(a, v(u(c))+252)) = b(ap)
	*I(p.Add(a, v(u(c))+248)) = ac
	*I(p.Add(a, v(u(c))+244)) = x
	*I(p.Add(a, v(u(c))+240)) = O
	Fn30113(m, c+240, ap)
	a = m.M
	q = O
	C = N
r:
	Fn30113(m, c+240, 1)
	a = m.M
	if q == al {
		goto d
	}
	aY = Fn32925(m, 0-aa, q, f, e, E)
	a = m.M
	if aY != 0 {
		goto d
	}
	r = 0
	*B(p.Add(a, v(u(c))+208)) = b(r)
	*B(p.Add(a, v(u(c))+204)) = b(r)
	*I(p.Add(a, v(u(c))+200)) = ac
	*I(p.Add(a, v(u(c))+196)) = x
	aZ = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+192)) = aZ
	aq = q + 24
	*I(p.Add(a, v(u(c))+188)) = aq
	*I(p.Add(a, v(u(c))+184)) = q
	*I(p.Add(a, v(u(c))+180)) = C
	*I(p.Add(a, v(u(c))+176)) = l2
	be = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = be
	bf = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bf
	g = c + 8
	aB = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aB
	*J(p.Add(a, v(u(g))+8)) = aB
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 2))) = h(r)
	*I(p.Add(a, v(u(g))+32)) = -1
	*B(p.Add(a, v(u(g))+28)) = b(r)
	*I(p.Add(a, v(u(g))+24)) = r
	*I(p.Add(a, u(g))) = 10841392
	a0 = Fn32926(m, c+48)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+68)) = ar
	*I(p.Add(a, v(u(c))+64)) = z
	*I(p.Add(a, v(u(c))+52)) = aG
	*I(p.Add(a, v(u(c))+132)) = ar
	*I(p.Add(a, v(u(c))+128)) = C
	*I(p.Add(a, v(u(c))+116)) = aF
	bg = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = bg
	bh = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = bh
	a1 = Fn41403(m, c+256, c+176, g, t, E, aE)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto s
	}
	q = aq
	C = C + 1
	goto r
a:
	m.G0 = c + 336
	return
e:
	aA = P
	goto f
i:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	F = aN + U*24
	goto j
l:
	ad = w + y
	ae = ad + 24
	aP = m.G0
	af = 32
	l = aP - af
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 10841392
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = a8
	a9 = *D(p.Add(a, v(u(ae))+8))
	*D(p.Add(a, v(u(l))+16)) = a9
	aQ = Fn32948(m, ab, l+8, e, f)
	a = m.M
	m.G0 = l + af
	if aQ == 0 {
		K = ad
		goto m
	}
	y = y + 24
	G = G + 1
	goto k
p:
	am = x + A
	an = am + 24
	aW = m.G0
	ao = 32
	n = aW - ao
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 10841392
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ba
	bb = *D(p.Add(a, v(u(an))+8))
	*D(p.Add(a, v(u(n))+16)) = bb
	aX = Fn32948(m, aa, n+8, f, e)
	a = m.M
	m.G0 = n + ao
	if aX == 0 {
		O = am
		goto q
	}
	A = A + 24
	N = N + 1
	goto o
d:
	as = 1
	Fn30113(m, c+320, as)
	a = m.M
	o = ah
	z = z + as
	goto n
s:
	return
}
func Fn47000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, c, o, K, af, ag, ah, L, ai, aj, ak, y, N, O, q, P i
	var al, h, Q, R, S, am, an, T, ao, ap, aq, l, z, U, ar, as i
	var at, au, A, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, e i
	var V, aH, aI, aJ, W, aK, r, aL, X, aM, aN, aO, aP, aQ, Y, aR i
	var aS, aT, aU, n, d, aV, aW, s, aX, Z, f, aa, aY, t, C, ab i
	var aZ, D, ac, g, ad, E, F, G, w i
	var x, H, a0, a1, a2, a3 j
	_, _, _, _ = al, aB, aD, aF
	ae = m.G0
	c = ae - 80
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1764, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(o))+1764)) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-48)), 0, 4)))
	L = l1 + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	x = m.T0[aj].(func(*base.Module, i) j)(m, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+52))
	if y == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	if N == 0 {
		goto b
	}
	O = y + 36
	q = N
	P = O
i:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	al = base.B2i32(v(H) < v(x))
	if v(H) < v(x) {
		goto j
	}
	h = q
k:
	if v(H) < v(x) {
		goto l
	}
	Q = 0
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q+Q)), 0, 4)))
	if R != 0 {
		q = R
		P = h
		goto i
	}
	if h == O {
		goto b
	}
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(x) < v(a0) {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if S != 0 {
		e = S
		V = 0
		goto n
	}
b:
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	T = l1 + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	a1 = m.T0[ap].(func(*base.Module, i) j)(m, T)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = a1
	*I(p.Add(a, v(u(c))+64)) = 11027292
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = l0
	base.MemoryFill(m, c+16, i(0), i(40))
	l = *I(p.Add(a, v(u(l0))+132))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4)))
	U = 0
	ar = *I(p.Add(a, k[39]))
	*I(p.Add(a, v(u(l))+1764)) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+56)) = as
	*I(p.Add(a, v(u(l0))+184)) = c + 12
	*B(p.Add(a, v(u(c))+11)) = b(U)
	*B(p.Add(a, v(u(c))+10)) = b(U)
	at = Fn46864(m, l0, c+64, c+60, c+11, c+10)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if at != 0 {
		goto o
	}
	A = *I(p.Add(a, v(u(c))+60))
	if A == 0 {
		goto c
	}
	av = Fn8999(m, A, 10282704, 10282788, -1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	ax = i(*B(p.Add(a, v(u(c))+11)))
	if ax != 0 {
		goto c
	}
	ay = i(*B(p.Add(a, v(u(c))+10)))
	if ay&1 != 0 {
		goto c
	}
	if av == 0 {
		goto c
	}
	Fn46842(m, c+12, A)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
c:
	*I(p.Add(a, v(u(l))+1764)) = z
	aF = Fn46843(m, c+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = 0
	V = 1
n:
	aH = *I(p.Add(a, v(u(l0))+132))
	aI = Fn47865(m, aH, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		w = 1
		goto e
	}
	if V != 0 {
		goto p
	}
	W = l0 + 52
	Fn46849(m, W, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aL = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-148)), 0, 4)))
	if r == l1+X {
		goto q
	}
	if r == 0 {
		Y = X
		goto r
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	m.T0[aN].(func(*base.Module, i))(m, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto s
	}
	aP = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+-148)), 0, 4)))
	Y = aQ
r:
	*I(p.Add(a, u(e))) = l1 + Y
q:
	Fn46858(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn46848(m, W, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
t:
	n = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, v(u(l0))+4))
	if n == d {
		f = n
		goto g
	}
	aV = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+-48)), 0, 4)))
	s = n
u:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aX == l1+aW {
		f = s
		goto g
	}
	Z = s + 4
	if Z != d {
		s = Z
		goto u
	}
	g = d
f:
	ad = 0
	if g == d {
		w = ad
		goto e
	}
	E = n + (g - n)
	F = E + (d - g)
	G = d - F
	if d == F {
		goto h
	}
	if G == 0 {
		goto h
	}
	base.MemoryCopy(m, E, F, G)
h:
	*I(p.Add(a, v(u(l0))+4)) = E + G
	w = ad
e:
	*I(p.Add(a, v(u(o))+1764)) = K
	m.G0 = c + 80
	return w
a:
	aU = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 1764, 4))) = K
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
s:
	return 0
j:
	h = P
	goto k
l:
	Q = 4
	goto m
o:
	*I(p.Add(a, v(u(l))+1764)) = z
	aD = Fn46843(m, c+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = 1
	goto e
d:
	aA = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4))) = z
	aB = Fn46843(m, c+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
p:
	Fn46999(m, l0, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
g:
	if f == d {
		g = f
		goto f
	}
	aa = f + 4
	if aa == d {
		g = f
		goto f
	}
	aY = *I(p.Add(a, u(l1)))
	t = f
	C = aa
v:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	if ab == l1+aZ {
		D = t
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ab
	D = t + 4
w:
	ac = C + 4
	if ac != d {
		t = D
		C = ac
		goto v
	}
	g = D
	goto f
}
func Fn47024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, c, V, f, W, z, X, Y, Z, aa, ab, ac, A, ad, ae, af i
	var C, ag, q, D, l, E, ah, F, h, G, ai, r, aj, H, ak, al i
	var am, an, k, ao, d, ap, aq, n, ar, K, as, L, s, at, N, au i
	var av, aw, e, ax, ay, o, az, O, aA, P, t, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, Q, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, g, aX, w, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, x, R, ba, T, bb, bc, bd, be, bf, bg, bh, y, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs j
	_, _, _, _ = ar, az, a8, bi
	U = m.G0
	c = U - 128
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	f = Fn46828(m, c+80, V, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	z = Fn48421(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn47144(m, f, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = Fn48421(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	C = m.T0[af].(func(*base.Module, i) i)(m, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = f + 16
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 4, 4)))
	if D == 0 {
		goto d
	}
	l = D
	E = q
j:
	ah = Fn25398(m, l+16, C)
	a = m.M
	F = base.I32_extend8_s(ah)
	if F < 0 {
		goto k
	}
	h = l
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(F)>>29)&4)), 0, 4)))
	if G != 0 {
		l = G
		E = h
		goto j
	}
	if h == q {
		goto d
	}
	ai = Fn25398(m, C, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(ai) {
		r = h
		goto m
	}
d:
	r = q
m:
	if r != f+16 {
		goto n
	}
	H = 0
o:
	ak = Fn47146(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		y = 1
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn18321(m, c+36, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = Fn11138(m, c+24, 1015363)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ar = base.B2i32(n < 0)
	if n < 0 {
		goto p
	}
	K = d
q:
	as = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto r
	}
	L = n
s:
	s = Fn12956(m, k, K, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	N = s + 8
	au = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = au
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = bk
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, u(N))) = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn18321(m, c+12, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto h
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	az = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	O = e
u:
	aA = *I(p.Add(a, v(u(e))+4))
	if o < 0 {
		goto v
	}
	P = o
w:
	t = Fn12956(m, c+48, O, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto x
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(t))) = 0
	Q = t + 8
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aO
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bp
	aP = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aP {
		goto y
	}
	aQ = *I(p.Add(a, u(e)))
	Fn9058(m, aQ)
	a = m.M
y:
	aR = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aR {
		goto z
	}
	aS = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aS)
	a = m.M
z:
	aT = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aT {
		goto A
	}
	aU = *I(p.Add(a, u(d)))
	Fn9058(m, aU)
	a = m.M
A:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aV {
		goto B
	}
	aW = *I(p.Add(a, u(k)))
	Fn9058(m, aW)
	a = m.M
B:
	g = Fn48425(m, c+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+48)) = 0
	w = Fn48002(m, H, g, c+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto C
	}
	x = *I(p.Add(a, v(u(c))+48))
	if w != 0 {
		goto D
	}
	R = 0
	*I(p.Add(a, v(u(c))+48)) = R
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(ba != R))
i:
	bb = Fn47998(m, x)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	Fn9018(m, bb, 12)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 12, 4)))
	m.T0[be].(func(*base.Module, i))(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
F:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bg {
		y = w
		goto e
	}
	bh = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bh)
	a = m.M
	y = w
e:
	bi = Fn46829(m, f)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = c + 128
		return y
	}
b:
	return 0
a:
	a7 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn46829(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto b
k:
	h = E
	goto l
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	H = aj
	goto o
f:
	aL = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aM {
		goto G
	}
	aN = *I(p.Add(a, u(k)))
	Fn9058(m, aN)
	a = m.M
G:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
g:
	aI = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aJ {
		goto H
	}
	aK = *I(p.Add(a, u(d)))
	Fn9058(m, aK)
	a = m.M
H:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto f
p:
	K = aq
	goto q
r:
	L = as
	goto s
h:
	aF = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aG {
		goto I
	}
	aH = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aH)
	a = m.M
I:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto g
x:
	aC = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aD {
		goto J
	}
	aE = *I(p.Add(a, u(e)))
	Fn9058(m, aE)
	a = m.M
J:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto h
t:
	O = ay
	goto u
v:
	P = aA
	goto w
c:
	a4 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < a5 {
		goto K
	}
	a6 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, a6)
	a = m.M
K:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
C:
	aZ = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+48, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if g == 0 {
		goto L
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	m.T0[a2].(func(*base.Module, i))(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
L:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto c
D:
	T = 0
	*I(p.Add(a, v(u(c))+48)) = T
	if x == T {
		goto E
	}
	goto i
	goto i
}
func Fn49481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, c, G, l, H, K, L, N, O, P, Q, R, T, U, V i
	var W, X, Y, Z, e, aa, ab, f, ac, q, ad, r, ae, af, ag, ah i
	var ai, aj, ak, g, al, s, am, t, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, n, aO, w, x, d, o, y, aP, aQ, z, aR, aS, aT i
	var aU, h, aV, A, aW, B, aX, aY, aZ, a0, a1, a2, a3, C, k, a4 i
	var D, E, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj i
	var bk, bl, bm, bn j
	_, _, _, _, _, _, _, _, _, _ = ac, al, aK, aV, aX, a4, a5, a9, bg, bi
	F = m.G0
	b = F - 176
	m.G0 = b
	c = Fn23158(m, b+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	l = c + 8
	H = Fn9639(m, l, 1509348, 22)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9639(m, H, 1547932, 12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	bk = m.T0[P].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn8127(m, L, bk)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9639(m, R, 1536637, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9639(m, U, 1544644, 8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 68, 4)))
	e = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	q = e
e:
	ad = *I(p.Add(a, v(u(e))+4))
	if f < 0 {
		goto f
	}
	r = f
g:
	ae = Fn9639(m, W, q, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1536772, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9639(m, ag, 1544559, 26)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	al = base.B2i32(g < 0)
	if g < 0 {
		goto h
	}
	s = l0 + 48
i:
	am = *I(p.Add(a, v(u(l0))+52))
	if g < 0 {
		goto j
	}
	t = g
k:
	an = Fn9639(m, ai, s, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9639(m, an, 1536772, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9639(m, ap, 1540629, 16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+36))
	au = Fn8117(m, ar, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9639(m, au, 1536772, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9639(m, aw, 1545042, 15)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+40))
	aB = Fn8117(m, ay, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9639(m, aB, 1536772, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9639(m, aD, 1545026, 15)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+44))
	aI = Fn8117(m, aF, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9639(m, aI, 1536772, 2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 164, 4)))
	n = m.T0[aN].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w == x {
		goto l
	}
	d = w
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	if o != 0 {
		goto n
	}
	y = 0
o:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+-20)), 0, 4)))
	z = y + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	m.T0[aS].(func(*base.Module, i, i))(m, z, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(b))+8))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	aV = base.B2i32(h < 0)
	if h < 0 {
		goto p
	}
	A = b + 8
q:
	aW = *I(p.Add(a, v(u(b))+12))
	if h < 0 {
		goto r
	}
	B = h
s:
	aX = Fn9639(m, l, A, B)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	a2 = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < a2 {
		goto t
	}
	a3 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, a3)
	a = m.M
t:
	C = d + 4
	k = *I(p.Add(a, v(u(n))+4))
	a4 = base.B2i32(d == k)
	if d == k {
		goto u
	}
	D = C
v:
	if d == k {
		goto w
	}
	E = C
x:
	if E != x {
		d = D
		goto m
	}
l:
	a5 = Fn9639(m, l, 10484, 2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn23159(m, b+8, c+12, b+175)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < bb {
		goto y
	}
	bc = *I(p.Add(a, u(l1)))
	Fn9058(m, bc)
	a = m.M
y:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, u(l1))) = bn
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = bd
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	be = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < be {
		goto z
	}
	bf = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bf)
	a = m.M
z:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	bg = Fn8423(m, c+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = Fn8075(m, c+64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	a8 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = Fn23160(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
b:
	return
d:
	q = ab
	goto e
f:
	r = ad
	goto g
h:
	s = ak
	goto i
j:
	t = am
	goto k
c:
	aZ = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < a0 {
		goto A
	}
	a1 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, a1)
	a = m.M
A:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
n:
	y = o + 4
	goto o
p:
	A = aU
	goto q
r:
	B = aW
	goto s
u:
	D = d
	goto v
w:
	E = k
	goto x
}
func Fn52095(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var am, l, an, E, ao, g, ap, aq, n, F, G, K, f, c, L, N i
	var O, w, P, Q, x, R, S, y, T, U, V, W, o, X, d, Y i
	var Z, ar, q, as, at, au, z, av, aw, A, ax, aa, ab, ac, ay, ad i
	var az, aA, ae, aB, aC, af, aD, r, aE, aF, C, ag, ah, D, ai i
	var s, e, aG, aH, aI, aj, k, t, aJ, ak, aK, al j
	am = m.G0
	l = am - 16
	m.G0 = l
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if an != 1 {
		goto d
	}
	E = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if E < ao {
		D = E
		goto b
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 8))) = s
	*I(p.Add(a, v(u(l0))+52)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1248)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1240)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1232)), 0, 8))) = s
e:
	*I(p.Add(a, v(u(l0))+4)) = l2
	K = base.I32_wrap_i64(l1)
	*I(p.Add(a, v(u(l0))+8)) = K
	aj = base.I64_div_u_s(base.I64_extend_i32_u(l2), l1+141)
	if v(aj) < 8 {
		goto f
	}
	f = K
	c = base.I32_wrap_i64(aj)
g:
	L = 0 - base.I32_clz(c+-1)
	N = 2
	O = N << (uint(L) % 32)
	if u(O) < u(i(u(c*5)>>(uint(N)%32))) {
		goto h
	}
	w = O
i:
	*I(p.Add(a, v(u(l0))+40)) = w
	P = 136
	Q = w << 2
	x = 72
	R = c + 1
	S = R
	y = c*P + Q
	T = f + c*(f+P) + Q + x
	U = c*x + x
	V = f * R
j:
	W = -72
	o = U + W
	X = V - f
	d = S + -1
	Y = T + (-72 - f)
	if u(l2) < u(Y) {
		S = d
		y = y + W
		T = Y
		U = o
		V = X
		goto j
	}
	Z = Fn52206(m, X, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+100)) = Z
	if Z == 0 {
		goto k
	}
	ai = 0
	q = Fn52206(m, y+ai, ai)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = q
	if q != 0 {
		goto l
	}
	at = *I(p.Add(a, v(u(l0))+100))
	Fn9058(m, at)
	a = m.M
	*I(p.Add(a, v(u(l0))+100)) = 0
k:
	if 7 < u(d) {
		goto m
	}
	au = m.G1
	z = au + 496
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 48
	av = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = av * d
	Fn52178(m, 5, 1024, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1256, 4))) = A
	*I(p.Add(a, v(u(l0))+52)) = A
	ax = *I(p.Add(a, u(z)))
	aa = *I(p.Add(a, v(u(l0))+100))
	if aa == A {
		goto n
	}
	Fn9058(m, aa)
	a = m.M
	*I(p.Add(a, v(u(l0))+100)) = 0
n:
	ab = *I(p.Add(a, v(u(l0))+96))
	if ab == 0 {
		goto o
	}
	Fn9058(m, ab)
	a = m.M
	*I(p.Add(a, v(u(l0))+96)) = 0
o:
	ac = 0
	*B(p.Add(a, v(u(l0))+3)) = b(ac)
	*I(p.Add(a, u(z))) = ax
	D = ac
b:
	m.G0 = l + 16
	return D
d:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 8))) = e
	*I(p.Add(a, v(u(l0))+52)) = -1
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1260, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+144)) = g
	*I(p.Add(a, v(u(l0))+72)) = g
	*B(p.Add(a, v(u(l0))+2)) = b(g)
	ap = 1
	*H(p.Add(a, u(l0))) = h(ap)
	*I(p.Add(a, v(u(l0))+136)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1248)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1240)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1232)), 0, 8))) = e
	aq = m.G0
	n = aq - 32
	F = n + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	G = n + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = e
	aG = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = aG
	aH = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = aH
	aI = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = aI
	*I(p.Add(a, v(u(l0))+140)) = 0
	goto e
c:
	C = *I(p.Add(a, v(u(l0))+52))
	ag = 0
	if ag < C {
		goto p
	}
	ah = ag
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1256, 4))) = ah
	D = C
	goto b
f:
	aF = 0
	*B(p.Add(a, v(u(l0))+3)) = b(aF)
	goto c
l:
	*I(p.Add(a, v(u(l0))+52)) = d
	*I(p.Add(a, v(u(l0))+60)) = d
	ad = q + o
	*I(p.Add(a, v(u(l0))+80)) = ad
	*I(p.Add(a, v(u(l0))+44)) = c << 1
	az = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+84)) = ad + (az<<2+7)&-8
	if o == 0 {
		goto r
	}
	base.MemoryFill(m, q, i(0), o)
r:
	aA = *I(p.Add(a, v(u(l0))+40))
	ae = aA << 2
	if ae == 0 {
		goto s
	}
	aB = *I(p.Add(a, v(u(l0))+80))
	base.MemoryFill(m, aB, i(0), ae)
s:
	aC = *I(p.Add(a, v(u(l0))+44))
	af = aC << 5
	if af == 0 {
		goto t
	}
	aD = *I(p.Add(a, v(u(l0))+84))
	base.MemoryFill(m, aD, i(0), af)
t:
	r = 0
	*I(p.Add(a, v(u(l0))+48)) = r
	*I(p.Add(a, v(u(l0))+1216)) = r
	*I(p.Add(a, v(u(l0))+56)) = r
	k = 0
	*J(p.Add(a, v(u(l0))+104)) = k
	*I(p.Add(a, v(u(l0))+76)) = r
	*J(p.Add(a, v(u(l0))+88)) = k
	*J(p.Add(a, v(u(l0))+64)) = k
	*J(p.Add(a, v(u(l0))+32)) = k
	t = base.I64_extend_i32_u(d)
	if l3 == k {
		ak = t
		goto u
	}
	aJ = base.I64_div_u_s(l3*t, j(100))
	ak = aJ + 1
u:
	*J(p.Add(a, v(u(l0))+16)) = ak
	if l4 == 0 {
		al = t
		goto v
	}
	aK = base.I64_div_u_s(l4*t, j(100))
	al = aK
v:
	aE = 1
	*B(p.Add(a, v(u(l0))+3)) = b(aE)
	*J(p.Add(a, v(u(l0))+24)) = al
	base.MemoryFill(m, l0+148, i(0), i(1032))
	goto c
h:
	w = i(4) << (uint(L) % 32)
	goto i
a:
	return 0
m:
	ay = *I(p.Add(a, v(u(l0))+8))
	f = ay
	c = i(u(d)>>2) * 3
	goto g
p:
	ah = C
	goto q
}
func Fn52118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, W, X, aQ, Y, aR, l, C, aS, D, aT, t, aU, Z, aV, aa i
	var aW, ab, aX, ac, f, aY, n, aZ, g, a0, b, c, h, ad, w, a1 i
	var x, a2, y, a3, ae, a4, af, a5, a6, E, a7, k, ag, a8, a9, ah i
	var ba, ai, bb, aj, bc, ak, bd, al, be, am, bf, an, bg, ao, bh, ap i
	var bi, aq, bj, ar, bk, as, bl, o, bm, F, bn, q, bo, at, au, av i
	var G, r, H, K, L, N, O, aw, bp, ax, bq, z, ay, az, aA, aB i
	var br, aC, aD, aE, aF, aG, s, aH, bs, bt, P, bu, aI, bv, aJ, bw i
	var d i
	var bx, by, aK, Q, aL, bz, bA, bB, A, R, S, aM, T, aN, bC, bD j
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, B j
	var U, V, aO, bT, bU, bV, bW, aP, bX, bY j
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
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 16, 8)))
	F = *I(p.Add(a, v(u(l0))+4))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 16, 8)))
	q = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 16, 8)))
	if v(U) < v(V) {
		goto n
	}
	if v(U) <= v(B) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(l0))+4)) = o
	if v(V) <= v(B) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, u(l0))) = o
b:
	at = l0 + 12
	if at == l1 {
		d = e
		goto a
	}
	au = 8
	G = l0 + au
	H = at
	L = 0
	O = au
	av = G
	r = H
	K = L
	N = O
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 16, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 8)))
	if v(bT) <= v(aO) {
		aE = K
		goto g
	}
	z = N
	ay = ax
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+z+4)), 0, 4))) = ay
	if z != 0 {
		goto q
	}
	aC = l0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = aw
	aD = K + 1
	if aD != 8 {
		aE = aD
		goto g
	}
	return base.B2i32(r+4 == l1)
a:
	return d
c:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 16, 4)))
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 16, 8)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 16, 8)))
	if v(bW) <= v(bV) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aH
	*I(p.Add(a, u(ac))) = s
	P = *I(p.Add(a, v(u(l0))+8))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 16, 8)))
	aI = *I(p.Add(a, v(u(l0))+4))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4)))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 16, 8)))
	if v(bX) <= v(aP) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = P
	aJ = *I(p.Add(a, u(l0)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(bw)), 16, 8)))
	if v(bY) <= v(aP) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aJ
	*I(p.Add(a, u(l0))) = P
	return 1
h:
	s = f
	goto c
m:
	b = l0 + 4
	c = l0 + 8
	h = l0 + 12
	ad = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 8)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 16, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 8)))
	if v(T) < v(aN) {
		goto s
	}
	if v(aM) < v(T) {
		goto t
	}
	k = w
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 8)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 16, 8)))
	if v(bG) <= v(bF) {
		goto f
	}
	*I(p.Add(a, u(c))) = ag
	*I(p.Add(a, u(h))) = k
	ah = *I(p.Add(a, u(c)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 8)))
	ai = *I(p.Add(a, u(b)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	if v(bI) <= v(bH) {
		goto f
	}
	*I(p.Add(a, u(b))) = ah
	*I(p.Add(a, u(c))) = ai
	aj = *I(p.Add(a, u(b)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 16, 8)))
	ak = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 8)))
	if v(bK) <= v(bJ) {
		goto f
	}
	*I(p.Add(a, u(l0))) = aj
	*I(p.Add(a, u(b))) = ak
f:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 8)))
	am = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 16, 8)))
	if v(bM) <= v(bL) {
		goto e
	}
	*I(p.Add(a, u(h))) = al
	*I(p.Add(a, u(ad))) = am
	an = *I(p.Add(a, u(h)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 8)))
	ao = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 8)))
	if v(bO) <= v(bN) {
		goto e
	}
	*I(p.Add(a, u(c))) = an
	*I(p.Add(a, u(h))) = ao
	ap = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 8)))
	aq = *I(p.Add(a, u(b)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 8)))
	if v(bQ) <= v(bP) {
		goto e
	}
	*I(p.Add(a, u(b))) = ap
	*I(p.Add(a, u(c))) = aq
	ar = *I(p.Add(a, u(b)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 8)))
	as = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 16, 8)))
	if v(bS) <= v(bR) {
		goto e
	}
	*I(p.Add(a, u(l0))) = ar
	*I(p.Add(a, u(b))) = as
e:
	return 1
l:
	ac = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 8)))
	n = *I(p.Add(a, v(u(l0))+4))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	g = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 16, 8)))
	if v(R) < v(S) {
		goto u
	}
	if v(R) <= v(A) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+4)) = f
	if v(S) <= v(A) {
		s = n
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	s = n
	goto c
k:
	l = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 8)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 8)))
	t = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 8)))
	if v(Q) < v(aL) {
		goto v
	}
	if v(Q) <= v(aK) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, u(l))) = D
	Z = *I(p.Add(a, v(u(l0))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 8)))
	aa = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 8)))
	if v(bA) <= v(bz) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aa
	*I(p.Add(a, u(l0))) = Z
	return 1
j:
	W = l1 + -4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 16, 8)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	by = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 8)))
	if v(by) <= v(bx) {
		d = e
		goto a
	}
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(W))) = Y
	return 1
v:
	if !(v(Q) <= v(aK)) {
		*I(p.Add(a, u(l0))) = C
		*I(p.Add(a, u(l))) = t
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, u(l0))) = D
	ab = *I(p.Add(a, u(l)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8)))
	if v(aL) <= v(bB) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(l))) = t
	return 1
u:
	if v(R) <= v(A) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, u(l0))) = f
x:
	s = g
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = n
	if v(S) <= v(A) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = f
	goto x
s:
	if v(T) <= v(aM) {
		goto y
	}
	*I(p.Add(a, u(l0))) = w
z:
	*I(p.Add(a, u(c))) = y
	k = y
	goto d
t:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, u(c))) = x
	ae = *I(p.Add(a, u(b)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 8)))
	af = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 16, 8)))
	if v(bD) <= v(bC) {
		k = x
		goto d
	}
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(b))) = af
	a6 = *I(p.Add(a, u(c)))
	k = a6
	goto d
y:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(b))) = y
	E = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 16, 8)))
	if v(aN) <= v(bE) {
		k = E
		goto d
	}
	*I(p.Add(a, u(b))) = E
	goto z
n:
	if !(v(U) <= v(B)) {
		*I(p.Add(a, v(u(l0))+8)) = q
		*I(p.Add(a, u(l0))) = o
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, u(l0))) = F
	if v(V) <= v(B) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+4)) = o
	goto b
A:
	d = 1
	goto a
g:
	aF = 4
	aG = r + aF
	if aG != l1 {
		G = r
		H = aG
		L = aE
		O = N + aF
		av = G
		r = H
		K = L
		N = O
		goto o
	}
	goto A
i:
	aC = aA + 4
	goto r
q:
	az = z + -4
	aA = az + l0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 8)))
	if v(aO) < v(bU) {
		z = az
		ay = aB
		goto p
	}
	goto i
	goto i
}
func Fn53377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var o, z, T, e, V, q, j, W, X, Y, A, Z, aa, C, ab, ac i
	var ad, ae, D, af, ag, c, E, F, G, f, g, ah, r, K, L, N i
	var l, s, ai, d, O, t, aj, P, Q, w, x, ak, al, am, an, ao i
	var ap, aq, ar, as, y, at, au, n, av, aw, R, ax, ay, S, az, aA i
	var aB i
	_, _ = ad, ap
	o = l4
	z = l6
	T = m.G0
	e = T - 4064
	m.G0 = e
	if l3 != 0 {
		goto d
	}
	n = 0
b:
	m.G0 = e + 4064
	return n
e:
	Fn58989(m, 1076742, 512239, 2420)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 9706628
	Fn9040(m, S, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = Fn9036(m, 4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 9706648
	Fn9040(m, R, 9706704, 3542)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn53378(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 381801, 512239, 2359)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = Fn9478(m, l1)
	a = m.M
	q = V + 1
	j = Fn9055(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
	base.MemoryCopy(m, j, l1, q)
j:
	if o == 0 {
		goto k
	}
	X = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514986, 1))))
	if Y&255 == X {
		goto i
	}
k:
	A = Fn57687(m, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.MemoryFill(m, e, i(0), i(4064))
	aa = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	ad = Fn57622(m, j, e, aa, (base.B2i32(u(C+51200015) < 399999)|base.B2i32(C == ab)|ac)&1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4024, 4)))
	Fn53366(m, l0, 2411)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 4)))
	*I(p.Add(a, v(u(l3))+88)) = ag + l2
	c = *I(p.Add(a, v(u(l3))+80))
	E = *I(p.Add(a, v(u(l3))+84))
	if u(E) <= u(c) {
		goto l
	}
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 2))) = h(F)
	*B(p.Add(a, v(u(c))+20)) = b(o)
	*I(p.Add(a, v(u(c))+16)) = A
	*J(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, v(u(c))+4)) = j
	*I(p.Add(a, u(c))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l7
	*I(p.Add(a, v(u(c))+32)) = l2
	*I(p.Add(a, v(u(c))+28)) = l2
	*I(p.Add(a, v(u(c))+24)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 1))) = b(F)
	base.MemoryFill(m, c+40, i(0), i(44))
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 89, 2))) = h(G)
	*B(p.Add(a, v(u(c))+88)) = b(z)
	*I(p.Add(a, v(u(c))+84)) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(c+91)), 0, 1))) = b(G)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 89389
	x = c + 96
c:
	*I(p.Add(a, v(u(l3))+80)) = x
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, l0, i(116))
	if al != 1 {
		goto m
	}
	am = 0
	base.AtomicStore32_8(m, l0, i(116), am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[40])) = aq + 1
m:
	ar = *I(p.Add(a, v(u(l3))+20))
	if ar != 0 {
		goto n
	}
	as = *I(p.Add(a, v(u(l3))+76))
	n = as
	goto b
a:
	return 0
l:
	f = *I(p.Add(a, v(u(l3))+76))
	g = c - f
	ah = base.I32_div_s(g, i(96))
	r = ah + 1
	if 44739243 <= u(r) {
		goto h
	}
	K = base.I32_div_s(E-f, i(96))
	L = K << 1
	if u(r) < u(L) {
		goto o
	}
	N = r
p:
	if u(K) < 22369621 {
		goto q
	}
	l = 44739242
r:
	if 44739243 <= u(l) {
		goto g
	}
	s = Fn9055(m, l*96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	d = s + g
	O = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 2))) = h(O)
	*B(p.Add(a, v(u(d))+20)) = b(o)
	*I(p.Add(a, v(u(d))+16)) = A
	*J(p.Add(a, v(u(d))+8)) = 0
	*I(p.Add(a, v(u(d))+4)) = j
	*I(p.Add(a, u(d))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = l7
	*I(p.Add(a, v(u(d))+32)) = l2
	*I(p.Add(a, v(u(d))+28)) = l2
	*I(p.Add(a, v(u(d))+24)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(d+23)), 0, 1))) = b(O)
	base.MemoryFill(m, d+40, i(0), i(44))
	t = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 89, 2))) = h(t)
	*B(p.Add(a, v(u(d))+88)) = b(z)
	*I(p.Add(a, v(u(d))+84)) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(d+91)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = 89389
	aj = base.I32_div_s(g, i(-96))
	P = d + aj*96
	if g == t {
		goto s
	}
	base.MemoryCopy(m, P, f, g)
s:
	Q = 96
	*I(p.Add(a, v(u(l3))+84)) = s + l*Q
	w = d + Q
	*I(p.Add(a, v(u(l3))+80)) = w
	*I(p.Add(a, v(u(l3))+76)) = P
	if f == 0 {
		x = w
		goto c
	}
	Fn9058(m, f)
	a = m.M
	x = w
	goto c
o:
	N = L
	goto p
q:
	l = N
	goto r
n:
	y = *I(p.Add(a, v(u(l3))+76))
	at = i(*B(p.Add(a, v(u(l3))+73)))
	if at == 1 {
		n = y
		goto b
	}
	au = *I(p.Add(a, v(u(l3))+80))
	if au-y != 96 {
		goto e
	}
	n = y
	goto b
}
func Fn54221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, z, b, c, A, B, C, D, E, F, G, H, K, L, g, d i
	var N, O, P, n, Q, R, o, T, U, V, q, W, X, r, e, Y i
	var Z, aa, s, f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, t, h, ao, ap, aq, ar, as, w, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var x, aY, aZ, a0, y, a1, a2 j
	_, _, _, _ = aD, aF, aO, aQ
	l = 0
	x = 0
	z = m.G0
	b = z - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = l
	*J(p.Add(a, v(u(b))+96)) = x
	c = Fn9646(m, b+40, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn54115(m, c, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
i:
	L = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	*I(p.Add(a, v(u(b))+92)) = 0
	*I(p.Add(a, v(u(b))+88)) = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	*I(p.Add(a, v(u(b))+40)) = d
	base.MemoryFill(m, b+44, i(0), i(40))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, v(u(b))+84)) = N
	*I(p.Add(a, v(u(d))+184)) = b + 40
	O = *I(p.Add(a, v(u(b))+112))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	if P < 0 {
		goto j
	}
	n = b + 112
k:
	Q = *I(p.Add(a, v(u(b))+96))
	R = i(*S(p.Add(a, v(u(b))+107)))
	if R < 0 {
		goto l
	}
	o = b + 96
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1500, 4)))
	U = Fn46534(m, g, 4, n, o, 0, T, 1, b+36)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		k = 0
		goto c
	}
	q = 0
	*I(p.Add(a, v(u(b))+32)) = q
	W = *I(p.Add(a, v(u(b))+112))
	X = i(*S(p.Add(a, v(u(b))+123)))
	if X < q {
		goto n
	}
	r = b + 112
o:
	e = Fn11138(m, b+20, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+96))
	aa = i(*S(p.Add(a, v(u(b))+107)))
	if aa < 0 {
		goto p
	}
	s = b + 96
q:
	f = Fn11138(m, b+8, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	ac = Fn46957(m, d, e, f, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto r
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ak {
		goto s
	}
	al = *I(p.Add(a, u(f)))
	Fn9058(m, al)
	a = m.M
s:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < am {
		goto t
	}
	an = *I(p.Add(a, u(e)))
	Fn9058(m, an)
	a = m.M
t:
	t = 0
	h = *I(p.Add(a, v(u(b))+32))
	if ac|base.B2i32(h == t) != 0 {
		k = t
		goto c
	}
	if l1 == 0 {
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 304, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 100, 4)))
	y = m.T0[au].(func(*base.Module, i) j)(m, w+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if y == 2 {
		goto d
	}
	aw = Fn54174(m, d, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto d
	}
	Fn58989(m, 211025, 517148, 6761)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = Fn46843(m, b+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	aQ = Fn46335(m, b+88)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	aS = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < aS {
		goto u
	}
	aT = *I(p.Add(a, v(u(b))+96))
	aU = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
u:
	aV = i(*S(p.Add(a, v(u(b))+123)))
	if -1 < aV {
		goto v
	}
	aW = *I(p.Add(a, v(u(b))+112))
	aX = *I(p.Add(a, v(u(b))+120))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
v:
	m.G0 = b + 128
	return k
g:
	k = aA ^ 1
	goto c
b:
	aH = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < aI {
		goto w
	}
	aJ = *I(p.Add(a, v(u(b))+96))
	aK = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
w:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	if -1 < aL {
		goto x
	}
	aM = *I(p.Add(a, v(u(b))+112))
	aN = *I(p.Add(a, v(u(b))+120))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
f:
	return 0
h:
	C = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto y
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
a:
	aC = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = Fn46843(m, b+40)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn46335(m, b+88)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
j:
	n = O
	goto k
l:
	o = Q
	goto m
n:
	r = W
	goto o
e:
	ah = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ai {
		goto z
	}
	aj = *I(p.Add(a, u(e)))
	Fn9058(m, aj)
	a = m.M
z:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
p:
	s = Z
	goto q
r:
	ae = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < af {
		goto A
	}
	ag = *I(p.Add(a, u(f)))
	Fn9058(m, ag)
	a = m.M
A:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto e
d:
	az = *I(p.Add(a, v(u(b))+32))
	aA = Fn46959(m, d, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn54582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c, q, Z, n, aa, ab, ac, t, ad, w, ae, af, ag, ah, ai i
	var aj, x, ak, al, am, an, f, ao, y, ap, aq, ar, as, z, at, au i
	var av, g, A, C, aw, o, r, s, D, E, ax, F, G, K, ay, d i
	var az, L, aA, N, aB, O, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e i
	var P, Q, aL, aM, R, aN, aO, aP, l i
	var S, T, aQ, W, X, aR j
	_, _, _ = at, aL, aN
	Y = m.G0
	c = Y - 64
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if q != 0 {
		goto m
	}
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 64
	return l
f:
	l = 10
	goto d
n:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = g
	*J(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*J(p.Add(a, v(u(c))+12)) = 8589935104
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = C
	if C == g {
		e = g
		goto e
	}
	if u(A+50800016) < 50800000 {
		G = 1
		goto o
	}
	aw = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if o == aw {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	s = *I(p.Add(a, u(o)))
	if r != s {
		goto p
	}
	F = 0
q:
	G = F
o:
	if G == 0 {
		goto h
	}
	K = 0
	ay = i(*B(p.Add(a, k[41])))
	if ay&1 == K {
		e = K
		goto e
	}
h:
	d = *I(p.Add(a, v(u(l1))+80))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 4)))
	if az == 1 {
		e = 0
		goto e
	}
	L = 0
	aA = i(*B(p.Add(a, v(u(d))+113)))
	if aA&32 == L {
		e = L
		goto e
	}
	N = 0
	aB = *I(p.Add(a, v(u(d))+212))
	if aB == N {
		e = N
		goto e
	}
	O = 0
	*I(p.Add(a, v(u(c))+56)) = O
	*I(p.Add(a, v(u(c))+52)) = O
	aC = Fn53486(m, d, c+60)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 84, 4)))
	*I(p.Add(a, v(u(c))+12)) = aE
	Fn54556(m, l1, c+56, c+52)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = d + 216
	*I(p.Add(a, v(u(c))+36)) = d + 252
	aG = *I(p.Add(a, v(u(d))+212))
	*I(p.Add(a, v(u(c))+24)) = aG
	aH = *I(p.Add(a, v(u(d))+248))
	*I(p.Add(a, v(u(c))+32)) = aH
	aI = *I(p.Add(a, v(u(c))+52))
	aJ = Fn57592(m, c+12, c+56, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	e = aJ
e:
	P = *I(p.Add(a, k[42]))
	if l0 == 2 {
		goto i
	}
	if l2 != 0 {
		goto i
	}
	if P&4096 == 0 {
		goto j
	}
	Q = 0
	aL = 18458968
	S = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18458968), 8)))))
	T = S + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18458968), 8))), v(T))
	aQ = *J(p.Add(a, k[43]))
	if S < aQ {
		goto j
	}
	*J(p.Add(a, k[43])) = T
j:
	Fn54583(m, l0, l1, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto f
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if n == aa {
		goto r
	}
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
r:
	ac = base.AtomicLoad32_8u(m, q, i(32))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	ad = *I(p.Add(a, v(u(l1))+80))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad, i(24), 4)))))
	if t != w {
		goto k
	}
	if ac == 0 {
		goto k
	}
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
k:
	if t == w {
		goto s
	}
	af = 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))) = h(af)
	ag = i(*B(p.Add(a, v(u(l1))+21)))
	Fn53764(m, l1, base.B2i32(ag == 5))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
s:
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ai != 0 {
		goto c
	}
	if u(n+51200015) < 399999 {
		goto c
	}
	aj = *I(p.Add(a, k[44]))
	if n == aj {
		goto c
	}
	x = *I(p.Add(a, k[45]))
	if 5 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&46 == 0 {
		goto c
	}
	ak = 0
	al = *I(p.Add(a, k[46]))
	if al == ak {
		goto c
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18416520), 4)))))
	if am&-2 != 2 {
		goto n
	}
c:
	an = 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))) = h(an)
	f = Fn54566(m, l1, l2, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 122 {
		goto t
	}
	if f != 43 {
		goto u
	}
t:
	y = 10
	ap = base.AtomicLoad32_8u(m, l1, i(20))
	if ap == 0 {
		l = y
		goto d
	}
	aq = i(*B(p.Add(a, v(u(l1))+21)))
	Fn53764(m, l1, base.B2i32(aq == 5))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = y
	goto d
u:
	if l2 == 0 {
		l = f
		goto d
	}
	if f != 10 {
		goto v
	}
	Fn53490(m, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
v:
	z = 0
	at = Fn53765(m, l1, 1, z, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = f
	goto d
b:
	return 0
p:
	D = Fn9494(m, s, A, (r-s)>>2)
	a = m.M
	if D != 0 {
		goto w
	}
	E = r
x:
	ax = *I(p.Add(a, v(u(o))+4))
	F = base.B2i32(E != ax)
	goto q
w:
	E = D
	goto x
i:
	if P&8192 == 0 {
		goto l
	}
	R = 0
	aN = 18459064
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, R, i(18459064), 8)))))
	X = W + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, R, i(18459064), 8))), v(X))
	aR = *J(p.Add(a, k[47]))
	if W < aR {
		goto l
	}
	*J(p.Add(a, k[47])) = X
l:
	aO = 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))) = h(aO)
	Fn54567(m, l1, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn54634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, c, j, f, k, d, l, n, e, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = Fn54639(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == l1 {
		goto b
	}
	if b == l2 {
		e = b
		goto c
	}
	c = b
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j != 124 {
		e = c
		goto c
	}
	f = c + 1
	k = *I(p.Add(a, v(u(l0))+36))
	d = Fn54639(m, l0, f, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == d {
		goto b
	}
	Fn17749(m, l0, g, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != l2 {
		c = d
		goto d
	}
	e = d
c:
	return e
b:
	Fn17751(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, d, a, c, e, f i
	b = Fn54648(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == l1 {
		goto b
	}
	a = b
c:
	c = Fn54648(m, l0, a, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != c {
		a = c
		goto c
	}
	return a
b:
	Fn17751(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, e, q, P, y, r, j, k, s, z, A, Q, R, S, T i
	var U, C, f, V, t, w, l, W, D, X, Y, Z, c, E, g, aa i
	var F, ab, ac, h, ad, G, ae, af, ag, ah, H, ai, x, aj, ak, al i
	var am, d, an, n, o, ao, J, K, ap, aq, ar, L i
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1 == l2 {
		goto e
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	q = e + -36
	if 27 < u(q) {
		goto f
	}
	if i(1)<<(uint(q)%32)&134218961 != 0 {
		goto d
	}
	if q != 5 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+24))
	if P == 0 {
		goto g
	}
e:
	Y = Fn54641(m, l0, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
h:
	if c != l1 {
		d = c
		goto b
	}
	if c == l2 {
		d = c
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch E + -36 {
	case 0:
		goto k
	case 1, 2, 3:
		d = c
		goto b
	case 4:
		goto l
	default:
	}
	if E != 94 {
		d = c
		goto b
	}
	g = Fn9012(m, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+36))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = ab
	*I(p.Add(a, u(g))) = 10037992
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(F))+4)) = g
	ac = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(base.B2i32(ac&2032 == 1536))
	d = c + 1
b:
	if d == l1 {
		L = d
		goto m
	}
	J = d
n:
	K = 1
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = Fn54642(m, l0, J, l2, O, N+K, ap+K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = aq
m:
	return L
c:
	Fn17829(m, l0, base.I32_extend8_s(n))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = l1 + o
	goto n
d:
	r = l1 + 1
	if r != l2 {
		goto o
	}
	t = e
	w = l1
i:
	if t&255 != 46 {
		goto e
	}
	l = Fn9012(m, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+36))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = X
	*I(p.Add(a, u(l))) = 10039448
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(D))+4)) = l
	c = w + 1
	goto h
g:
	n = e
	o = 1
	goto c
f:
	y = e + -94
	if 30 < u(y) {
		goto p
	}
	if i(1)<<(uint(y)%32)&1610612737 != 0 {
		goto d
	}
p:
	if u(e+-91) < 2 {
		goto d
	}
	goto g
o:
	if e != 92 {
		t = e
		w = l1
		goto i
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	k = base.I32_extend8_s(j)
	s = 2
	z = j + -36
	if 27 < u(z) {
		goto q
	}
	if i(1)<<(uint(z)%32)&134218993 != 0 {
		n = k
		o = s
		goto c
	}
q:
	A = j + -94
	if 31 < u(A) {
		goto r
	}
	if i(1)<<(uint(A)%32)&-536870911 != 0 {
		n = k
		o = s
		goto c
	}
r:
	if u(j+-91) < 2 {
		n = k
		o = s
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	if Q&1008 != 64 {
		goto s
	}
	R = Fn54647(m, l0, r, l2, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
t:
	if f != l1 {
		c = f
		goto h
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = V
	w = f
	goto i
s:
	T = Fn17902(m, l0, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto u
	}
	C = 0
v:
	f = l1 + C
	goto t
a:
	return 0
u:
	C = 2
	goto v
j:
	Fn17769(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn17773(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+24))
	H = 1
	*I(p.Add(a, v(u(l0))+24)) = ah + H
	ai = *I(p.Add(a, v(u(l0))+16))
	x = Fn54634(m, l0, c+H, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if x == l2 {
		goto j
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ak != 41 {
		goto j
	}
	Fn17774(m, l0, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = am + -1
	d = x + 1
	goto b
k:
	h = Fn9012(m, 12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+36))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = ae
	*I(p.Add(a, u(h))) = 10038064
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(G))+4)) = h
	af = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(base.B2i32(af&2032 == 1536))
	d = c + 1
	goto b
}
func Fn54782(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var ak, f, al, am, E, F, n, o, d, G, an, ao, ap, aq, ar, as i
	var at, au, av, aw, g, H, ax, h, ay, az, aA, aB, q, K, r, L i
	var N, aC, aD, aE, s, t, w, x, aF, O, aG, aH, aI, aJ, aK, aL i
	var aM, P, c, k, Q, aN, l, aO, aP, R, aQ, S, aR, T, V, aS i
	var W, aT, aU, X, y, aV, Y, aW, Z, aX, aY, aZ, a0, a1, aa, z i
	var A, a2, ab, e, C, ac, a3, ad, a4, ae, af, a5, ag, a6, a7, D i
	var ah, a8, a9, ai, aj, ba i
	var bb, bc, bd j
	ak = m.G0
	f = ak - 32
	m.G0 = f
	if l3 == 0 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	F = am
	n = 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if o != al {
		F = o
		n = o
		goto d
	}
	if n == 0 {
		ab = E
		goto e
	}
	d = n
f:
	G = d + 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 340, 1))))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ar = Fn54789(m, G, an, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto g
	}
	at = *I(p.Add(a, v(u(l1))+4))
	au = Fn59005(m, at, f+24, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto h
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	P = aw
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if k == 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+4))
	if Q == 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = Q + aN*(k+-1)
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(l))+24))
	if 65536 < u(aP) {
		goto b
	}
	bc = *J(p.Add(a, v(u(l))+8))
	if v(bc) <= v(l2) {
		Z = l
		goto j
	}
b:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(R) <= u(k) {
		goto k
	}
	aQ = *I(p.Add(a, v(u(c))+4))
	X = aQ
	y = k
l:
	*I(p.Add(a, v(u(c))+8)) = y + 1
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Y = X + aV*y
	base.MemoryFill(m, Y, i(0), i(40))
	aW = *I(p.Add(a, v(u(l0))+252))
	*I(p.Add(a, v(u(l0))+252)) = aW + 40
	Z = Y
j:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	Fn54736(m, l0, Z, l2, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	Fn59003(m, l3, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	a0 = *I(p.Add(a, u(l3)))
	a1 = *I(p.Add(a, v(u(l3))+4))
	aa = a1
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if A != a0 {
		aa = A
		z = A
		goto m
	}
	if z != 0 {
		d = z
		goto f
	}
	a2 = *I(p.Add(a, v(u(l3))+8))
	ab = a2
e:
	if ab != 0 {
		goto n
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(ac) <= u(C) {
		goto o
	}
	a3 = *I(p.Add(a, v(u(e))+4))
	D = C
	ah = a3
p:
	*I(p.Add(a, v(u(e))+8)) = D + 1
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, v(u(l0))+252)) = a8 + 16
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ai = ah + a9*D
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4))) = E
	*J(p.Add(a, u(ai))) = l2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 8)))
	if v(l2) <= v(bd) {
		goto c
	}
	*J(p.Add(a, v(u(aj))+40)) = l2
c:
	m.G0 = f + 32
	return
n:
	Fn58989(m, 1418433, 505868, 1256)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	g = *I(p.Add(a, v(u(l0))+268))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ax = *I(p.Add(a, u(g)))
	h = m.T0[ax].(func(*base.Module, i, i) i)(m, g, 20)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 40
	*I(p.Add(a, u(h))) = g
	*J(p.Add(a, v(u(h))+8)) = 17179869184
	az = *I(p.Add(a, u(g)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, g, 160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+4)) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	L = r&-8 + 8
	bb = j(*U(p.Add(a, v(u(q))+28)))
	if v(base.I64_extend_i32_u(K)+base.I64_extend_i32_u(L)) <= v(bb) {
		s = r
		t = K
		w = q
		goto q
	}
	N = Fn59052(m, H, r+1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	aE = *I(p.Add(a, v(u(d))+20))
	s = aE
	t = aD
	w = N
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = t + L
	x = w + t
	*I(p.Add(a, v(u(f))+8)) = x
	if s == 0 {
		goto r
	}
	aF = *I(p.Add(a, v(u(d))+16))
	base.MemoryCopy(m, x, aF, s)
r:
	O = *I(p.Add(a, v(u(d))+20))
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 1))) = b(aG)
	*I(p.Add(a, v(u(f))+12)) = O
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(f))+16)) = aH
	aI = *I(p.Add(a, v(u(l1))+4))
	aJ = Fn59001(m, aI, f+24, f+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(d))+20))
	aM = *I(p.Add(a, v(u(l0))+252))
	*I(p.Add(a, v(u(l0))+252)) = aL + aM + 216
	P = aJ
	goto i
k:
	S = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, v(u(c))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = R << 1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	W = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, S, aR, T*k, T*V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = V
	*I(p.Add(a, v(u(c))+4)) = W
	aU = *I(p.Add(a, v(u(c))+8))
	X = W
	y = aU
	goto l
o:
	ad = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, v(u(e))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	af = ac << 1
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	ag = m.T0[a5].(func(*base.Module, i, i, i, i) i)(m, ad, a4, ae*C, ae*af)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+12)) = af
	*I(p.Add(a, v(u(e))+4)) = ag
	a7 = *I(p.Add(a, v(u(e))+8))
	D = a7
	ah = ag
	goto p
}
func Fn55091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, b, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, T i
	var bq, z, br, o, A, g, q, U, ap, bs, C, aq, ar, D, bt, E i
	var as, at, F, bu, G, au, av, aw, H, bv, ax, k, c, d, bw, V i
	var ad, bx, ay, az, aA, ae, af, W, r, s, X, aB, by, aC, t, ag i
	var ah, aD, aE, aF, aG, aH, aI, aJ, aK, h, w, Y, aL, bz, K, aM i
	var aN, L, bA, N, aO, aP, O, bB, P, aQ, aR, aS, Q, bC, aT, l i
	var e, f, bD, Z, ai, bE, aU, aV, aW, aj, ak, aa, x, y, ab, aX i
	var bF, aY, R, al, am, aZ, a0, a1, a2, a3, a4, a5, a6, an, a7, n i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, a8, bP, a9, ba, ao, bQ, bR i
	var bS, bT, bU, ac, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, bb, cq, cr, cs, ct j
	_, _, _, _, _, _ = bq, bQ, bT, bW, bZ, b4
	bc = m.G0
	b = bc - 208
	m.G0 = b
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if be < 0 {
		goto p
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = bf
	cm = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cm
q:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if bk < 0 {
		goto r
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = bl
	cn = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = cn
s:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	bq = base.B2i32(T < 0)
	if T < 0 {
		goto t
	}
	z = T
u:
	if z < 11 {
		goto d
	}
	br = *I(p.Add(a, v(u(b))+24))
	if T < 0 {
		goto v
	}
	o = b + 24
w:
	A = o + z
	g = o
	q = z
x:
	U = q + -10
	ap = 0
	if g&3 == ap {
		goto k
	}
	if U == 0 {
		goto k
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bs != 112 {
		goto y
	}
	r = g
	s = U
e:
	X = r
	aB = s
z:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if by != 112 {
		goto A
	}
	t = X
B:
	if t == 0 {
		goto d
	}
	ag = t
	ah = 11158680
	aD = 11
C:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if aE != aF {
		goto D
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		ag = ag + aG
		ah = ah + aG
		aD = aH
		goto C
	}
	aI = 0
E:
	if aI == 0 {
		goto F
	}
	aJ = t + 1
	aK = A - aJ
	if 11 <= aK {
		g = aJ
		q = aK
		goto x
	}
d:
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cg {
		goto G
	}
	ch = *I(p.Add(a, v(u(b))+24))
	ci = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
G:
	cj = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < cj {
		goto H
	}
	ck = *I(p.Add(a, v(u(b))+8))
	cl = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
H:
	m.G0 = b + 208
	return
p:
	bg = *I(p.Add(a, u(l1)))
	bh = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b+8, bg, bh)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		goto q
	}
I:
	return
J:
	cf = *I(p.Add(a, v(u(b))+192))
	*J(p.Add(a, base.MemoryEA(m, v(u(cf)), 112, 8))) = co
	goto d
l:
	cb = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < cc {
		goto K
	}
	cd = *I(p.Add(a, v(u(b))+8))
	ce = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto I
r:
	bm = *I(p.Add(a, v(u(b))+8))
	bn = *I(p.Add(a, v(u(b))+12))
	Fn7948(m, b+24, bm, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto l
	}
	goto s
t:
	z = bp
	goto u
v:
	o = br
	goto w
F:
	if t == A {
		goto d
	}
	if t-o == -1 {
		goto d
	}
	h = o
	w = z
L:
	Y = w + -10
	aL = 0
	if h&3 == aL {
		goto m
	}
	if Y == 0 {
		goto m
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if bz != 112 {
		goto M
	}
	x = h
	y = Y
f:
	ab = x
	aX = y
N:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if bF != 112 {
		goto O
	}
	R = ab
P:
	if R == 0 {
		goto Q
	}
	al = R
	am = 11158680
	aZ = 11
R:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if a0 != a1 {
		goto S
	}
	a2 = 1
	a3 = aZ + -1
	if a3 != 0 {
		al = al + a2
		am = am + a2
		aZ = a3
		goto R
	}
	a4 = 0
T:
	if a4 == 0 {
		an = R
		goto U
	}
	a5 = R + 1
	a6 = A - a5
	if 10 < a6 {
		h = a5
		w = a6
		goto L
	}
Q:
	an = A
U:
	if an == A {
		goto V
	}
	a7 = an - o + 11
W:
	n = Fn7955(m, b+192, b+24, a7, -1, b+204)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto g
	}
	co = Fn7980(m, n, 0, 10)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto X
	}
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bM {
		goto Y
	}
	bN = *I(p.Add(a, u(n)))
	bO = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
Y:
	a8 = b + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = a8
	Fn55108(m, b+192, bj+144, a8, b+204)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto g
	}
	goto J
h:
	t = 0
	goto B
a:
	if k == 0 {
		goto h
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bw == 112 {
		af = c
		W = d
		goto n
	}
	if u(d) < 4 {
		af = c
		W = d
		goto n
	}
	V = c
	ad = d
Z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ay = bx ^ 1886417008
	az = -2139062144
	if (16843008-ay|ay)&az != az {
		r = V
		s = ad
		goto e
	}
	aA = V + 4
	ae = ad + -4
	if 3 < u(ae) {
		V = aA
		ad = ae
		goto Z
	}
	af = aA
	W = ae
n:
	if W == 0 {
		goto h
	}
	r = af
	s = W
	goto e
k:
	k = base.B2i32(U != ap)
	c = g
	d = U
	goto a
y:
	C = q + -11
	aq = 0
	ar = base.B2i32(C != aq)
	D = g + 1
	if D&3 == aq {
		k = ar
		c = D
		d = C
		goto a
	}
	if C == 0 {
		k = ar
		c = D
		d = C
		goto a
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if bt == 112 {
		r = D
		s = C
		goto e
	}
	E = q + -12
	as = 0
	at = base.B2i32(E != as)
	F = g + 2
	if F&3 == as {
		k = at
		c = F
		d = E
		goto a
	}
	if E == 0 {
		k = at
		c = F
		d = E
		goto a
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bu == 112 {
		r = F
		s = E
		goto e
	}
	G = q + -13
	au = 0
	av = base.B2i32(G != au)
	aw = 3
	H = g + aw
	if H&aw == au {
		k = av
		c = H
		d = G
		goto a
	}
	if G == 0 {
		k = av
		c = H
		d = G
		goto a
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if bv == 112 {
		r = H
		s = G
		goto e
	}
	ax = q + -14
	k = base.B2i32(ax != 0)
	c = g + 4
	d = ax
	goto a
A:
	aC = aB + -1
	if aC != 0 {
		X = X + 1
		aB = aC
		goto z
	}
	goto h
D:
	aI = aE - aF
	goto E
i:
	R = 0
	goto P
b:
	if l == 0 {
		goto i
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bD == 112 {
		ak = e
		aa = f
		goto o
	}
	if u(f) < 4 {
		ak = e
		aa = f
		goto o
	}
	Z = e
	ai = f
aa:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aU = bE ^ 1886417008
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		x = Z
		y = ai
		goto f
	}
	aW = Z + 4
	aj = ai + -4
	if 3 < u(aj) {
		Z = aW
		ai = aj
		goto aa
	}
	ak = aW
	aa = aj
o:
	if aa == 0 {
		goto i
	}
	x = ak
	y = aa
	goto f
m:
	l = base.B2i32(Y != aL)
	e = h
	f = Y
	goto b
M:
	K = w + -11
	aM = 0
	aN = base.B2i32(K != aM)
	L = h + 1
	if L&3 == aM {
		l = aN
		e = L
		f = K
		goto b
	}
	if K == 0 {
		l = aN
		e = L
		f = K
		goto b
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bA == 112 {
		x = L
		y = K
		goto f
	}
	N = w + -12
	aO = 0
	aP = base.B2i32(N != aO)
	O = h + 2
	if O&3 == aO {
		l = aP
		e = O
		f = N
		goto b
	}
	if N == 0 {
		l = aP
		e = O
		f = N
		goto b
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bB == 112 {
		x = O
		y = N
		goto f
	}
	P = w + -13
	aQ = 0
	aR = base.B2i32(P != aQ)
	aS = 3
	Q = h + aS
	if Q&aS == aQ {
		l = aR
		e = Q
		f = P
		goto b
	}
	if P == 0 {
		l = aR
		e = Q
		f = P
		goto b
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if bC == 112 {
		x = Q
		y = P
		goto f
	}
	aT = w + -14
	l = base.B2i32(aT != 0)
	e = h + 4
	f = aT
	goto b
O:
	aY = aX + -1
	if aY != 0 {
		ab = ab + 1
		aX = aY
		goto N
	}
	goto i
S:
	a4 = a0 - a1
	goto T
c:
	b7 = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < b8 {
		goto ab
	}
	b9 = *I(p.Add(a, v(u(b))+24))
	ca = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto l
g:
	a9 = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	if a9 == 0 {
		goto ac
	}
	m.ExcPending = 1
	goto c
V:
	a7 = 10
	goto W
X:
	bI = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bJ {
		goto ad
	}
	bK = *I(p.Add(a, u(n)))
	bL = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto g
ac:
	ba = i(bb)
	m.G0 = b
	ao = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 11158524
	*I(p.Add(a, u(ao))) = 0
	bQ = Fn9026(m, ba)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	if bS != 1 {
		goto ae
	}
	bT = Fn9042(m, ba)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	ac = Fn52838(m, b+40, 1, 13582)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 11150416
	bW = Fn9639(m, ac+4, 11158692, 8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto af
	}
	b4 = Fn59015(m, ac)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	goto d
ae:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto c
j:
	b1 = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto ag
	}
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto c
af:
	bY = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = Fn59015(m, ac)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto j
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto j
ag:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, aa, S, ab, ac, T, aj, ak, V, W, X, s, t, k, l, n i
	var w, x, al, y, o, q, r, am, an, ao, z, ap, A, aq, ar, as i
	var at, ad, ae, af, ag, ah, Y, ai, au, av, C, c, d, e, aw, D i
	var ax, E, ay, F, az, G, Z, aA, aB, aC, aD, aE, f i
	var aF, g, H, K, L, N, O, P, Q, h, aG, aH, aI, aJ, aK, aL j
	var aM, aN j
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = R
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if aa != 0 {
		s = aa
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	ac = (R + 7) & -8
	aF = j(*U(p.Add(a, v(u(S))+28)))
	if v(base.I64_extend_i32_u(ab)+base.I64_extend_i32_u(ac)) <= v(aF) {
		V = S
		W = ab
		goto a
	}
	T = Fn59052(m, l3, R)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if T != 0 {
		goto e
	}
	X = 0
f:
	*I(p.Add(a, u(l1))) = X
	s = X
c:
	t = *I(p.Add(a, u(l0)))
	k = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = t<<(uint(k)%32) | t&l<<(uint(n)%32) | (i(u(t)>>(uint(n)%32))&l | i(u(t)>>(uint(k)%32)))
	w = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = w<<(uint(k)%32) | w&l<<(uint(n)%32) | (i(u(w)>>(uint(n)%32))&l | i(u(w)>>(uint(k)%32)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = x<<(uint(k)%32) | x&l<<(uint(n)%32) | (i(u(x)>>(uint(n)%32))&l | i(u(x)>>(uint(k)%32)))
	al = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4))) = y<<(uint(o)%32) | y&q<<(uint(r)%32) | (i(u(y)>>(uint(r)%32))&q | i(u(y)>>(uint(o)%32)))
	am = *I(p.Add(a, u(l1)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	H = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8))) = g<<(uint(H)%64) | g&K<<(uint(L)%64) | (g&N<<(uint(O)%64) | g&P<<(uint(Q)%64)) | (j(v(g)>>(uint(Q)%64))&P | j(v(g)>>(uint(O)%64))&N | (j(v(g)>>(uint(L)%64))&K | j(v(g)>>(uint(H)%64))))
	an = *I(p.Add(a, u(l1)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 8))) = h<<(uint(H)%64) | h&K<<(uint(L)%64) | (h&N<<(uint(O)%64) | h&P<<(uint(Q)%64)) | (j(v(h)>>(uint(Q)%64))&P | j(v(h)>>(uint(O)%64))&N | (j(v(h)>>(uint(L)%64))&K | j(v(h)>>(uint(H)%64))))
	ao = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4))) = z<<(uint(o)%32) | z&q<<(uint(r)%32) | (i(u(z)>>(uint(r)%32))&q | i(u(z)>>(uint(o)%32)))
	ap = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 36, 4))) = A<<(uint(o)%32) | A&q<<(uint(r)%32) | (i(u(A)>>(uint(r)%32))&q | i(u(A)>>(uint(o)%32)))
	aq = i(*B(p.Add(a, v(u(l0))+38)))
	ar = i(*B(p.Add(a, v(u(l0))+40)))
	as = i(*B(p.Add(a, v(u(l0))+39)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ad = i(*B(p.Add(a, v(u(l0))+36)))
	ae = *I(p.Add(a, u(l1)))
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 1))) = b(af)
	ag = 2
	if ad == ag {
		goto g
	}
	ah = af
h:
	if ad == 1 {
		goto i
	}
	Y = ah
j:
	if at == 1 {
		goto k
	}
	ai = Y
l:
	au = as<<3 | ai | (aq<<4 | ar<<5)
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 41, 1))) = b(au)
	av = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, v(u(l0))+48))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 42, 4))) = C<<(uint(c)%32) | C&d<<(uint(e)%32) | (i(u(C)>>(uint(e)%32))&d | i(u(C)>>(uint(c)%32)))
	aw = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 46, 4))) = D<<(uint(c)%32) | D&d<<(uint(e)%32) | (i(u(D)>>(uint(e)%32))&d | i(u(D)>>(uint(c)%32)))
	ax = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 50, 4))) = E<<(uint(c)%32) | E&d<<(uint(e)%32) | (i(u(E)>>(uint(e)%32))&d | i(u(E)>>(uint(c)%32)))
	ay = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 54, 4))) = F<<(uint(c)%32) | F&d<<(uint(e)%32) | (i(u(F)>>(uint(e)%32))&d | i(u(F)>>(uint(c)%32)))
	az = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 58, 4))) = G<<(uint(c)%32) | G&d<<(uint(e)%32) | (i(u(G)>>(uint(e)%32))&d | i(u(G)>>(uint(c)%32)))
	Z = *I(p.Add(a, v(u(l0))+64))
	if Z == 0 {
		goto b
	}
	if Z == 0 {
		goto b
	}
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, v(u(l0))+72))
	base.MemoryCopy(m, aA+62, aB, Z)
b:
	aC = i(*B(p.Add(a, v(u(l0))+40)))
	if aC != 1 {
		goto m
	}
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, v(u(l0))+64))
	f = aD + aE
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+86)), 0, 8))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+78)), 0, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+70)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 94, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+102)), 0, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+110)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+118)), 0, 8))) = aN
m:
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4))) = W + ac
	X = V + W
	goto f
e:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	V = T
	W = ak
	goto a
d:
	return
g:
	ah = ag
	goto h
i:
	Y = 1
	goto j
k:
	ai = Y | 4
	goto l
}
func Fn56226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int32 {
	a := m.M
	var N, c, O, P, r, Q, R, T, s, U, V, W, X, f, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, g, ai, t, aj, ak, al, am, w i
	var an, ao, ap, aq, ar, as, x, n, y, z, k, at, au, o, av, A i
	var aw, C, ax, D, ay, E, az, q, aA, d, aB, aC, aD, aE, aF, aG i
	var F, G, aH, aI, aJ, aK, K, aL, aM, aN, l, aO, aP, aQ, aR, aS i
	var L, aT, aU i
	var aV, e, aW, aX, aY, aZ, a0, a1, a2 j
	_, _, _, _ = Z, ap, aw, ay
	N = m.G0
	c = N - 736
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	r = m.T0[P].(func(*base.Module, i) i)(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-148)), 0, 4)))
	s = r + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	f = Fn11138(m, c+208, 361187)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = Fn46405(m, W, f, c+732)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ae {
		goto f
	}
	af = *I(p.Add(a, u(f)))
	Fn9058(m, af)
	a = m.M
f:
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 88, 4)))
	g = m.T0[ah].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, g, 18410152)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 0
	if al == w {
		x = t
		n = w
		goto g
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, g, 18410152, c+720)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+724))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 731, 1))))
	x = ar
	n = as
g:
	y = 0
	z = base.I32_extend8_s(n)
	if z < y {
		goto h
	}
	k = n & 255
i:
	if k == 0 {
		E = y
		goto j
	}
	at = Fn9478(m, l1)
	a = m.M
	au = Fn9485(m, l1, 47, at+1)
	a = m.M
	o = c + 208
	av = *I(p.Add(a, v(u(c))+720))
	if z < 0 {
		goto k
	}
	A = c + 720
l:
	aw = Fn9465(m, o, A)
	a = m.M
	C = o + k
	ax = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ax)
	D = 1
	ay = Fn9465(m, C+D, au+D)
	a = m.M
	E = o
j:
	az = 0
	*B(p.Add(a, v(u(c))+8)) = b(az)
	*J(p.Add(a, v(u(c))+68)) = 0
	base.MemoryFill(m, c+12, i(0), i(49))
	base.MemoryFill(m, c+96, i(0), i(44))
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 2))) = h(q)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+192)) = e
	*I(p.Add(a, v(u(c))+140)) = c + 136
	*J(p.Add(a, v(u(c))+144)) = e
	*J(p.Add(a, v(u(c))+172)) = e
	aA = 1
	*B(p.Add(a, v(u(c))+200)) = b(aA)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 8)))
	*J(p.Add(a, v(u(c))+80)) = aW
	aX = *J(p.Add(a, v(u(d))+280))
	*J(p.Add(a, v(u(c))+88)) = aX
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	*I(p.Add(a, v(u(c))+104)) = aB
	aC = *I(p.Add(a, v(u(d))+296))
	*I(p.Add(a, v(u(c))+108)) = aC
	aD = *I(p.Add(a, v(u(d))+324))
	*I(p.Add(a, v(u(c))+148)) = aD
	aY = *J(p.Add(a, v(u(d))+132))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 500, 4)))
	*I(p.Add(a, v(u(c))+164)) = aE
	aF = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(c))+4)) = aF
	*I(p.Add(a, u(c))) = q
	*J(p.Add(a, v(u(c))+28)) = aY
	aZ = *J(p.Add(a, v(u(d))+140))
	*J(p.Add(a, v(u(c))+36)) = aZ
	a0 = *J(p.Add(a, v(u(d))+148))
	*J(p.Add(a, v(u(c))+44)) = a0
	a1 = *J(p.Add(a, v(u(d))+156))
	*J(p.Add(a, v(u(c))+96)) = l6
	*J(p.Add(a, v(u(c))+52)) = a1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	*I(p.Add(a, v(u(c))+120)) = aG
	*I(p.Add(a, v(u(c))+64)) = E
	*J(p.Add(a, v(u(c))+192)) = l7
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if F != 0 {
		goto m
	}
	G = q
n:
	*I(p.Add(a, v(u(c))+24)) = G
	if F == 0 {
		goto b
	}
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
	aJ = Fn9471(m, l4, aI)
	a = m.M
	if aJ == aH {
		goto b
	}
	if k == 0 {
		goto b
	}
	aK = i(*B(p.Add(a, v(u(c))+208)))
	if aK&255 == 0 {
		goto b
	}
	K = 0
	Fn52179(m, 1478, 1123377, K, K)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = 140
o:
	aT = i(*S(p.Add(a, v(u(c))+731)))
	if -1 < aT {
		goto p
	}
	aU = *I(p.Add(a, v(u(c))+720))
	Fn9058(m, aU)
	a = m.M
p:
	m.G0 = c + 736
	return L
e:
	ab = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto q
	}
	ad = *I(p.Add(a, u(f)))
	Fn9058(m, ad)
	a = m.M
q:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
d:
	return 0
c:
	goto d
a:
	aQ = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 731, 1))))
	if -1 < aR {
		goto r
	}
	aS = *I(p.Add(a, v(u(c))+720))
	Fn9058(m, aS)
	a = m.M
r:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto d
h:
	k = x
	goto i
k:
	A = av
	goto l
m:
	G = l4
	goto n
b:
	aM = m.G1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+384)), 0, 4)))
	l = 0
	aO = Fn52969(m, aN, l1, l3, c, l2, l5, l, l, l, l, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = aO
	goto o
}
func Fn56407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, k, K, L, w, x, N, O, P, y, r, Q, z, A, R i
	var S, f, g, T, V, l, C, n, W, X, Y, o, D, q, Z, aa i
	var ab, d, ac, ad, ae, af, ag, ah, ai, E, aj, F, ak, s, t, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF i
	var aG, aH, e, aI, aJ j
	_, _, _, _, _, _, _ = N, W, Z, ac, af, aC, aE
	G = m.G0
	c = G - 1280
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	*I(p.Add(a, v(u(c))+1264)) = K
	L = *I(p.Add(a, v(u(k))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	x = i(u(w)>>1) & 15
	if x != 0 {
		goto c
	}
	aG = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1256)) = aG
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 496, 4)))
	if A != 0 {
		goto e
	}
	Fn58989(m, 205767, 518209, 1719)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, v(u(c))+1256)) = i(512) << (uint(x) % 32) & 130048
	N = 0
	O = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	y = (O | P<<16) & 131071
	if y != 0 {
		goto g
	}
	r = 147456
h:
	*H(p.Add(a, v(u(c))+1260)) = h(r)
	Q = i(u(r) >> 16)
	*B(p.Add(a, v(u(c))+1262)) = b(Q)
	goto d
g:
	r = y | 131072
	goto h
i:
	ax = *I(p.Add(a, v(u(c))+1180))
	ay = *I(p.Add(a, v(u(c))+1160))
	Fn57541(m, ax+12, -1, 4, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto j
	}
	Fn56394(m, c+1152)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn53157(m, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn56369(m, c+1152)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	m.G0 = c + 1280
	return 10
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *J(p.Add(a, v(u(z))+48))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1208)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 8))) = e
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1236)), 0, 1))) = b(f)
	g = 1
	T = w & g
	*B(p.Add(a, v(u(c))+1196)) = b(T)
	*I(p.Add(a, v(u(c))+1188)) = S
	*I(p.Add(a, v(u(c))+1184)) = f
	*J(p.Add(a, v(u(c))+1176)) = e
	*I(p.Add(a, v(u(c))+1160)) = f
	*I(p.Add(a, v(u(c))+1156)) = k
	*I(p.Add(a, v(u(c))+1152)) = f
	*I(p.Add(a, v(u(c))+1224)) = A
	*J(p.Add(a, v(u(c))+1200)) = e
	*J(p.Add(a, v(u(c))+1168)) = aH
	*J(p.Add(a, v(u(c))+1228)) = e
	*I(p.Add(a, v(u(c))+1240)) = l0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(c))+1192)) = V
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1252)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(c))+1244)) = e
	l = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = e
	C = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = f
	n = c + 36
	*I(p.Add(a, u(l))) = n
	*J(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+556)) = f
	*J(p.Add(a, v(u(c))+548)) = e
	*I(p.Add(a, v(u(c))+20)) = n
	W = 28
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	Y = X + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(Y))
	o = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	D = c + 576
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = f
	q = c + 580
	*I(p.Add(a, u(o))) = q
	*J(p.Add(a, v(u(c))+560)) = e
	*I(p.Add(a, v(u(c))+1100)) = f
	*J(p.Add(a, v(u(c))+1092)) = e
	*I(p.Add(a, v(u(c))+564)) = q
	Z = 572
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	ab = aa + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(ab))
	*I(p.Add(a, v(u(c))+1108)) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, v(u(c))+1120)) = f
	d = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	*J(p.Add(a, u(o))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(g)
	*I(p.Add(a, v(u(d))+1084)) = f
	*J(p.Add(a, v(u(d))+1076)) = e
	*I(p.Add(a, v(u(d))+548)) = q
	*I(p.Add(a, u(D))) = f
	*I(p.Add(a, u(o))) = q
	ac = 556
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ae = ad + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ae))
	*J(p.Add(a, u(d))) = e
	*J(p.Add(a, u(l))) = e
	*I(p.Add(a, v(u(d))+540)) = f
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, u(C))) = f
	*I(p.Add(a, v(u(d))+4)) = n
	*I(p.Add(a, u(l))) = n
	af = 12
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ah = ag + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ah))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(f)
	*B(p.Add(a, v(u(d))+1090)) = b(f)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ai = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = 1726
	*I(p.Add(a, v(u(c))+1272)) = 518209
	aI = *J(p.Add(a, v(u(c))+1272))
	*J(p.Add(a, v(u(c))+8)) = aI
	E = ai + 472
	Fn58611(m, E, 0, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = Fn53755(m, c+16, 8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 128
	*I(p.Add(a, v(u(c))+1276)) = 1729
	*I(p.Add(a, v(u(c))+1272)) = 518209
	aJ = *J(p.Add(a, v(u(c))+1272))
	*J(p.Add(a, u(c))) = aJ
	s = 0
	t = Fn53750(m, c+1264, c+1256, 2, s, s, c, c+16, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	Fn56390(m, c+1152)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn56396(m, c+1152, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto k
	}
	Fn58989(m, 1083229, 518209, 1746)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
k:
	Fn56393(m, c+1152)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+80))
	at = *I(p.Add(a, v(u(l0))+92))
	Fn54452(m, as, t, at, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(t))+76)) = 0
	Fn57561(m, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
b:
	return 0
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56430(m *base.Module, l0 int32) {
	a := m.M
	var ab, c, n, ac, ad, ae, af, ag, ah, ai, aj, y, r, o, z, A i
	var ak, al, C, am, an, ao, D, ap, aq, E, ar, as, at, au, av, aw i
	var F, ax, ay, az, aA, G, s, aB, aC, K, aD, L, f, N, aE, aF i
	var O, aG, P, Q, aH, aI, aJ, d, t, g, R, S, aK, aL, aM, T i
	var W, aN, aO, aP, X, aQ, aR, aS, l, aT, Y, w, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, x, a3, a4, a5, a6, a7, a8, Z, q, aa, a9 i
	var ba, bb i
	var bc, k, e, bd, be, bf, bg, bh, bi, bj, bk j
	_, _, _, _, _, _, _, _, _, _, _, _ = ay, aE, aH, aK, aN, a0, a4, bd, be, bf, bg, bh
	ab = m.G0
	c = ab - 1184
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn56393(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	*J(p.Add(a, v(u(c))+12)) = 0
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn56394(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, u(l0)))
	Fn56385(m, c+12, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+16))
	r = *I(p.Add(a, v(u(c))+12))
	o = r
f:
	if o != y {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == -1 {
		Z = y
		q = r
		aa = z
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 36, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1172, 4))) = A
	*I(p.Add(a, v(u(c))+1168)) = am
	an = *I(p.Add(a, v(u(C))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 4)))
	D = i(u(ao)>>1) & 15
	if D != 0 {
		goto h
	}
	bc = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1160)) = bc
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 496, 4)))
	if K != 0 {
		goto j
	}
	Fn58989(m, 205767, 518209, 2995)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-4)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = ba
	if q == 0 {
		goto k
	}
	bb = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, q, bb-q)
	a = m.M
k:
	m.G0 = c + 1184
	return
l:
	a4 = Fn53157(m, c+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *I(p.Add(a, v(u(l0))+16))
	a7 = *I(p.Add(a, v(u(c))+16))
	a8 = *I(p.Add(a, v(u(c))+12))
	Z = a7
	q = a8
	aa = a6
	goto d
a:
	a2 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == 0 {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn9018(m, x, a3-x)
	a = m.M
m:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
h:
	*I(p.Add(a, v(u(c))+1160)) = i(512) << (uint(D) % 32) & 130048
	ay = 0
	az = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	G = (az | aA<<16) & 131071
	if G != 0 {
		goto n
	}
	s = 147456
o:
	*H(p.Add(a, v(u(c))+1164)) = h(s)
	aB = i(u(s) >> 16)
	*B(p.Add(a, v(u(c))+1166)) = b(aB)
	goto i
g:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	E = Fn56395(m, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn56432(m, as, c+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(n))+4))
	av = Fn56402(m, au, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(F))) = ax + av
	o = o + 4
	goto f
n:
	s = G | 131072
	goto o
j:
	L = c + 32
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = k
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	N = c + 44
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+564)) = f
	*J(p.Add(a, v(u(c))+556)) = k
	*I(p.Add(a, v(u(c))+28)) = N
	aE = 36
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	O = 1
	aG = aF + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(aG))
	P = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	Q = c + 588
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, v(u(c))+568)) = k
	*I(p.Add(a, v(u(c))+1108)) = f
	*J(p.Add(a, v(u(c))+1100)) = k
	*I(p.Add(a, v(u(c))+572)) = Q
	aH = 580
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	aJ = aI + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(aJ))
	*I(p.Add(a, v(u(c))+1116)) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, v(u(c))+1128)) = f
	d = c + 24
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	R = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	S = c + 588
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	*I(p.Add(a, u(R))) = S
	aK = 556
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aM = aL + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aM))
	*J(p.Add(a, u(d))) = e
	T = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	W = c + 44
	*I(p.Add(a, v(u(d))+4)) = W
	*I(p.Add(a, u(T))) = W
	aN = 12
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aP = aO + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aP))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	X = *I(p.Add(a, v(u(c))+1124))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X<<2)), 14862258, 1))))
	if aQ != 1 {
		goto p
	}
	*I(p.Add(a, v(u(c))+1124)) = 2
p:
	if X != 2 {
		goto q
	}
	aR = i(*B(p.Add(a, v(u(c))+1114)))
	if aR != 1 {
		goto r
	}
	aS = *I(p.Add(a, v(u(c))+1116))
	l = aS<<6&8128 + 18416584
	aT = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aT + -1 {
	case 0, 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
	bd = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
c:
	Y = 0
	*I(p.Add(a, v(u(c))+1116)) = Y
	*B(p.Add(a, v(u(c))+1114)) = b(Y)
r:
	*I(p.Add(a, v(u(c))+1124)) = 2
q:
	*I(p.Add(a, v(u(c))+1132)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 3002
	*I(p.Add(a, v(u(c))+1176)) = 518209
	bi = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, u(c))) = bi
	w = 0
	aU = Fn53750(m, c+1168, c+1160, 2, w, w, c, c+24, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 184, 4)))
	Fn57541(m, aW+12, al, 4, c+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	Fn57561(m, c+24)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto l
	}
e:
	aZ = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn53157(m, c+24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
v:
	bh = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto c
u:
	bg = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto c
t:
	bf = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto c
s:
	be = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto c
}
func Fn56661(m *base.Module, l0 int32) {
	a := m.M
	var g, aj, c, D, E, ak, al, F, am, G, K, an, ao, ap, d, x i
	var k, L, N, aq, ar, as, O, P, at, au, av, aw, y, Q, ax, z i
	var o, q, R, S, T, ay, V, r, W, X, Y, az, aA, aB, A, Z i
	var aC, l, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, aa, ab, a1, C, s i
	var ac, ad, ae, af, t, a2, a3, w, ag, ah, ai, a4, a5, a6, a7, a8 i
	var a9, ba, bb i
	var n, f, bc, bd, be j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, an, aq, at, aE, aG, aI, aK, aM, aO, aQ, aS, aU, aW, aY, a6
	_, _ = a8, ba
	g = 0
	aj = m.G0
	c = aj - 1312
	m.G0 = c
	D = c + 24
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	E = c + 36
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = g
	*J(p.Add(a, v(u(c))+548)) = n
	*I(p.Add(a, v(u(c))+20)) = E
	ak = 28
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	F = 1
	am = al + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(am))
	G = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	K = c + 580
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = g
	*J(p.Add(a, v(u(c))+1092)) = n
	*I(p.Add(a, v(u(c))+564)) = K
	an = 572
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	ap = ao + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(ap))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = g
	*B(p.Add(a, v(u(c))+1106)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = g
	d = c + 16
	x = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	L = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	N = c + 580
	*I(p.Add(a, v(u(d))+548)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = k
	*I(p.Add(a, u(L))) = N
	aq = 556
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	as = ar + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(as))
	*J(p.Add(a, u(d))) = f
	O = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = k
	P = c + 36
	*I(p.Add(a, v(u(d))+4)) = P
	*I(p.Add(a, u(O))) = P
	at = 12
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	av = au + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(av))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(c))+8)) = bc
	aw = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = 756
	*I(p.Add(a, v(u(c))+1152)) = 518164
	bd = *J(p.Add(a, v(u(c))+1152))
	*J(p.Add(a, u(c))) = bd
	y = 0
	Q = Fn53750(m, c+8, aw, 1, y, y, c, c+16, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = Q
	z = *I(p.Add(a, v(u(l0))+24))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 184, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 34, 4)))
	R = 24
	S = 65280
	T = 8
	if z == q<<(uint(R)%32)|q&S<<(uint(T)%32)|(i(u(q)>>(uint(T)%32))&S|i(u(q)>>(uint(R)%32))) {
		goto e
	}
	Fn58989(m, 1436058, 518164, 704)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = Fn59017(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, v(u(l0))+32)) = 38
	a8 = Fn53157(m, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	m.G0 = c + 1312
	return
b:
	a5 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn53157(m, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
c:
	return
e:
	V = *I(p.Add(a, v(u(l0))+28))
	r = *I(p.Add(a, v(u(o))+4))
	W = 24
	X = 65280
	Y = 8
	if V == r<<(uint(W)%32)|r&X<<(uint(Y)%32)|(i(u(r)>>(uint(Y)%32))&X|i(u(r)>>(uint(W)%32))) {
		goto i
	}
	Fn58989(m, 1435359, 518164, 705)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto f
i:
	aA = i(*B(p.Add(a, v(u(o))+24)))
	aB = i(*B(p.Add(a, v(u(o))+25)))
	A = aA<<8 | aB
	if A == 10 {
		goto d
	}
	if A == 18 {
		goto d
	}
	Z = Fn53409(m, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if Z&32 == 0 {
		goto d
	}
	l = Fn52838(m, c+1152, 1, 12456)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4))) = 725
	*I(p.Add(a, v(u(l))+152)) = 518164
	*I(p.Add(a, u(l))) = 11200404
	e = l + 4
	aE = Fn9639(m, e, 1020009, 14)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn8123(m, e, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9639(m, e, 1535584, 9)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9639(m, e, 492509, 4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9639(m, e, 1526792, 7)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn8119(m, e, z)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9639(m, e, 1526007, 6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn8119(m, e, V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9639(m, e, 1513588, 7)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn8119(m, e, Z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
d:
	a0 = *I(p.Add(a, v(u(l0))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ab = a0 - aa
	a1 = *I(p.Add(a, v(u(l0))+32))
	C = o + a1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ac = 24
	ad = 65280
	ae = 8
	af = s<<(uint(ac)%32) | s&ad<<(uint(ae)%32) | (i(u(s)>>(uint(ae)%32))&ad | i(u(s)>>(uint(ac)%32)))
	if u(ab) < u(af) {
		goto j
	}
	t = af
k:
	if t == 0 {
		goto l
	}
	a2 = *I(p.Add(a, v(u(l0))+16))
	base.MemoryCopy(m, a2+aa, C+8, t)
l:
	a3 = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = a3 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, v(u(l0))+28)) = w<<(uint(ag)%32) | w&ah<<(uint(ai)%32) | (i(u(w)>>(uint(ai)%32))&ah | i(u(w)>>(uint(ag)%32)))
	Fn57561(m, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto h
a:
	m.ExcPending = 0
	m.G0 = c
	aY = Fn59017(m, l)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = ab
	goto k
}
func Fn57165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, O, h, n, o, aE, C, aF, aG, P, aH, Q, aI, R, k, aJ i
	var D, q, S, g, aK, r, aL, aM, aN, aO, T, aP, aQ, V, W, X i
	var c, aR, Y, E, aS, aT, aU, Z, aa, aV, aW, ab, ac, d, aX, ad i
	var F, aY, aZ, a0, ae, af, a1, a2, s, ag, ah, ai, t, aj, ak, al i
	var e, a3, l, am, a4, a5, f, a6, a7, an, a8, ao, a9, ap, ba, w i
	var G, bb, bc, aq, ar, bd, be, as, at, bf, x, K, bg, bh, au, y i
	var z, bi, bj, av, bk, aw, bl, ax, L, bm, ay, A, az, aA, aB i
	var aC, aD j
	if l1 == 0 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if N == 0 {
		goto e
	}
	O = 0
	h = O
	n = N
	o = O
l:
	if u(h+-1) < 2 {
		l = n
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 100, 4)))
	if C == 0 {
		k = h
		goto f
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 47, 1))))
	if aF&4 == 0 {
		k = h
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 60, 4)))
	P = aG + o
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 16, 4)))
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 2))))
	if aI&4095 != 0 {
		goto m
	}
	R = Q & 32767
n:
	k = R
f:
	if k != 0 {
		goto o
	}
	D = 0
p:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3+12+k<<2)), 0, 4)))
	if q < 0 {
		l = n
		goto c
	}
	if q&536870912 == 0 {
		goto q
	}
	g = -2
g:
	aK = 0
	r = l2 + D
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 80, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 100, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 60, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aO+o)), 0, 4)))
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 2))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+14)), 0, 1))))
	V = (aP | aQ<<16) & 1023
	switch V {
	case 0, 1, 5, 6:
		goto r
	case 2, 3, 4:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	default:
		e = aK
	}
h:
	switch V {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	default:
	}
a:
	a3 = *I(p.Add(a, v(u(l3))+4))
	l = a3
c:
	am = h + 1
	if u(am) < u(l) {
		h = am
		n = l
		o = o + 12
		goto l
	}
e:
	return
k:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 100, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 348, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 64, 4)))
	an = a7 + 0
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if a8&64 == 0 {
		goto C
	}
	ao = -1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	ap = a9 & 1023
	if ap == 0 {
		y = ao
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	w = ba
	G = 0
D:
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))))
	if bb&4095 != 0 {
		goto i
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bc != an {
		goto i
	}
	z = G
j:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 47, 1))))
	if bi&4 == 0 {
		L = z
		goto E
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	av = bj + z*12
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 2))))
	if bl&4095 != 0 {
		goto F
	}
	ax = aw & 32767
G:
	L = ax
E:
	if L == 0 {
		ay = 0
		goto H
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l3+L<<2)), 8, 4)))
	ay = bm & 268435455
H:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2+ay)), 4, 4)))
	az = 24
	aA = 65280
	aB = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = A<<(uint(az)%32) | A&aA<<(uint(aB)%32) | (i(u(A)>>(uint(aB)%32))&aA | i(u(A)>>(uint(az)%32)))
	goto e
m:
	R = i(u(Q) >> 16)
	goto n
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8+k<<2)), 0, 4)))
	D = aJ & 268435455
	goto p
q:
	if q&268435456 != 0 {
		g = -5
		goto g
	}
	S = q&268435455 - D
	if S == -1 {
		l = n
		goto c
	}
	g = S
	goto g
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = 24
	ak = 65280
	al = 8
	e = t<<(uint(aj)%32) | t&ak<<(uint(al)%32) | (i(u(t)>>(uint(al)%32))&ak | i(u(t)>>(uint(aj)%32)))
	goto h
r:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ag = 24
	ah = 65280
	ai = 8
	e = s<<(uint(ag)%32) | s&ah<<(uint(ai)%32) | (i(u(s)>>(uint(ai)%32))&ah | i(u(s)>>(uint(ag)%32)))
	goto h
t:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	if ab != 0 {
		ae = ab
		goto I
	}
	ac = 0
	d = Fn59055(m, ac, 513, ac)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	if d == 0 {
		goto J
	}
	ad = d + 16
	aD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aD
	F = d + 24
	aY = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = aY
	*I(p.Add(a, u(ad))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4)))))
	a0 = aZ + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), u(a0))
J:
	*I(p.Add(a, v(u(l4))+40)) = d
	ae = d
I:
	af = Fn59051(m, ae, r, g+1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l4))+32)) = af
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af+g)), 0, 1))) = b(a2)
	goto a
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	if W != 0 {
		Z = W
		goto K
	}
	X = 0
	c = Fn59055(m, X, 513, X)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	if c == 0 {
		goto L
	}
	Y = c + 16
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aC
	E = c + 24
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = aS
	*I(p.Add(a, u(Y))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	aU = aT + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), u(aU))
L:
	*I(p.Add(a, v(u(l4))+40)) = c
	Z = c
K:
	aa = Fn59051(m, Z, r, g+1)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		*I(p.Add(a, v(u(l4))+36)) = aa
		aW = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(aa+g)), 0, 1))) = b(aW)
		goto a
	}
d:
	return
B:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8))) = base.I64_extend_i32_u(e)
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4))) = e
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4))) = e
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4))) = e
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = e
	goto a
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = e
	goto a
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = e
	goto a
M:
	z = K
	goto j
b:
	z = y
	goto j
C:
	ar = -1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 47, 1))))
	if be&4 != 0 {
		goto N
	}
	as = 10
O:
	at = i(u(bd)>>(uint(as)%32)) & 1023
	if at == 0 {
		y = ar
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	x = bf
	K = 0
P:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if an != bg {
		goto Q
	}
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 2))))
	if bh&4095 == 0 {
		goto M
	}
Q:
	au = K + 1
	if at != au {
		x = x + 12
		K = au
		goto P
	}
	y = ar
	goto b
i:
	aq = G + 1
	if ap != aq {
		w = w + 12
		G = aq
		goto D
	}
	y = ao
	goto b
N:
	as = 20
	goto O
F:
	ax = i(u(aw) >> 16)
	goto G
}
func Fn57354(m *base.Module) {
	a := m.M
	var X, o, c, b, Y, Z, q, aa, r, f, s, ab, ac, t, ad, w i
	var x, y, z, ae, A, g, B, af, ag, C, ah, D, E, d, ai, F i
	var aj, ak, al, G, e, am, H, an, ao, ap, K, h, aq, L, l, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, N, aP, O, aQ, aR, P, n, Q, R i
	var aS, aT, S, aU, aV, aW i
	var aX, T, aY, aZ, W, a0 j
	_, _, _ = Y, ak, ao
	X = 0
	o = m.G0
	c = (o - 128) & -64
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	if b == X {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = b + 2880
	Y = Fn57139(m, b+2484, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 4)))
	if q == 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4)))
	if aa == 0 {
		x = q
		goto d
	}
	r = 0
	f = r
	s = r
e:
	ab = *I(p.Add(a, v(u(b))+640))
	Fn57691(m, ab+f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = s + 1
	ad = *I(p.Add(a, v(u(b))+644))
	if u(t) < u(ad) {
		f = f + 4
		s = t
		goto e
	}
	w = *I(p.Add(a, v(u(b))+640))
	if w == 0 {
		goto f
	}
	x = w
d:
	Fn9058(m, x+-16)
	a = m.M
f:
	y = 0
	*I(p.Add(a, v(u(b))+640)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 832, 4)))
	if z == y {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 836, 4)))
	if ae == 0 {
		E = z
		goto h
	}
	A = 0
	g = A
	B = A
i:
	af = *I(p.Add(a, v(u(b))+832))
	Fn57691(m, af+g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = B + 1
	ah = *I(p.Add(a, v(u(b))+836))
	if u(C) < u(ah) {
		g = g + 4
		B = C
		goto i
	}
	D = *I(p.Add(a, v(u(b))+832))
	if D == 0 {
		goto j
	}
	E = D
h:
	Fn9058(m, E+-16)
	a = m.M
j:
	*I(p.Add(a, v(u(b))+832)) = 0
	d = b + 384
	aX = j(*U(p.Add(a, v(u(b))+384)))
	Fn57102(m, d, 0, aX)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = T
	*J(p.Add(a, u(c))) = T
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if F == 0 {
		goto k
	}
	Fn9058(m, F+-16)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = 0
k:
	aj = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(d))) = aj
	ak = 64
	aY = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(64), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(64), 8))), v(aY))
	al = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(d))+4)) = al
	*I(p.Add(a, v(u(c))+4)) = 0
	G = *I(p.Add(a, v(u(c))+4))
	if G == 0 {
		goto l
	}
	Fn9058(m, G+-16)
	a = m.M
l:
	e = b + 192
	aZ = j(*U(p.Add(a, v(u(b))+192)))
	Fn57102(m, e, 0, aZ)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	W = 0
	*J(p.Add(a, v(u(c))+64)) = W
	*J(p.Add(a, u(c))) = W
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if H == 0 {
		goto m
	}
	Fn9058(m, H+-16)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = 0
m:
	an = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = an
	ao = 64
	a0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(64), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(64), 8))), v(a0))
	ap = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(e))+4)) = ap
	*I(p.Add(a, v(u(c))+4)) = 0
	K = *I(p.Add(a, v(u(c))+4))
	if K == 0 {
		goto n
	}
	Fn9058(m, K+-16)
	a = m.M
n:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1092, 4)))
	if h == 0 {
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	Fn9058(m, h-aq)
	a = m.M
o:
	L = 0
	*I(p.Add(a, v(u(b))+1092)) = L
	l = *I(p.Add(a, v(u(b))+128))
	if l == L {
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	Fn9058(m, l-ar)
	a = m.M
p:
	*I(p.Add(a, v(u(b))+128)) = 0
	Fn53150(m, b+1600)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn53150(m, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn53150(m, b+2688)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn53150(m, b+1472)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn53150(m, b+1424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn53150(m, b+984)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn53150(m, b+1224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn53150(m, b+1348)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn53150(m, b+2820)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn53150(m, b+1856)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn57691(m, b+2868)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn57691(m, b+1536)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn57691(m, b+1408)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn57691(m, b+1344)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn57691(m, b+2816)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn57691(m, b+1280)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn57691(m, b+1024)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn57691(m, b+840)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn57691(m, b+2564)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn57691(m, b+1792)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn57691(m, b+1888)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn57691(m, b+1896)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn57691(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	N = *I(p.Add(a, k[48]))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = Fn57355(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O+-4)), 0, 4)))
	Fn9058(m, O-aR)
	a = m.M
	P = 0
	*I(p.Add(a, u(N))) = P
	n = *I(p.Add(a, k[48]))
	if n == P {
		goto q
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if Q == 0 {
		goto r
	}
	R = Fn57355(m, Q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(R+-4)), 0, 4)))
	Fn9058(m, R-aT)
	a = m.M
r:
	Fn9058(m, n)
	a = m.M
q:
	S = 0
	*I(p.Add(a, k[49])) = S
	*I(p.Add(a, k[48])) = S
	m.G0 = o
	return
g:
	Fn58989(m, 205326, 513418, 1405)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 205354, 513418, 1432)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 205307, 513418, 829)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, K, b, f, L, q, N, O, P, Q, R, S, T, U, V i
	var W, X, g, Y, Z, aa, ab, ac, ad, h, ae, af, ag, ah, ai, aj i
	var r, s, t, w, x, y, ak, al, am, l, an, e, ao, ap, aq, ar i
	var as, at, z, A, C, D, E, F, au, av, G, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var d i
	var a5, a6, a7, a8, a9, ba j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, R, U, W, Z, ac, af, ai, ao, aq, as, ax, az, aC, aE
	_, _, _, _, _, _, _, _ = aH, aK, aM, aS, aU, aY, a1, a3
	J = m.G0
	c = J - 160
	m.G0 = c
	K = m.G4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if b != 0 {
		goto l
	}
	d = 0
b:
	m.G0 = c + 160
	return d
l:
	if l0 != 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	if b == 20 {
		goto j
	}
	if b != 51 {
		goto h
	}
	d = 72
	goto b
e:
	d = 71
	goto b
m:
	aU = Fn59015(m, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if aW != 1 {
		goto e
	}
	o = Fn52838(m, c+8, 1, 12594)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	aY = Fn9639(m, o+4, 1233044, 110)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto n
	}
	a3 = Fn59015(m, o)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
k:
	d = 81
	goto b
o:
	aS = Fn59015(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto k
c:
	d = b + 100
	goto b
p:
	if b == 44 {
		goto e
	}
	goto c
q:
	d = 83
	goto b
r:
	d = 82
	goto b
s:
	aQ = 0
	aR = i(*B(p.Add(a, base.MemoryEA(m, 0, 18469344, 1))))
	if aR == aQ {
		goto c
	}
	d = 75
	goto b
f:
	d = 74
	goto b
t:
	if b != 75 {
		goto c
	}
	goto f
j:
	d = 73
	goto b
i:
	if 30 < b {
		goto u
	}
	switch b + -2 {
	case 0:
		goto k
	case 1, 2, 3:
		goto c
	case 4:
		goto s
	default:
	}
	if b == 20 {
		goto j
	}
	if b != 27 {
		goto c
	}
	aO = 0
	aP = i(*B(p.Add(a, base.MemoryEA(m, 0, 18469344, 1))))
	if aP == aO {
		goto c
	}
	d = 79
	goto b
h:
	f = Fn52838(m, c+8, 1, 12592)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	q = f + 4
	N = Fn9639(m, q, 1515191, 30)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	P = Fn8117(m, q, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = Fn9639(m, q, 1214790, 21)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto g
	}
	W = Fn59015(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if b == 2 {
		goto v
	}
	if b != 44 {
		goto w
	}
	g = Fn52838(m, c+8, 1, 12593)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	Z = Fn9639(m, g+4, 1332870, 58)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto x
	}
	goto m
a:
	return 0
g:
	T = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = Fn59015(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
w:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if r != 0 {
		t = r
		goto y
	}
	s = 17643464
	*I(p.Add(a, k[11])) = s
	t = s
y:
	w = b >> 31
	x = b ^ w - w
	if 79 < u(x) {
		goto z
	}
	y = x
A:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(y<<1)), 9714976, 2))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	am = Fn9264(m, ak+9713392, al)
	a = m.M
	if am == 0 {
		goto B
	}
	l = Fn52838(m, c+8, 1, 12596)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150416
	e = l + 4
	ao = Fn9639(m, e, 1515262, 13)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	aq = Fn8117(m, e, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	as = Fn9639(m, e, 1495779, 8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	z = *I(p.Add(a, k[11]))
	if z != 0 {
		C = z
		goto C
	}
	A = 17643464
	*I(p.Add(a, k[11])) = A
	C = A
C:
	D = b >> 31
	E = b ^ D - D
	if 79 < u(E) {
		goto D
	}
	F = E
E:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(F<<1)), 9714976, 2))))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	G = Fn9264(m, au+9713392, av)
	a = m.M
	aw = Fn9478(m, G)
	a = m.M
	ax = Fn9639(m, e, G, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = Fn9639(m, e, 1498852, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	aE = Fn59015(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
B:
	n = Fn52838(m, c+8, 3, 12597)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	aH = Fn9639(m, n+4, 1216648, 89)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto F
	}
	aM = Fn59015(m, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
v:
	h = Fn52838(m, c+8, 1, 12595)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	af = Fn9639(m, h+4, 1095221, 72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto G
	}
	goto o
x:
	ab = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = Fn59015(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
G:
	ah = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn59015(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
z:
	y = 0
	goto A
d:
	aB = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn59015(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
D:
	F = 0
	goto E
F:
	aJ = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn59015(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
u:
	if 50 < b {
		goto H
	}
	switch b + -31 {
	case 0:
		goto f
	case 1, 3, 4, 5:
		goto c
	case 2:
		goto q
	case 6:
		goto r
	default:
		goto p
	}
H:
	switch b + -51 {
	case 0:
		d = 72
		goto b
	case 1, 2:
		goto c
	case 3:
		goto f
	default:
		goto t
	}
n:
	a0 = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn59015(m, o)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
}
func Fn57612(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var G, ao, c, g, H, K, L, N, h, O, t, ap, P, Q, w, R i
	var T, U, l, d, e, x, aq, ar, as, at, au, V, av, q, W, X i
	var Y, aw, ax, y, r, Z, z, aa, ab, ac, ay, ad, A, az, aA, ae i
	var af, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, n, ag, ah, aL, ai i
	var aj, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, C i
	var a0, ak, a1, a2, D i
	var al, a3, am, o, an, E, s, F, a4, a5, a6, a7, a8 j
	_, _, _, _, _, _, _ = at, aC, aL, aM, aT, aY, a1
	G = 0
	ao = m.G0
	c = ao - 8432
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	al = base.I64_extend_i32_u(g)
	if v(l3) <= v(al) {
		N = 1
		goto k
	}
	a3 = base.I64_div_u_s(l3, al)
	H = base.I32_wrap_i64(a3)
	K = 64
	if u(H) < u(K) {
		goto l
	}
	L = K
m:
	N = L
k:
	h = N * g
	O = h + g
	t = Fn9060(m, 1, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if t == 0 {
		d = G
		goto c
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 240, 244))) = t + 1
	*I(p.Add(a, v(u(c))+184)) = O + -1
	P = c + 240
	Q = c + 184
	w = *I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4)))
	if u(w) < u(h) {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	T = (R + g + -1) & (0 - g)
	U = T - R
	if u(w-h) < u(U) {
		goto d
	}
	*I(p.Add(a, u(P))) = T
	*I(p.Add(a, u(Q))) = w - U
d:
	l = *I(p.Add(a, v(u(c))+240))
	if l == 0 {
		d = G
		goto c
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l+-8), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA32(m, u(l+-4), 0, 4))) = l - t
	d = l
c:
	if v(l3) <= v(l2) {
		goto e
	}
	am = base.I64_extend_i32_u(h)
	o = l2
	e = 10
n:
	x = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 220, 224))) = x
	*J(p.Add(a, v(u(c))+212)) = 0
	*I(p.Add(a, v(u(c))+196)) = x
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*J(p.Add(a, v(u(c))+184)) = 8589935104
	an = l3 - o
	if v(an) < v(am) {
		goto o
	}
	E = am
p:
	aq = Fn57613(m, c+184, l0, l1, d, o, base.I32_wrap_i64(E))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 10 {
		goto q
	}
	if d == 0 {
		goto r
	}
	as = *I(p.Add(a, base.MemoryEA32(m, u(d+-4), 0, 4)))
	Fn9058(m, d-as)
	a = m.M
r:
	D = 0
f:
	m.G0 = c + 8432
	return D
l:
	L = H
	goto m
a:
	return 0
e:
	if d == 0 {
		goto s
	}
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(d+-4), 0, 4)))
	Fn9058(m, d-a0)
	a = m.M
s:
	ak = 1
	if l4 == 0 {
		D = ak
		goto f
	}
	a1 = Fn57595(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	D = ak
	goto f
q:
	s = E + o
	if l4 == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA32(m, 0, 18424808, 18424816)))
	if F == 0 {
		goto b
	}
	a4 = base.I64_div_u_s(s, F)
	a5 = base.I64_div_u_s(o, F)
	if a4 == a5 {
		goto b
	}
	at = Fn57595(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	if v(l3) < 105906176 {
		C = e
		goto g
	}
	if base.F32_ge(base.F32_mul(base.F32_div(base.F32_convert_i64_u(s), base.F32_convert_i64_u(l3)), f(100)), base.F32_convert_i32_u(e)) == 0 {
		C = e
		goto g
	}
	*I(p.Add(a, v(u(c))+32)) = 11200428
	V = Fn15420(m, c+36)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+176)) = 12884914775
	q = 12887
	W = 0
	X = *I(p.Add(a, base.MemoryEA32(m, 0, 17708184, 17708188)))
	if X == W {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA32(m, u(X), 52, 56)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(Y), 4, 8)))
	if aw == 0 {
		goto h
	}
	ax = Fn11504(m, Y, q)
	a = m.M
	A = ax
i:
	*I(p.Add(a, base.MemoryEA32(m, u(c+16), 0, 4))) = e
	*I(p.Add(a, u(c))) = l0
	*J(p.Add(a, v(u(c))+8)) = j(v(l3) >> 20)
	az = Fn9423(m, c+240, 8192, A, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c+232), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c), 224, 232))) = 0
	if u(az+-1) <= 8190 {
		goto t
	}
	ae = 0
	n = ae
	ag = 0
	ah = ae
u:
	aL = base.B2i32(base.I32_extend8_s(n) < 0)
	if base.I32_extend8_s(n) < 0 {
		goto v
	}
	ai = c + 224
w:
	if base.I32_extend8_s(n) < 0 {
		goto x
	}
	aj = n & 255
y:
	aM = Fn9639(m, V, ai, aj)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto z
	}
	aV = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 235, 236))))
	if -1 < aV {
		goto A
	}
	aW = *I(p.Add(a, v(u(c))+224))
	aX = *I(p.Add(a, v(u(c))+232))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
A:
	*I(p.Add(a, v(u(c))+32)) = 11150376
	aY = Fn59015(m, c+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	C = e + 10
g:
	if v(s) < v(l3) {
		o = s
		e = C
		goto n
	}
	goto e
o:
	E = an
	goto p
h:
	y = W
	r = -40
B:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[15]))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[16]))), 0, 4)))
	if q < z {
		goto C
	}
	if q < Z+z {
		goto D
	}
C:
	aa = r + 4
	if aa != 0 {
		y = Z + y
		r = aa
		goto B
	}
	A = 0
	goto i
D:
	ab = 0
	ac = y + q - z
	if ac < ab {
		ad = ab
		goto E
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ac*24+i(k[50]))), 0, 4)))
	ad = ay
E:
	A = ad
	goto i
j:
	aS = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = Fn15421(m, V)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
t:
	af = c + 240
	aB = Fn9478(m, af)
	a = m.M
	aC = Fn7953(m, c+224, af, aB)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		aI = *I(p.Add(a, v(u(c))+228))
		aJ = *I(p.Add(a, v(u(c))+224))
		aK = i(*B(p.Add(a, base.MemoryEA32(m, u(c), 235, 236))))
		n = aK
		ag = aI
		ah = aJ
		goto u
	}
	aE = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 235, 236))))
	if -1 < aF {
		goto F
	}
	aG = *I(p.Add(a, v(u(c))+224))
	aH = *I(p.Add(a, v(u(c))+232))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto j
z:
	aO = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 235, 236))))
	if -1 < aP {
		goto G
	}
	aQ = *I(p.Add(a, v(u(c))+224))
	aR = *I(p.Add(a, v(u(c))+232))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto j
v:
	ai = ah
	goto w
x:
	aj = ag
	goto y
}
func Fn57672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ad, c, A, C, D, E, F, G, K, L, N, ae, d, O, af, P i
	var Q, R, e, S, ag, ah, ai, T, U, aj, f, g, k, l, n, x i
	var ak, V, al, am, an, ao, ap, aq, ar, y, o, W, as, at, au, X i
	var Y, av, q, r, s, t, w, z, aw, Z, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aa, aG, aH, aI, aJ, ab, ac i
	var aK, aL, aM, aN j
	_, _, _, _, _, _ = al, an, ap, ax, az, aB
	ad = m.G0
	c = ad - 208
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 25, 1))))
	D = A<<8 | C
	if D&65535 != 14 {
		d = l2
		goto c
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 2))))
	F = 8
	G = (E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))) & 65535
	K = 32
	if u(K) < u(G) {
		goto i
	}
	L = K
j:
	N = L + 38
	if u(N) <= u(l2) {
		d = N
		goto c
	}
	Fn58989(m, 295103, 517944, 969)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 208
	return ac
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	ac = 0
	goto d
f:
	base.MemoryCopy(m, l3, l1, i(38))
	aa = D & 65535
	if aa != 14 {
		goto k
	}
	aG = 4096
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 2))) = h(aG)
g:
	if u(l2) <= u(d) {
		goto h
	}
	ab = l2 - d
	if ab == 0 {
		goto h
	}
	base.MemoryFill(m, l3+d, i(0), ab)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	ac = 1
	goto d
l:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+-24)), 0, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 8))) = aN
	goto f
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if O == 1 {
		goto n
	}
	if O != 0 {
		goto o
	}
	Fn58989(m, 0, 517944, 976)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
i:
	L = G
	goto j
o:
	Fn58989(m, 0, 517944, 1042)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
n:
	P = 38
	Q = l1 + P
	R = d + -38
	e = R & -16
	S = l3 + P
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	T = 0
	U = Fn52390(m, Q, e, S, ag, ah, 5, ai, T, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if U != -1 {
		goto p
	}
	f = *I(p.Add(a, v(u(l1))+4))
	g = 24
	k = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = f<<(uint(g)%32) | f&k<<(uint(l)%32) | (i(u(f)>>(uint(l)%32))&k | i(u(f)>>(uint(g)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 4)))
	*I(p.Add(a, v(u(c))+16)) = n<<(uint(g)%32) | n&k<<(uint(l)%32) | (i(u(n)>>(uint(l)%32))&k | i(u(n)>>(uint(g)%32)))
	x = Fn52838(m, c+56, 1, 12669)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	V = x + 4
	al = Fn9639(m, V, 1525767, 28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn59032(m, V, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn59015(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
p:
	if U == e {
		goto q
	}
	Fn58989(m, 294748, 517944, 1009)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	y = R & 15
	if y == 0 {
		goto f
	}
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, S+e, Q+e, y)
r:
	o = l3 + d
	W = o + -32
	as = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, v(u(l0))+12))
	X = 0
	Y = Fn52390(m, W, 32, c+16, as, at, 5, au, X, X)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if Y == 32 {
		goto l
	}
	if Y != -1 {
		goto s
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = 24
	s = 65280
	t = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q<<(uint(r)%32) | q&s<<(uint(t)%32) | (i(u(q)>>(uint(t)%32))&s | i(u(q)>>(uint(r)%32)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 4)))
	*I(p.Add(a, v(u(c))+8)) = w<<(uint(r)%32) | w&s<<(uint(t)%32) | (i(u(w)>>(uint(t)%32))&s | i(u(w)>>(uint(r)%32)))
	z = Fn52838(m, c+56, 1, 12670)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150416
	Z = z + 4
	ax = Fn9639(m, Z, 1409831, 28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn59032(m, Z, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn59015(m, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
s:
	Fn58989(m, 294512, 517944, 1033)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
m:
	return 0
k:
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(aH)
	if aa == 17854 {
		aI = 17
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 25, 1))) = b(aI)
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 29, 1))) = b(C)
	*B(p.Add(a, v(u(l3))+28)) = b(A)
	aJ = 15
	*B(p.Add(a, v(u(l3))+25)) = b(aJ)
	goto g
}
func Fn58299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, c, e, av, aw, S, ax, ay, T, V, x, W, y, az, aA, z i
	var A, C, aB, aC, aD, D, X, Y, aE, k, aF, f, Z, E, aa, F i
	var ab, G, aG, aH, K, L, d, N, aI, ac, q, O, P, aJ, aK, aL i
	var ad, ae, aM, af, aN, ag, aO, r, l, aP, aQ, aR, aS, ah, aT, ai i
	var n, aU, aV, aj, aW, ak, aX, al, s, o, aY, Q, t, g, am, an i
	var ao, ap, aZ, a0, aq, a1, a2, a3, a4, a5, ar, w, as, a6, R, at i
	var a7, a8 i
	var a9, ba, bb j
	au = m.G0
	c = au - 432
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = 708
	*I(p.Add(a, v(u(c))+8)) = 503767
	*I(p.Add(a, v(u(c))+16)) = 100
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = a9
	e = Fn59087(m, l2, l1, c+16, -1, c, c+428)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l0 != 1 {
		Y = l2
		goto i
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	S = e + 8
	ax = *I(p.Add(a, v(u(e))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(S+ax<<2)), 0, 4)))
	T = aw&1073741823 + ay&268435455
	V = (T + 7) & 2147483640
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	ba = j(*U(p.Add(a, v(u(x))+28)))
	if v(base.I64_extend_i32_u(V)+base.I64_extend_i32_u(W)) <= v(ba) {
		z = x
		A = W
		goto c
	}
	y = Fn59052(m, l3, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	C = 0
k:
	aB = *I(p.Add(a, v(u(e))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(S+aB<<2)), 0, 4)))
	aD = *I(p.Add(a, v(u(e))+8))
	D = aD & 1073741823
	X = aC&268435455 + D
	if X == 0 {
		goto l
	}
	base.MemoryCopy(m, C, l2-D, X)
l:
	Y = C + D
i:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 100, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	f = i(u(aF)>>13) & 1023
	Z = f * 20
	E = Z + 28
	aa = (Z + 35) & 65528
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	bb = j(*U(p.Add(a, v(u(F))+28)))
	if v(base.I64_extend_i32_u(aa)+base.I64_extend_i32_u(ab)) <= v(bb) {
		K = F
		L = ab
		goto d
	}
	G = Fn59052(m, l3, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if G != 0 {
		goto m
	}
	d = 0
n:
	if E == 0 {
		goto o
	}
	base.MemoryFill(m, d, i(0), E)
o:
	N = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(N)
	*H(p.Add(a, v(u(d))+2)) = h(f)
	*H(p.Add(a, u(d))) = h(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = N
	*I(p.Add(a, v(u(d))+8)) = d + 28
	*H(p.Add(a, v(u(d))+4)) = h(f)
	Fn53946(m, d, k, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	ac = 8
	q = 0
	O = 16
	P = ac
q:
	aJ = *I(p.Add(a, v(u(d))+8))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if aL&4 != 0 {
		goto r
	}
	ad = 10
s:
	ae = i(u(aK)>>(uint(ad)%32)) & 1023
	if q != 0 {
		af = 0
		goto t
	}
	aM = i(*B(p.Add(a, v(u(k))+33)))
	af = i(u(aM&16) >> 4)
t:
	if ae == 0 {
		goto u
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	ag = aN + q*12
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	r = aO
	l = 0
v:
	if l != 0 {
		goto w
	}
	aP = i(*B(p.Add(a, v(u(l1))+33)))
	if (af^-1)&i(u(aP&16)>>4) != 0 {
		goto e
	}
w:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if aQ != aR {
		goto e
	}
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 2))))
	ah = aS & 4095
	if ah == 0 {
		n = l
		goto f
	}
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 2))))
	if u(aT&4095+-1) < u(ah) {
		n = l
		goto f
	}
e:
	ai = l + 1
	if ae != ai {
		r = r + 12
		l = ai
		goto v
	}
u:
	n = -1
f:
	if n == -1 {
		goto x
	}
	aU = i(*B(p.Add(a, v(u(l1))+47)))
	if aU&4 == 0 {
		s = n
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	aj = aV + n*12
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 4)))
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 2))))
	if aX&4095 != 0 {
		goto z
	}
	al = ak & 32767
A:
	s = al
y:
	o = aJ + O
	if s != 0 {
		goto B
	}
	Q = 0
C:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+12+s<<2)), 0, 4)))
	if 0 <= t {
		goto D
	}
	g = -1
b:
	am = Y + Q
	*I(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 4))) = am
	an = o + -8
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = g
	ao = o + -12
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(ap)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ+P)), 0, 2))))
	aq = a0 & 4095
	if aq == ap {
		goto g
	}
	if g == -1 {
		goto g
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	a3 = Fn54296(m, a1, a2&31, aq, g, am)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, u(an))) = a3
	a5 = 0
	*B(p.Add(a, u(ao))) = b(a5)
g:
	ar = q + 1
	if f != ar {
		q = ar
		O = O + 20
		P = P + 12
		goto q
	}
p:
	w = *I(p.Add(a, v(u(c))+428))
	if w == 0 {
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	Fn59059(m, w)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if as == 0 {
		goto h
	}
	R = as
E:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	Fn59057(m, w, R)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if at != 0 {
		R = at
		goto E
	}
h:
	m.G0 = c + 432
	return d
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4))) = A + V
	C = z + A
	goto k
j:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	z = y
	A = aA
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4))) = L + aa
	d = K + L
	goto n
m:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = G
	L = aH
	goto d
x:
	Fn58989(m, 983052, 503767, 737)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = 20
	goto s
z:
	al = i(u(ak) >> 16)
	goto A
B:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e+ac+s<<2)), 0, 4)))
	Q = aY & 268435455
	goto C
D:
	if t&536870912 != 0 {
		g = -2
		goto b
	}
	if t&268435456 != 0 {
		g = -5
		goto b
	}
	g = t&268435455 - Q
	goto b
}
func Fn58713(m *base.Module, l0 int32) int64 {
	a := m.M
	var E, s, b, c, F, G, H, J, K, L, q, t, w, x, N, O i
	var P, Q, R, T, e, y, f, k, d, g, n, U, V, W, X, Y i
	var Z, r, z, A, C, aa, ab, ac, ad, ae, af, h i
	var o, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	var av, D, l j
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if E&64 != 0 {
		goto d
	}
	s = 3
e:
	b = l0 + s
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c == 255 {
		goto f
	}
	if -1 < base.I32_extend8_s(c) {
		e = c
		goto a
	}
	if 191 < u(c) {
		goto g
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	e = c<<8&16128 | F
a:
	return base.I64_extend_i32_u(e)
f:
	y = 1
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	o = base.I64_extend_i32_u(f) & 255
	if 0 <= f {
		k = y
		l = o
		goto c
	}
	if 4294967231 < u(f) {
		goto h
	}
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	k = 2
	l = o<<8&16128 | ag
c:
	d = b + y + k
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = g & 255
	if -1 < g {
		h = n
		goto b
	}
	if 4294967231 < u(g) {
		goto i
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	h = n<<8&16128 | U
b:
	return l<<32 | base.I64_extend_i32_u(h)
d:
	s = 4
	goto e
g:
	if !(223 < u(c)) {
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = G<<8 | c<<16&2031616 | H
		goto a
	}
	if !(239 < u(c)) {
		J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		e = J<<16 | c<<24&251658240 | K<<8 | L
		goto a
	}
	if !(247 < u(c)) {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
		t = 24
		w = 65280
		x = 8
		e = q<<(uint(t)%32) | q&w<<(uint(x)%32) | (i(u(q)>>(uint(x)%32))&w | i(u(q)>>(uint(t)%32)))
		goto a
	}
	if !(251 < u(c)) {
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		e = c<<8 | N | -1024
		goto a
	}
	if c != 254 {
		O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = c<<16 | O<<8 | P | -131072
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	e = Q<<16 | R<<8 | T | -16777216
	goto a
h:
	if !(4294967263 < u(f)) {
		ah = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		k = 3
		l = ah<<8 | o<<16&2031616 | ai
		goto c
	}
	if 4294967279 < u(f) {
		goto j
	}
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	D = aj<<16 | o<<24&251658240 | ak<<8 | al
k:
	k = 4
	l = D
	goto c
j:
	if !(4294967287 < u(f)) {
		am = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		an = j(*B(p.Add(a, v(u(b))+2)))
		ao = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		ap = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
		k = 5
		l = am<<16 | an<<24 | ao<<8 | ap
		goto c
	}
	if !(4294967291 < u(f)) {
		aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		k = 2
		l = o<<8 | aq | 4294966272
		goto c
	}
	if !(4294967293 < u(f)) {
		ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		as = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		k = 3
		l = o<<16 | ar<<8 | as | 4294836224
		goto c
	}
	at = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	D = at<<16 | au<<8 | av | 4278190080
	goto k
i:
	if !(4294967263 < u(g)) {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		h = V<<8 | n<<16&2031616 | W
		goto b
	}
	if !(4294967279 < u(g)) {
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		h = X<<16 | n<<24&251658240 | Y<<8 | Z
		goto b
	}
	if !(4294967287 < u(g)) {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		z = 24
		A = 65280
		C = 8
		h = r<<(uint(z)%32) | r&A<<(uint(C)%32) | (i(u(r)>>(uint(C)%32))&A | i(u(r)>>(uint(z)%32)))
		goto b
	}
	if !(4294967291 < u(g)) {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		h = n<<8 | aa | -1024
		goto b
	}
	if !(4294967293 < u(g)) {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		h = n<<16 | ab<<8 | ac | -131072
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	h = ad<<16 | ae<<8 | af | -16777216
	goto b
}
func Fn58795(m *base.Module, l0 int32) int64 {
	a := m.M
	var E, s, b, c, F, G, H, J, K, L, q, t, w, x, N, O i
	var P, Q, R, T, e, y, f, k, d, g, n, U, V, W, X, Y i
	var Z, r, z, A, C, aa, ab, ac, ad, ae, af, h i
	var o, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	var av, D, l j
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if E&64 != 0 {
		goto d
	}
	s = 3
e:
	b = l0 + s
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c == 255 {
		goto f
	}
	if -1 < base.I32_extend8_s(c) {
		e = c
		goto a
	}
	if 191 < u(c) {
		goto g
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	e = c<<8&16128 | F
a:
	return base.I64_extend_i32_u(e)
f:
	y = 1
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	o = base.I64_extend_i32_u(f) & 255
	if 0 <= f {
		k = y
		l = o
		goto c
	}
	if 4294967231 < u(f) {
		goto h
	}
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	k = 2
	l = o<<8&16128 | ag
c:
	d = b + y + k
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = g & 255
	if -1 < g {
		h = n
		goto b
	}
	if 4294967231 < u(g) {
		goto i
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	h = n<<8&16128 | U
b:
	return l<<32 | base.I64_extend_i32_u(h)
d:
	s = 4
	goto e
g:
	if !(223 < u(c)) {
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = G<<8 | c<<16&2031616 | H
		goto a
	}
	if !(239 < u(c)) {
		J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		e = J<<16 | c<<24&251658240 | K<<8 | L
		goto a
	}
	if !(247 < u(c)) {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
		t = 24
		w = 65280
		x = 8
		e = q<<(uint(t)%32) | q&w<<(uint(x)%32) | (i(u(q)>>(uint(x)%32))&w | i(u(q)>>(uint(t)%32)))
		goto a
	}
	if !(251 < u(c)) {
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		e = c<<8 | N | -1024
		goto a
	}
	if c != 254 {
		O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = c<<16 | O<<8 | P | -131072
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	e = Q<<16 | R<<8 | T | -16777216
	goto a
h:
	if !(4294967263 < u(f)) {
		ah = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		k = 3
		l = ah<<8 | o<<16&2031616 | ai
		goto c
	}
	if 4294967279 < u(f) {
		goto j
	}
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	D = aj<<16 | o<<24&251658240 | ak<<8 | al
k:
	k = 4
	l = D
	goto c
j:
	if !(4294967287 < u(f)) {
		am = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		an = j(*B(p.Add(a, v(u(b))+2)))
		ao = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		ap = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
		k = 5
		l = am<<16 | an<<24 | ao<<8 | ap
		goto c
	}
	if !(4294967291 < u(f)) {
		aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		k = 2
		l = o<<8 | aq | 4294966272
		goto c
	}
	if !(4294967293 < u(f)) {
		ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		as = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		k = 3
		l = o<<16 | ar<<8 | as | 4294836224
		goto c
	}
	at = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	D = at<<16 | au<<8 | av | 4278190080
	goto k
i:
	if !(4294967263 < u(g)) {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		h = V<<8 | n<<16&2031616 | W
		goto b
	}
	if !(4294967279 < u(g)) {
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		h = X<<16 | n<<24&251658240 | Y<<8 | Z
		goto b
	}
	if !(4294967287 < u(g)) {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		z = 24
		A = 65280
		C = 8
		h = r<<(uint(z)%32) | r&A<<(uint(C)%32) | (i(u(r)>>(uint(C)%32))&A | i(u(r)>>(uint(z)%32)))
		goto b
	}
	if !(4294967291 < u(g)) {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		h = n<<8 | aa | -1024
		goto b
	}
	if !(4294967293 < u(g)) {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		h = n<<16 | ab<<8 | ac | -131072
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	h = ad<<16 | ae<<8 | af | -16777216
	goto b
}
func Fn58972(m *base.Module, l0 int32) int64 {
	a := m.M
	var E, s, b, c, F, G, H, J, K, L, q, t, w, x, N, O i
	var P, Q, R, T, e, y, f, k, d, g, n, U, V, W, X, Y i
	var Z, r, z, A, C, aa, ab, ac, ad, ae, af, h i
	var o, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	var av, D, l j
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if E&64 != 0 {
		goto d
	}
	s = 3
e:
	b = l0 + s
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c == 255 {
		goto f
	}
	if -1 < base.I32_extend8_s(c) {
		e = c
		goto a
	}
	if 191 < u(c) {
		goto g
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	e = c<<8&16128 | F
a:
	return base.I64_extend_i32_u(e)
f:
	y = 1
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	o = base.I64_extend_i32_u(f) & 255
	if 0 <= f {
		k = y
		l = o
		goto c
	}
	if 4294967231 < u(f) {
		goto h
	}
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	k = 2
	l = o<<8&16128 | ag
c:
	d = b + y + k
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = g & 255
	if -1 < g {
		h = n
		goto b
	}
	if 4294967231 < u(g) {
		goto i
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	h = n<<8&16128 | U
b:
	return l<<32 | base.I64_extend_i32_u(h)
d:
	s = 4
	goto e
g:
	if !(223 < u(c)) {
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = G<<8 | c<<16&2031616 | H
		goto a
	}
	if !(239 < u(c)) {
		J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		e = J<<16 | c<<24&251658240 | K<<8 | L
		goto a
	}
	if !(247 < u(c)) {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
		t = 24
		w = 65280
		x = 8
		e = q<<(uint(t)%32) | q&w<<(uint(x)%32) | (i(u(q)>>(uint(x)%32))&w | i(u(q)>>(uint(t)%32)))
		goto a
	}
	if !(251 < u(c)) {
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		e = c<<8 | N | -1024
		goto a
	}
	if c != 254 {
		O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = c<<16 | O<<8 | P | -131072
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	e = Q<<16 | R<<8 | T | -16777216
	goto a
h:
	if !(4294967263 < u(f)) {
		ah = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		k = 3
		l = ah<<8 | o<<16&2031616 | ai
		goto c
	}
	if 4294967279 < u(f) {
		goto j
	}
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	D = aj<<16 | o<<24&251658240 | ak<<8 | al
k:
	k = 4
	l = D
	goto c
j:
	if !(4294967287 < u(f)) {
		am = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		an = j(*B(p.Add(a, v(u(b))+2)))
		ao = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		ap = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
		k = 5
		l = am<<16 | an<<24 | ao<<8 | ap
		goto c
	}
	if !(4294967291 < u(f)) {
		aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		k = 2
		l = o<<8 | aq | 4294966272
		goto c
	}
	if !(4294967293 < u(f)) {
		ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		as = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		k = 3
		l = o<<16 | ar<<8 | as | 4294836224
		goto c
	}
	at = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	D = at<<16 | au<<8 | av | 4278190080
	goto k
i:
	if !(4294967263 < u(g)) {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		h = V<<8 | n<<16&2031616 | W
		goto b
	}
	if !(4294967279 < u(g)) {
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		h = X<<16 | n<<24&251658240 | Y<<8 | Z
		goto b
	}
	if !(4294967287 < u(g)) {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		z = 24
		A = 65280
		C = 8
		h = r<<(uint(z)%32) | r&A<<(uint(C)%32) | (i(u(r)>>(uint(C)%32))&A | i(u(r)>>(uint(z)%32)))
		goto b
	}
	if !(4294967291 < u(g)) {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		h = n<<8 | aa | -1024
		goto b
	}
	if !(4294967293 < u(g)) {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		h = n<<16 | ab<<8 | ac | -131072
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	h = ad<<16 | ae<<8 | af | -16777216
	goto b
}
func Fn59518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, z, l, S, A, B, g, T, V, W, X, Y, C, D, E i
	var n, o, Z, aa, q, ab, ac, ad, ae, F, af, ag, ah, r, ai, aj i
	var G, ak, al, am, an, ao, ap, aq, ar, d, as, H, s, at, au, av i
	var aw, ax, ay, az, J, aA, K, aB, L, t, w, aC, aD, N, aE, aF i
	var e, aG, x, aH, aI, aJ, O, f, aK, P, aL, aM, aN, h, aO, aP i
	var aQ, aR, Q, y, aS, aT, aU, aV, c i
	var aW, aX j
	R = m.G0
	b = R - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if z != 0 {
		D = z
		goto e
	}
	l = Fn60392(m, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+152)) = 0
j:
	C = 0
	*I(p.Add(a, v(u(l0))+152)) = C
	c = C
b:
	m.G0 = b + 16
	return c
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = E
	o = E<<2 + -4
k:
	if n < 1 {
		goto l
	}
	Z = *I(p.Add(a, v(u(l0))+152))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aa+o)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, q, l1, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		n = n + -1
		o = o + -4
		goto k
	}
	c = q
	goto b
i:
	A = 0
	B = 8
	g = Fn60621(m, l, A, A, B, b+B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+152)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11533292
	X = *I(p.Add(a, v(u(b))+8))
	if X < 1 {
		D = g
		goto e
	}
	Fn60524(m, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto j
	}
a:
	return 0
m:
	V = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
l:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(18525720), 4)))))
	if af == 2 {
		goto f
	}
	ag = Fn60174(m, 18525720)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	r = Fn60392(m, 24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18525708, 4))) = aj
c:
	Fn60173(m, 18526348)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526060, 4))) = 24506
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ax, i(18526372), 4)))))
	Fn8040(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, k[51])) = J
	Fn60175(m, 18525720)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = J
o:
	if 0 < K {
		goto d
	}
	aB = *I(p.Add(a, k[52]))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	t = L
	w = L<<2 + -4
p:
	if t < 1 {
		goto d
	}
	aC = *I(p.Add(a, k[52]))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aD+w)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	e = m.T0[aF].(func(*base.Module, i, i, i) i)(m, N, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		t = t + -1
		w = w + -4
		goto p
	}
	x = *I(p.Add(a, v(u(l0))+152))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if aH == 0 {
		goto q
	}
	Fn60631(m, x, e, b+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = e
	goto b
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if O != 0 {
		y = O
		goto g
	}
	f = Fn60392(m, 8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	*I(p.Add(a, u(f))) = 11254832
	*I(p.Add(a, v(u(l0))+156)) = f
h:
	aM = *I(p.Add(a, v(u(l0))+152))
	Fn60634(m, aM, f, 0, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+156))
	aO = *I(p.Add(a, v(u(b))+8))
	if aO < 1 {
		y = h
		goto g
	}
	if h == 0 {
		goto s
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
s:
	Q = 0
	*I(p.Add(a, v(u(l0))+156)) = Q
	c = Q
	goto b
t:
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18525708, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11533292
	ar = *I(p.Add(a, v(u(b))+12))
	if aq < ar {
		goto c
	}
	d = Fn60392(m, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	*I(p.Add(a, v(u(b))+12)) = 7
	goto c
f:
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18525724, 4)))
	if an < ao {
		goto d
	}
	ap = *I(p.Add(a, v(u(b))+12))
	K = ap
	goto o
n:
	G = Fn60621(m, r, 24505, 0, 8, b+12)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto t
	}
	al = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
u:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = H
	*I(p.Add(a, u(d))) = 11254864
	*I(p.Add(a, base.MemoryEA(m, 0, 18525716, 4))) = d
	s = *I(p.Add(a, k[52]))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if at == H {
		goto v
	}
	Fn60631(m, s, d, b+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
v:
	Fn60630(m, s, d, b+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
q:
	Fn60630(m, x, e, b+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = e
	goto b
g:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	m.T0[aT].(func(*base.Module, i, i))(m, y, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+156))
	c = aV
	goto b
r:
	P = 0
	*I(p.Add(a, v(u(l0))+156)) = P
	aL = *I(p.Add(a, v(u(b))+8))
	if aL < 1 {
		c = P
		goto b
	}
	goto h
	goto h
}
func Fn59887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, A, ac, ad, ae, d, e, af, ag, ah, C, D, ai, aj, ak, al i
	var am, an, c, b, q, r, E, F, ao, G, ap, aq, J, ar, as, at i
	var K, L, au, N, av, aw, s, ax, O, ay, az, P, Q, R, aA, g i
	var aB, S, U, aC, h, aD, V, t, W, l, w, n, f, x, X, o i
	var Y, Z, y, aE, z, aa, aF, aG, aH i
	if 55295 < u(l0) {
		goto f
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = ab<<2 + l0&31
c:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1)), 11302144, 2))))
	if e&8 != 0 {
		goto g
	}
	if u(e) < 128 {
		goto a
	}
	if e&3 == 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, af, l0+base.I32_extend16_s(e)>>7)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	return
f:
	if 65535 < u(l0) {
		goto h
	}
	if u(l0) < 56320 {
		goto i
	}
	A = 0
j:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+i(u(l0)>>4)&268435454)), 11302144, 2))))
	d = ac<<2 + l0&31
	goto c
h:
	if u(l0) <= 1114111 {
		goto k
	}
	d = 3596
	goto c
i:
	A = 640
	goto j
k:
	if !(u(l0) <= 919551) {
		d = 13368
		goto c
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+ad<<1)), 11302144, 2))))
	d = ae<<2 + l0&31
	goto c
a:
	return
g:
	C = i(u(e)>>3) & 8190
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(C)), 11298048, 2))))
	if -1 < D {
		goto l
	}
	if l0 == 304 {
		goto a
	}
	if l0 != 73 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, ai, 105)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		return
	}
b:
	return
e:
	c = C + 11298050
	b = D & 65535
	q = b & 256
	r = 0
m:
	E = i(1) << (uint(r) % 32)
	if E&b == 0 {
		goto n
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(E)+j(i(-1)))&b+i(k[53]))), 0, 1))))
	if q != 0 {
		goto o
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+F<<1)), 0, 2))))
	J = ao
p:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[as].(func(*base.Module, i, i))(m, ar, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
n:
	K = r + 1
	if K != 4 {
		r = K
		goto m
	}
	if b&16 == 0 {
		goto q
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&15)), 11296144, 1))))
	if q != 0 {
		goto r
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+L<<1)), 0, 2))))
	s = au
s:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b&1024 != 0 {
		goto t
	}
	O = s
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, ax, O+l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
q:
	if b&64 == 0 {
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&63)), 11296144, 1))))
	if q != 0 {
		goto v
	}
	Q = c + P<<1
	R = Q + 2
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	g = aA & 15
	if b&128 == 0 {
		n = R
		f = g
		goto d
	}
	if g == 0 {
		n = R
		f = g
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&127)), 11296144, 1))))
	t = c + aB<<1
	W = g
w:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	w = 30
	x = t + l&15<<1 + i(u(l)>>3)&w + i(u(l)>>7)&w + i(u(l)>>11)&w + 2
	X = W
x:
	o = 0
y:
	Y = 1
	Z = o + Y
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+o<<(uint(Y)%32))), 0, 2))))
	if y&64512 == 55296 {
		goto z
	}
	z = Z
	aa = y
A:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, aF, aa)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if z < X {
		o = z
		goto y
	}
	goto a
l:
	if l0 == 305 {
		goto a
	}
	if l0 != 105 {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[am].(func(*base.Module, i, i))(m, al, 73)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	return
o:
	G = c + F<<2
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 2))))
	J = ap<<16 | aq
	goto p
r:
	N = c + L<<2
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 2))))
	s = av<<16 | aw
	goto s
t:
	O = 0 - s
	goto u
d:
	if f == 0 {
		goto a
	}
	x = n
	X = f
	goto x
v:
	S = c + P<<2
	U = S + 4
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 2))))
	h = aC & 15
	if b&128 == 0 {
		n = U
		f = h
		goto d
	}
	if h == 0 {
		n = U
		f = h
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&127)), 11296144, 1))))
	V = 2
	t = c + aD<<(uint(V)%32) + V
	W = h
	goto w
z:
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+Z<<1)), 0, 2))))
	z = o + 2
	aa = y<<10 + aE + -56613888
	goto A
}
func Fn61053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var q, P, j, aq, Q, R, T, U, V, r, e, g, a, t, w, D i
	var d, k, x, K, ar, as, E, W, F, L, X, Y, Z, at, au, y i
	var f, aa, ab, ac, s, av, aw, ax, ay, az, l, ad, ae, af, ag, n i
	var o, ah, ai, aA, G, J, z, A, C, aj, ak, aB, al, am, an, ao i
	var N, aC, ap, aD, O i
	q = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 276, 4)))
	if u(l3) < u(P) {
		goto a
	}
	j = l2 + l3
	aq = *I(p.Add(c, v(u(q))+268))
	Q = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 316, 4)))
	R = l2 + Q
	T = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))))
	U = *I(p.Add(c, v(u(q))+288))
	if U != 0 {
		goto h
	}
	al = q
	am = l1
	an = R
	ao = T
	N = 1
i:
	if am != l1+aq {
		goto a
	}
	aC = *I(p.Add(c, base.MemoryEA(m, v(u(al)), 500, 4)))
	if an+base.B2i32(aC != 0) != j {
		goto a
	}
	if N == 1 {
		O = l3
		goto f
	}
	ap = 0
	if ao&(ap-N) == ap {
		O = l3
		goto f
	}
a:
	aD = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(aD+496)), 0, 4))) = 127
	O = -1
f:
	return O
h:
	V = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 424, 4)))
	r = l2
	e = l1
	g = P - Q
	a = R
	t = T
	w = 1
	D = V
j:
	d = i(*H(p.Add(c, base.MemoryEA(m, v(u(D+2)), 0, 2))))
	k = i(*H(p.Add(c, base.MemoryEA(m, v(u(D)), 0, 2))))
	switch k + -8 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if k != 0 {
		goto m
	}
l:
	if u(j-a) < u(g) {
		goto a
	}
	if d == 0 {
		goto n
	}
	base.MemoryCopy(m, e, a, d)
n:
	G = r
	J = g - d
	z = a + d
	A = t
	C = w
d:
	aj = e + d
	ak = D + 32
	if u(ak) < u(V+U<<5) {
		r = G
		e = aj
		g = J
		a = z
		t = A
		w = C
		D = ak
		goto j
	}
	aB = *I(p.Add(c, u(l0)))
	al = aB
	am = aj
	an = z
	ao = A
	N = C
	goto i
m:
	if w&t == 0 {
		goto o
	}
	if 1 < u((k+-3)&65535) {
		goto p
	}
	if d == 0 {
		n = g
		o = a
		goto b
	}
	base.MemoryFill(m, e, i(0), d)
	n = g
	o = a
b:
	ah = w << 1
	if u(ah) < 256 {
		G = r
		J = n
		z = o
		A = t
		C = ah
		goto d
	}
	ai = 1
	aA = i(*B(p.Add(c, base.MemoryEA(m, v(u(r)), 1, 1))))
	G = r + ai
	J = n
	z = o
	A = aA
	C = ai
	goto d
k:
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	K = d + -1
	if 255 < u(K) {
		goto q
	}
	if u(K) < u(x) {
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(x)
	F = x
	L = a + 1
r:
	X = L + F
	if u(j) < u(X) {
		goto a
	}
	if F == 0 {
		goto s
	}
	if u(K) < 256 {
		goto t
	}
	Y = 2
u:
	base.MemoryCopy(m, e+Y, L, F)
s:
	G = r
	J = g + -1
	z = X
	A = t
	C = w
	goto d
q:
	if x == 255 {
		goto v
	}
	E = x
	W = a + 1
w:
	if u(d+-2) < u(E) {
		goto a
	}
	*H(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 2))) = h(E)
	F = E
	L = W
	goto r
v:
	ar = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	as = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 1))))
	E = ar<<8 | as
	W = a + 3
	goto w
t:
	Y = 1
	goto u
o:
	if k != 4 {
		goto x
	}
	s = d + -8
	switch d + -9 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		l = 0
	}
c:
	ad = j - a
	if u(ad) < u(s) {
		goto a
	}
	ae = ad - s
	if u(ae) < u(l) {
		goto a
	}
	if u(ae-l) < u(g) {
		goto a
	}
	if s == 0 {
		goto C
	}
	base.MemoryCopy(m, e, a, s)
C:
	af = a + s
	*I(p.Add(c, base.MemoryEA(m, v(u(e+s)), 0, 4))) = af
	n = g
	o = af + l
	goto b
p:
	if 2 < u(k) {
		n = g
		o = a
		goto b
	}
	if u(d) < 256 {
		goto g
	}
	Z = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < Z {
		goto g
	}
	if u(j) <= u(a+1) {
		goto a
	}
	at = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	y = a + 2
	f = at<<7 | Z&127
D:
	if u(d) <= u(f) {
		goto a
	}
	aa = g + -1
	if u(j-y) < u(f+aa) {
		goto a
	}
	if k != 1 {
		goto E
	}
	if f == 0 {
		goto F
	}
	base.MemoryCopy(m, e, y, f)
F:
	ab = d - f
	if ab == 0 {
		goto e
	}
	base.MemoryFill(m, e+f, i(32), ab)
e:
	n = aa
	o = y + f
	goto b
g:
	if a == j {
		goto a
	}
	au = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	y = a + 1
	f = au
	goto D
E:
	ac = d - f
	if ac == 0 {
		goto G
	}
	base.MemoryFill(m, e, i(32), ac)
G:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, e+d-f, y, f)
	goto e
x:
	ag = g - base.B2i32(u(k) < 3)
	if u(j-a) < u(ag+d) {
		goto a
	}
	if d == 0 {
		goto H
	}
	base.MemoryCopy(m, e, a, d)
H:
	n = ag
	o = a + d
	goto b
B:
	az = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	l = az
	goto c
A:
	ax = i(*H(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 2))))
	ay = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 1))))
	l = ax | ay<<16
	goto c
z:
	aw = i(*H(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 2))))
	l = aw
	goto c
y:
	av = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	l = av
	goto c
}
func Fn61145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var q u
	a := m.M
	var b, ae, af, ag, ah, G, H, K, r, ai, aj, ak, al, am, L, an i
	var ao, ap, aq, ar, g, as, h, N, at, au, av, aw, ax, ay, s, O i
	var az, aA, aB, P, aC, aD, aE, aF, aG, aH, aI, d, k, Q, aJ, aK i
	var t, aL, R, aM, S, aN, aO, l, e, aP, T, w, V, x, aQ, aR i
	var aS, W, aT, y, aU, aV, aW, aX, X, aY, c, Y, aZ, z, a0, a1 i
	var a2, a3, a4, Z, a5, a6, A, C, a7, n, f, a8, aa, D, ab, E i
	var a9, ba, ac, bb, bc, o, bd, be, bf, bg, bh, bi, bj, F, bk, ad i
	var bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx j
	_, _, _ = ap, aR, ba
	b = Fn61150(m, l0, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if !(-1 < b) {
		af = m.G1
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+496)), 0, 4)))
		return ag
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	if bm == -1 {
		goto j
	}
	K = 0
	r = 8
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if ai != 2 {
		goto e
	}
	aj = Fn61077(m, l0, 0, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+496)), 0, 4)))
	return am
a:
	return 0
j:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 1))))
	G = i(u(ah&32) >> 5)
	if G != 0 {
		goto l
	}
	H = 8
m:
	K = G
	r = H
	goto k
l:
	H = 0
	goto m
e:
	L = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 602, 1))))
	if an == 1 {
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 732, 4)))
		ap = Fn9559(m, ao+b*36, 0)
		a = m.M
	}
	aq = Fn61071(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 412, 4)))
	h = as + b*68
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))))
	if K == 0 {
		goto n
	}
	if N&255 != 2 {
		goto o
	}
	at = *I(p.Add(a, v(u(l0))+308))
	au = Fn61205(m, l0, b, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = au
p:
	if s != 0 {
		goto q
	}
	O = 16
r:
	d = s
	k = O
c:
	if d != 0 {
		c = d
		goto b
	}
s:
	Q = *I(p.Add(a, u(l0)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 602, 1))))
	if aJ != 1 {
		goto t
	}
	bq = *J(p.Add(a, v(u(l0))+224))
	aK = *I(p.Add(a, v(u(l0))+4))
	br = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 40, 8)))
	if v(br) <= v(bq) {
		y = Q
		goto f
	}
t:
	t = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if aL == t {
		c = t
		goto b
	}
	R = Fn61066(m, l0, b, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if R == 0 {
		goto u
	}
	if R != 2 {
		c = t
		goto b
	}
	S = *I(p.Add(a, u(l0)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 602, 1))))
	if aN != 1 {
		goto d
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 732, 4)))
	l = aO + b*36
v:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	T = 0
	w = e & 2147483647
	if w == 1 {
		goto w
	}
	V = e + -1
x:
	if w == 2147483647 {
		goto y
	}
	x = V
z:
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(e), base.Ui32(x)))
	if e != aQ {
		goto v
	}
	if x != 0 {
		goto d
	}
	if aP != 0 {
		goto A
	}
	if -1 < e {
		goto d
	}
A:
	aR = Fn9368(m, l, w)
	a = m.M
d:
	*J(p.Add(a, v(u(l0))+224)) = -1
	aS = m.G1
	W = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+496)), 0, 4))) = W
	return W
n:
	if N&255 != 2 {
		goto B
	}
	az = *I(p.Add(a, v(u(l0))+308))
	aA = Fn61207(m, l0, b, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	k = 16
	goto c
o:
	aw = *I(p.Add(a, v(u(g))+124))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(aw+b<<3)), 0, 8)))
	ax = Fn61168(m, l0, h, bn)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = ax
	goto p
q:
	O = 48
	goto r
B:
	P = *I(p.Add(a, v(u(l0))+168))
	if aq != 0 {
		goto C
	}
	aC = *I(p.Add(a, v(u(l0))+308))
	aD = *I(p.Add(a, v(u(g))+124))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(aD+b<<3)), 0, 8)))
	aE = Fn61167(m, l0, h, P, aC, r, bo)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
	k = 16
	goto c
C:
	aG = *I(p.Add(a, v(u(g))+124))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(aG+b<<3)), 0, 8)))
	aH = Fn61151(m, l0, h, P, 2224, r, bp)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
	k = 16
	goto c
b:
	Y = *I(p.Add(a, u(l0)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 602, 1))))
	if aZ != 1 {
		ac = c
		goto D
	}
	if c != 0 {
		A = c
		C = Y
		goto g
	}
E:
	z = *I(p.Add(a, u(l0)))
	bt = *J(p.Add(a, v(u(l0))+224))
	a0 = *I(p.Add(a, v(u(l0))+4))
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 40, 8)))
	if v(bu) <= v(bt) {
		goto F
	}
	A = 0
	C = z
g:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 732, 4)))
	n = a7 + b*36
G:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aa = 0
	D = f & 2147483647
	if D == 1 {
		goto H
	}
	ab = f + -1
I:
	if D == 2147483647 {
		goto J
	}
	E = ab
K:
	a9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(f), base.Ui32(E)))
	if f != a9 {
		goto G
	}
	if E != 0 {
		goto h
	}
	if a8 != 0 {
		goto L
	}
	if -1 < f {
		goto h
	}
L:
	ba = Fn9368(m, n, D)
	a = m.M
h:
	ac = A
D:
	bb = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = bb&1025 | k
	if ac == 0 {
		goto M
	}
	bc = m.G1
	o = bc + 496
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bd != 120 {
		F = o
		goto i
	}
	*I(p.Add(a, u(o))) = 137
	F = o
i:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ad = bk
N:
	return ad
O:
	c = X
	goto b
f:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 412, 4)))
	aV = *I(p.Add(a, v(u(l0))+168))
	aW = *I(p.Add(a, v(u(l0))+308))
	aX = *I(p.Add(a, v(u(y))+124))
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(aX+b<<3)), 0, 8)))
	X = Fn61167(m, l0, aU+b*68, aV, aW, 8, bs)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if X == 0 {
		goto s
	}
	goto O
u:
	aT = *I(p.Add(a, u(l0)))
	y = aT
	goto f
w:
	V = T
	goto x
y:
	x = T
	goto z
P:
	a6 = *I(p.Add(a, u(l0)))
	A = Z
	C = a6
	goto g
F:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 412, 4)))
	a2 = *I(p.Add(a, v(u(l0))+168))
	a3 = *I(p.Add(a, v(u(l0))+308))
	a4 = *I(p.Add(a, v(u(z))+124))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(a4+b<<3)), 0, 8)))
	Z = Fn61167(m, l0, a1+b*68, a2, a3, 8, bv)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if Z == 0 {
		goto E
	}
	goto P
H:
	ab = aa
	goto I
J:
	E = aa
	goto K
Q:
	bl = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = bl | 2
	return 0
M:
	if l1 != 0 {
		goto R
	}
	bw = *J(p.Add(a, v(u(l0))+224))
	if bw != -1 {
		ad = 0
		goto N
	}
	be = m.G1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+496)), 0, 4)))
	return bf
R:
	bx = *J(p.Add(a, v(u(l0))+224))
	bg = *I(p.Add(a, v(u(l0))+204))
	bh = m.T0[bg].(func(*base.Module, i, j, i) i)(m, l0, bx, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto Q
	}
	bj = m.G1
	F = bj + 496
	goto i
}
func Fn64667(m *base.Module, l0 int32, l1 int32) int32 {
	var aq u
	a := m.M
	var ar, as, d, F, at, au, av, G, aw, e, ax, ay, c, q, H, az i
	var K, L, aA, aB, aC, aD, t, N, O, P, aE, Q, w, R, aF, h i
	var S, T, V, aG, aH, W, g, X, aI, aJ, Y, Z, aK, aL, aM, aN i
	var f, x, y, aa, aO, aP, ab, ac, z, ad, aQ, l, ae, af, r, aR i
	var n, aS, aT, aU, aV, A, ag, ah, aW, aX, aY, aZ, ai, aj, o, a0 i
	var ak, C, al, D, a1, a2, s i
	var am, a3, a4, a5, an, E, ao, ap j
	_, _, _, _, _, _, _, _ = aw, ay, aA, aG, aH, aK, aS, a2
	ar = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	F = -20
	at = *I(p.Add(a, base.MemoryEA(m, 0, 23987936, 4)))
	if at == ar {
		s = F
		goto a
	}
	au = 0
	av = *I(p.Add(a, k[54]))
	if av == au {
		s = F
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if G != 0 {
		goto f
	}
	s = -30
a:
	m.G0 = d + 16
	return s
f:
	aw = Fn9563(m, 23987892, 0)
	a = m.M
	e = G&-8 + 64
	ax = *I(p.Add(a, k[55]))
	if u(e) <= u(ax) {
		goto g
	}
	*I(p.Add(a, k[55])) = e
g:
	if 5242879 < u(e) {
		ai = -31
		goto h
	}
	ay = 0
	c = *I(p.Add(a, k[54]))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 23987940, 4)))
	if u(c+e) <= u(q) {
		g = c
		goto i
	}
	H = *I(p.Add(a, k[56]))
	if u(H) < u(c) {
		goto j
	}
	az = 0
	K = *I(p.Add(a, k[57]))
	if K == c {
		goto k
	}
	L = K
l:
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 23987944, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 23987952, 4)))
	t = H
	N = aB
	O = aC
	P = aD
m:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	Q = aE & -8
	w = t + Q
	R = w + 64
	if R == c {
		h = 0
		goto c
	}
	if u(q) < u(w+120) {
		goto n
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w+112)), 0, 4)))
	if aF != 0 {
		h = R
		goto c
	}
n:
	h = L
c:
	S = N - Q + -64
	T = P + 1
	V = O + -1
	if u(c) <= u(h) {
		t = h
		N = S
		O = V
		P = T
		goto m
	}
	aG = 0
	*I(p.Add(a, k[58])) = V
	*I(p.Add(a, k[59])) = S
	*I(p.Add(a, k[60])) = T
	*I(p.Add(a, k[56])) = h
j:
	if u(q) < u(c+56) {
		goto o
	}
	base.MemoryFill(m, c, i(0), i(56))
o:
	aH = 0
	W = *I(p.Add(a, k[57]))
	*I(p.Add(a, k[54])) = W
	g = W
i:
	X = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if X != 0 {
		goto p
	}
	aI = *I(p.Add(a, k[56]))
	r = aI
b:
	if r != 0 {
		goto q
	}
	*I(p.Add(a, k[56])) = g
q:
	am = *J(p.Add(a, u(l0)))
	if am != 0 {
		E = am
		goto r
	}
	aR = m.G0
	n = aR - 16
	m.G0 = n
	if d == 0 {
		goto s
	}
	aS = Fn9092(m, 0, n)
	a = m.M
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = a3
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aU = base.I32_div_s(aT, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_extend_i32_s(aU)
s:
	m.G0 = n + 16
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	an = a4*1000000 + a5
	*J(p.Add(a, u(l0))) = an
	E = an
r:
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 23987960, 8)))
	if v(ao) < v(E) {
		goto t
	}
	ap = ao + 1
	*J(p.Add(a, k[61])) = ap
	*J(p.Add(a, u(l0))) = ap
u:
	aV = 0
	A = *I(p.Add(a, k[54]))
	base.MemoryCopy(m, A, l0, i(56))
	ag = A + 56
	ah = *I(p.Add(a, v(u(l0))+48))
	if ah == 0 {
		goto v
	}
	base.MemoryCopy(m, ag, l1, ah)
v:
	aW = *I(p.Add(a, v(u(l0))+48))
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+aW)), 0, 1))) = b(aX)
	*I(p.Add(a, k[54])) = A + e
	aY = *I(p.Add(a, k[58]))
	*I(p.Add(a, k[58])) = aY + 1
	aZ = *I(p.Add(a, k[59]))
	*I(p.Add(a, k[59])) = aZ + e
	ai = aV
h:
	aj = 23987892
w:
	aq++
	if aq&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, 23987892, 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, 23987892, 4, 4)))
	ak = 0
	C = o & 2147483647
	if C == 1 {
		goto x
	}
	al = o + -1
y:
	if C == 2147483647 {
		goto z
	}
	D = al
A:
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aj, i(0), 4))), base.Ui32(o), base.Ui32(D)))
	if o != a1 {
		goto w
	}
	if D != 0 {
		goto d
	}
	if a0 != 0 {
		goto B
	}
	if -1 < o {
		goto d
	}
B:
	a2 = Fn9368(m, aj, C)
	a = m.M
d:
	s = ai
	goto a
k:
	L = az
	goto l
p:
	aJ = 0
	Y = *I(p.Add(a, k[57]))
	if Y == g {
		goto C
	}
	Z = Y
D:
	aK = 0
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 23987952, 4)))
	aM = *I(p.Add(a, k[56]))
	aN = *I(p.Add(a, k[59]))
	f = aM
	x = X + -1
	y = aL + 1
	aa = aN
E:
	if u(f) < u(g) {
		r = f
		goto b
	}
	if u(g+e) <= u(f) {
		r = f
		goto b
	}
	aO = 0
	*I(p.Add(a, k[58])) = x
	*I(p.Add(a, k[60])) = y
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	ab = aP & -8
	ac = aa - ab + -64
	*I(p.Add(a, k[59])) = ac
	z = f + ab
	ad = z + 64
	if ad == g {
		l = aO
		goto e
	}
	if u(q) < u(z+120) {
		goto F
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 4)))
	if aQ != 0 {
		l = ad
		goto e
	}
F:
	l = Z
e:
	*I(p.Add(a, k[56])) = l
	ae = -1
	af = x + ae
	if af != ae {
		f = l
		x = af
		y = y + 1
		aa = ac
		goto E
	}
	r = l
	goto b
C:
	Z = aJ
	goto D
t:
	*J(p.Add(a, k[61])) = E
	goto u
x:
	al = ak
	goto y
z:
	D = ak
	goto A
}
func Fn65806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var al, b, am, an, ao, R, ap, r, S, V, g, s, t, w, W, x i
	var aW, aq, X, ar, k, y, aX, as, at, l, Y, z, au, av, aw, ax i
	var ay, Z, A, e, B, az, C, aY, aZ, a0, c, f, aA, D, aa, a1 i
	var a2, E, F, ab, aB, G, a3, aC, aD, J, n, aE, ac, o, aF, ad i
	var ae, af, q, aG, K, a4, aH, ag, aI, aJ, a5, a6, L, ah, aK, aL i
	var aM, a7, ai, aN, N, aO, aj, a8, a9, aP, ba, O i
	var bb, d, aQ, P, bc, ak, aR, bd, Q, aS, be, aT, aU, aV j
	_, _ = aX, a4
	al = -1
	if l1 != 0 {
		goto g
	}
	b = 11
h:
	if u(b) < 5 {
		O = al
		goto b
	}
	if u(b) <= 12 {
		goto i
	}
	return -44
b:
	return O
g:
	b = l1
	goto h
i:
	am = 32 - base.I32_clz(l3)
	an = 33 - base.I32_clz(l4)
	if u(am) < u(an) {
		goto j
	}
	ao = an
k:
	if u(b) < u(ao) {
		O = al
		goto b
	}
	if l5 != 0 {
		goto l
	}
	R = 1
m:
	ap = i(u(l3) >> (uint(b) % 32))
	bb = base.I64_div_u_s(j(4611686018427387904), base.I64_extend_i32_u(l3))
	d = base.I64_extend_i32_u(62 - b)
	r = 0
	S = i(1) << (uint(b) % 32)
	V = l2
	g = l0
	s = S
	t = r
	w = r
	W = r
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if x == l3 {
		O = r
		goto b
	}
	if x != 0 {
		goto o
	}
	aW = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(aW)
	l = s
	Y = t
	z = w
c:
	au = W + 1
	if u(au) <= u(l4) {
		V = V + 4
		g = g + 2
		s = l
		t = Y
		w = z
		W = au
		goto n
	}
	av = 1
	aw = l0 + z<<(uint(av)%32)
	ax = i(*T(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	if 0-l < ax>>(uint(av)%32) {
		goto p
	}
	ay = i(u(l3*3) >> (uint(b+1) % 32))
	Z = l2
	A = l3
	e = l0
	B = 0
	az = -1
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if C != 0 {
		goto r
	}
	aY = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(aY)
	c = A
	f = B
d:
	aA = az + 1
	if l4 != aA {
		Z = Z + 4
		A = c
		e = e + 2
		B = f
		az = aA
		goto q
	}
	D = S - f
	if D == 0 {
		goto a
	}
	aa = l4 + 1
	a1 = base.I32_div_u_s(c, D)
	if u(a1) <= u(ay) {
		ac = c
		o = D
		aF = f
		goto s
	}
	a2 = base.I32_div_u_s(c*3, D<<1)
	E = l0
	F = c
	ab = l2
	aB = aa
	G = f
t:
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if a3 != 65534 {
		J = F
		n = G
		goto e
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if u(a2) < u(aC) {
		J = F
		n = G
		goto e
	}
	aD = 1
	*H(p.Add(a, u(E))) = h(aD)
	J = F - aC
	n = G + aD
e:
	aE = aB + -1
	if aE != 0 {
		E = E + 2
		F = J
		ab = ab + 4
		aB = aE
		G = n
		goto t
	}
	ac = J
	o = S - n
	aF = n
s:
	if aF != aa {
		goto u
	}
	ad = 0
	ae = ad
	af = l2
	q = ad
	aG = ad
v:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a4 = base.B2i32(u(q) < u(K))
	if u(q) < u(K) {
		goto w
	}
	aH = q
x:
	if u(q) < u(K) {
		goto y
	}
	ag = aG
z:
	aI = ae + 1
	if aa != aI {
		ae = aI
		af = af + 4
		q = aH
		aG = ag
		goto v
	}
	aJ = l0 + ag<<1
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 2))))
	a6 = a5 + o
	*H(p.Add(a, u(aJ))) = h(a6)
a:
	O = b
	goto b
j:
	ao = am
	goto k
l:
	R = -1
	goto m
o:
	if !(u(ap) < u(x)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(R)
		l = s + -1
		Y = t
		z = w
		goto c
	}
	aQ = bb * base.I64_extend_i32_u(x)
	P = j(v(aQ) >> (uint(d) % 64))
	if v(P) <= 7 {
		goto A
	}
	X = base.I32_wrap_i64(P)
B:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(X)
	ar = 65535
	k = X & ar
	y = t & ar
	aX = base.B2i32(u(y) < u(k))
	if u(y) < u(k) {
		goto C
	}
	as = y
D:
	if u(y) < u(k) {
		goto E
	}
	at = w
F:
	l = s - k
	Y = as
	z = at
	goto c
A:
	aq = base.I32_wrap_i64(P)
	bc = j(*U(p.Add(a, base.MemoryEA(m, v(u(aq<<2)), 14726016, 4))))
	X = base.B2i32(v(bc<<(uint(d+-20)%64)) < v(aQ-P<<(uint(d)%64))) + aq
	goto B
C:
	as = k
	goto D
E:
	at = W
	goto F
p:
	ba = ax + l
	*H(p.Add(a, u(aw))) = h(ba)
	goto a
r:
	if u(ap) < u(C) {
		goto G
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(R)
H:
	c = A - C
	f = B + 1
	goto d
G:
	if !(u(ay) < u(C)) {
		aZ = 1
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(aZ)
		goto H
	}
	a0 = 65534
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(a0)
	c = A
	f = B
	goto d
u:
	if ac != 0 {
		goto I
	}
	if o == 0 {
		goto a
	}
	L = 0
	ah = o
J:
	aK = 1
	aL = l0 + L<<(uint(aK)%32)
	aM = i(*T(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	if aM < aK {
		ai = ah
		goto K
	}
	a7 = aM + 1
	*H(p.Add(a, u(aL))) = h(a7)
	ai = ah + -1
K:
	if L == l4 {
		goto L
	}
	aN = L + 1
M:
	if ai != 0 {
		L = aN
		ah = ai
		goto J
	}
	goto a
w:
	aH = K
	goto x
y:
	ag = ae
	goto z
I:
	ak = -1
	aR = ak<<(uint(d+ak)%64) ^ ak
	bd = base.I64_div_u_s(base.I64_extend_i32_u(o)<<(uint(d)%64)+aR, base.I64_extend_i32_u(ac))
	N = l0
	aO = 0
	aj = l2
	Q = aR
N:
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if a8 != 65534 {
		aV = Q
		goto f
	}
	aS = j(v(Q) >> (uint(d) % 64))
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	aT = bd*be + Q
	aU = j(v(aT) >> (uint(d) % 64))
	if aS != aU {
		goto O
	}
	return -1
L:
	aN = 0
	goto M
f:
	aP = aO + 1
	if u(aP) <= u(l4) {
		N = N + 2
		aO = aP
		aj = aj + 4
		Q = aV
		goto N
	}
	goto a
O:
	a9 = base.I32_wrap_i64(aU) - base.I32_wrap_i64(aS)
	*H(p.Add(a, u(N))) = h(a9)
	aV = aT
	goto f
}
