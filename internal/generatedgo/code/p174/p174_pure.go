package p174

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p173"
	"sync/atomic"
	p "unsafe"
)

func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, aq, ar, s, as, at, au, av, aw, N, ax, O, ay, az, aA, aB i
	var P, aC, Q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, R i
	var aP, aQ, S, aR, T, V, aS, W, b, c, X, Y, Z, t, w, aa i
	var x, y, z, A, k, d, aT, ab, ac, l, ad, ae, B, C, n, af i
	var aU, e, f, ag, ah, ai, D, E, aj, F, G, H, J, o, g, aV i
	var ak, al, q, am, an, K, L, r, ao, aW, aX, aY, aZ, a0, j, a1 i
	var ap i
	if l1 != 92 {
		goto l
	}
	if l2 != 1 {
		goto l
	}
	h = 0
	aq = Fn509(m, l0, h, h, h, h, h, h, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto g
	}
	return aq
l:
	if l0 != 0 {
		goto r
	}
	switch l1 + -98 {
	case 0, 4:
		goto s
	default:
		j = 0
	}
f:
	return j
g:
	return 0
t:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	ap = a1 & (l2 ^ -1)
	*I(p.Add(a, v(u(l0))+200)) = ap
	return ap
e:
	return 0
r:
	switch l1 + -16 {
	case 0:
		goto u
	case 1, 2, 3, 16, 18, 19, 20, 21, 22, 23, 30, 31, 32, 33:
		goto m
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	case 17:
		goto H
	case 24:
		goto I
	case 25:
		goto J
	case 26:
		goto K
	case 27:
		goto L
	case 28:
		goto M
	case 29:
		goto N
	case 34:
		goto O
	case 35:
		goto P
	case 36:
		goto Q
	default:
	}
	switch l1 + -123 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4, 5, 6:
		goto m
	case 7:
		goto V
	case 8:
		goto W
	default:
	}
	switch l1 + -99 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	if l1 == 78 {
		goto t
	}
m:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 88, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto g
	}
	j = aZ
	goto f
s:
	s = 0
	as = Fn548(m, s, s, l3, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	return as
W:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	return aW
S:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	f = 0
	ag = 256
	ah = -256
	ai = 65024
	D = base.B2i32(l2 == ag) | base.B2i32(l2&ah == ai)
	E = base.B2i32(e == ag) | base.B2i32(e&ah == ai)
	if l2 == f {
		goto n
	}
	if E == 0 {
		goto n
	}
	if D == 0 {
		g = f
		goto a
	}
n:
	aj = 1
	if E|(base.B2i32(e == 0)|(D^aj)) != aj {
		g = f
		goto a
	}
	if E|D != 1 {
		goto Z
	}
	if e != 0 {
		goto aa
	}
	F = 65279
ab:
	if F == 65279 {
		goto ac
	}
	G = F
ad:
	if G == 256 {
		goto ae
	}
	H = G
af:
	if 65279 < H {
		goto b
	}
	if l2 != 0 {
		goto ag
	}
	J = 65277
ah:
	if J == 65277 {
		goto ai
	}
	o = J
aj:
	if o == 256 {
		g = f
		goto a
	}
	if 65278 < o {
		g = f
		goto a
	}
	if o < 65277 {
		goto b
	}
	if 65278 <= H {
		goto b
	}
	g = f
a:
	if g == 0 {
		goto e
	}
	aV = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if l2 != 0 {
		goto ak
	}
	L = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 4))) = L
	r = 1
h:
	ao = r
al:
	return base.B2i32(ao != 0)
V:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	return aU
R:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	c = 0
	X = 256
	Y = -256
	Z = 65024
	t = base.B2i32(b == X) | base.B2i32(b&Y == Z)
	w = base.B2i32(l2 == X) | base.B2i32(l2&Y == Z)
	if b == c {
		goto p
	}
	if w == 0 {
		goto p
	}
	if t == 0 {
		d = c
		goto c
	}
p:
	aa = 1
	if w|(base.B2i32(l2 == 0)|(t^aa)) != aa {
		d = c
		goto c
	}
	if w|t != 1 {
		goto am
	}
	if l2 != 0 {
		goto an
	}
	x = 65279
ao:
	if x == 65279 {
		goto ap
	}
	y = x
aq:
	if y == 256 {
		goto ar
	}
	z = y
as:
	if 65279 < z {
		goto d
	}
	if b != 0 {
		goto at
	}
	A = 65277
au:
	if A == 65277 {
		goto av
	}
	k = A
aw:
	if k == 256 {
		d = c
		goto c
	}
	if 65278 < k {
		d = c
		goto c
	}
	if k < 65277 {
		goto d
	}
	if 65278 <= z {
		goto d
	}
	d = c
c:
	if d == 0 {
		goto e
	}
	aT = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if l2 != 0 {
		goto ax
	}
	C = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 4))) = C
	n = 1
i:
	af = n
ay:
	return base.B2i32(af != 0)
Y:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	W = aS & (l2 ^ -1)
	*I(p.Add(a, v(u(V))+16)) = W
	return W
X:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	T = aR | l2
	*I(p.Add(a, v(u(S))+16)) = T
	return T
U:
	if u(l2+-33) < 4294967264 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = l2
	return 1
T:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if u(aQ) <= u(l2+-1) {
		goto e
	}
	*I(p.Add(a, v(u(l0))+292)) = l2
	return 1
Q:
	if u(l2+-16385) < 4294951423 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = l2
	aP = *I(p.Add(a, v(u(l0))+292))
	if u(aP) <= u(l2) {
		j = 1
		goto f
	}
	*I(p.Add(a, v(u(l0))+292)) = l2
	return 1
H:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	R = aO | l2
	*I(p.Add(a, v(u(l0))+200)) = R
	return R
G:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(100), 4)))))
	return aN
F:
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4)))))
	return aM
E:
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(92), 4)))))
	return aL
D:
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(108), 4)))))
	return aK
C:
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(104), 4)))))
	return aJ
B:
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(84), 4)))))
	return aI
A:
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4)))))
	return aH
z:
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	return aG
y:
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	return aF
x:
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4)))))
	return aE
w:
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	return aD
v:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if P != 0 {
		goto az
	}
	Q = 0
aA:
	return Q
N:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	return aB
M:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = l2
	return aA
L:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	return az
K:
	O = 0
	if l2 < O {
		j = O
		goto f
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = l2
	return ay
P:
	N = 0
	if l2 < N {
		j = N
		goto f
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	*I(p.Add(a, v(u(l0))+212)) = l2
	return ax
O:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	return aw
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = l3
	return 1
J:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	*I(p.Add(a, v(u(l0))+224)) = l2
	return av
I:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	return au
az:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	Q = aC
	goto aA
d:
	d = 1
	goto c
am:
	if l2 == 0 {
		goto d
	}
	if 767 < l2 {
		goto d
	}
	if base.B2i32(b == 0)|base.B2i32(767 < b) != 0 {
		d = c
		goto c
	}
	goto d
an:
	x = l2
	goto ao
ap:
	y = 65277
	goto aq
ar:
	z = 65280
	goto as
at:
	A = b
	goto au
av:
	k = 65279
	goto aw
ax:
	ac = l2 + -768
	l = 1
	if l2 == 256 {
		B = l
		goto j
	}
	ad = l2 + -65277
	ae = base.B2i32(u(ad) < 3)
	if u(ac) < 5 {
		B = ae
		goto j
	}
	if u(ad) <= 2 {
		B = ae
		goto j
	}
	af = 0
	goto ay
j:
	if ab == 131071 {
		goto aB
	}
	if ab != 65536 {
		n = l
		goto i
	}
	if u(ac) < 5 {
		C = l2
		goto q
	}
	n = l
	goto i
aB:
	if B == 0 {
		n = l
		goto i
	}
	C = l2
	goto q
b:
	g = 1
	goto a
Z:
	if e == 0 {
		goto b
	}
	if 767 < e {
		goto b
	}
	if base.B2i32(l2 == 0)|base.B2i32(767 < l2) != 0 {
		g = f
		goto a
	}
	goto b
aa:
	F = e
	goto ab
ac:
	G = 65277
	goto ad
ae:
	H = 65280
	goto af
ag:
	J = l2
	goto ah
ai:
	o = 65279
	goto aj
ak:
	al = l2 + -768
	q = 1
	if l2 == 256 {
		K = q
		goto k
	}
	am = l2 + -65277
	an = base.B2i32(u(am) < 3)
	if u(al) < 5 {
		K = an
		goto k
	}
	if u(am) <= 2 {
		K = an
		goto k
	}
	ao = 0
	goto al
k:
	if ak == 131071 {
		goto aC
	}
	if ak != 65536 {
		r = q
		goto h
	}
	if u(al) < 5 {
		L = l2
		goto o
	}
	r = q
	goto h
aC:
	if K == 0 {
		r = q
		goto h
	}
	L = l2
	goto o
}
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, d, o, A, C, h, D, E, j, F, b, G, H, J, k, K i
	var L, l, N, e, O, f, P, n, q, Q, g, R, S, T, U, V i
	var W, X, Y, Z, r, aa, ab, ac, s, ad, ae, t, af, ag, ah, w i
	var ai, aj, x, ak, al, am, an, y, ao, ap, aq, c i
	z = m.G0
	d = z - 16
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l5 == 0 {
		goto g
	}
	Fn2573(m, 531362, 7210, 62954)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 47, 183, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = h
b:
	m.G0 = d + 16
	return c
f:
	if l4 != 0 {
		goto h
	}
	b = 2
i:
	G = base.I32_rem_u_s(o, b)
	if G == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l5 == 0 {
		goto k
	}
	Fn2573(m, 531362, 7219, 62954)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 50, 151, k, k)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = k
		goto b
	}
a:
	return 0
g:
	Fn2573(m, 531362, 7212, 62954)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 20, 183, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = j
	goto b
j:
	e = Fn4780(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = Fn4780(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
d:
	n = *I(p.Add(a, v(u(l1))+4))
	if u(n) < u(b) {
		goto l
	}
	q = *I(p.Add(a, u(l1)))
	if b == 0 {
		goto m
	}
	base.MemoryCopy(m, d+13, q, b)
m:
	*I(p.Add(a, v(u(l1))+4)) = n - b
	*I(p.Add(a, u(l1))) = q + b
	if l4 == 0 {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 1))))
	if Q&255 != 0 {
		goto d
	}
n:
	g = Fn248(m, l0, d+13+base.B2i32(l4 != 0), 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if S == 0 {
		goto o
	}
	T = Fn4792(m, e, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	V = *I(p.Add(a, u(g)))
	if V != 0 {
		goto d
	}
o:
	W = Fn4792(m, f, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
p:
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l5 == 0 {
		goto q
	}
	Fn2573(m, 531362, 7249, 62954)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, 524303, r, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	Fn4778(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn4778(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = 0
	goto b
h:
	b = 3
	goto i
k:
	Fn2573(m, 531362, 7221, 62954)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 20, 151, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = l
	goto b
r:
	Fn2573(m, 531362, 7231, 62954)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 20, 524303, y, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
l:
	if n == 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l5 == 0 {
		goto t
	}
	Fn2573(m, 531362, 7258, 62954)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 50, 271, w, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
q:
	Fn2573(m, 531362, 7251, 62954)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 20, 524303, t, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
e:
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l5 == 0 {
		goto r
	}
	Fn2573(m, 531362, 7229, 62954)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 80, 524303, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
s:
	if l2 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
v:
	if l3 == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	c = 1
	goto b
t:
	Fn2573(m, 531362, 7260, 62954)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 20, 271, x, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
u:
	Fn4778(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
w:
	Fn4778(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, as, d, at, e, L, N, O, P, w, Q, R, au, av, aw, S i
	var T, l, U, V, W, q, ax, f, ay, X, Y, Z, aa, az, ab, aA i
	var aB, c, aC, r, ac, ad, aD, aE, aF, aG, aH, ae, aI, aJ, aK, aL i
	var aM, aN, aO, x, s, af, aP, ag, aQ, ah, aR, aS, aT, ai, aj, aU i
	var aV, aW, ak, y, z, al, aX, aY, aZ, a0, am, a1, a2, a3, A, C i
	var an, a4, a5, D, ao, a6, a7, g, a8, a9, ap, aq, n, E, F, G i
	var ar, ba, K, k, bb, o i
	var bc, bd, be, bf, bg, bh, bi, bj j
	t = 0
	as = m.G0
	d = as - 272
	m.G0 = d
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	L = *I(p.Add(a, v(u(l1))+4))
	if u(L) < u(at+e) {
		k = t
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2004, 4)))
	O = 16716
	if u(O) < u(N) {
		goto i
	}
	P = O
j:
	if u(P) < u(L) {
		k = t
		goto a
	}
	w = -3
	if e == 0 {
		o = w
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 8))) = 0
	Q = i(*H(p.Add(a, v(u(l1))+8)))
	R = 8
	au = Q<<(uint(R)%32) | i(u(Q)>>(uint(R)%32))
	*H(p.Add(a, v(u(d))+270)) = h(au)
	av = *I(p.Add(a, v(u(l0))+924))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 272, 4)))
	S = d + 264
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if T != 0 {
		goto k
	}
	q = 0
l:
	if q != 0 {
		goto m
	}
	ax = *I(p.Add(a, v(u(l1))+4))
	f = Fn921(m, ax, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	if f == 0 {
		k = t
		goto a
	}
	bg = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bg
	X = 16
	Y = f + X
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l1+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = bh
	Z = 8
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l1+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+Z)), 0, 8))) = bi
	aa = 24
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l1+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+aa)), 0, 8))) = bj
	az = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, u(Y))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	c = f
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if aC != 0 {
		goto o
	}
	r = e
p:
	if r == 0 {
		o = w
		goto b
	}
	ac = 256
	if u(r) < u(ac) {
		goto q
	}
	ad = ac
r:
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 72, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, 0, d, ad, 0, d+260)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF < 1 {
		goto d
	}
	aH = *I(p.Add(a, v(u(d))+260))
	r = r - aH
	goto p
b:
	m.G0 = d + 272
	return o
a:
	Fn915(m, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	o = -1
	goto b
i:
	P = N
	goto j
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	aB = *I(p.Add(a, v(u(l1))+4))
	if aA != aB {
		k = t
		goto a
	}
	c = ab
	goto n
k:
	l = T
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if U != 0 {
		goto t
	}
	V = 0
u:
	be = *J(p.Add(a, u(l)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if be == bf {
		goto v
	}
	W = V
w:
	q = W
	goto l
x:
	V = l
	goto u
t:
	bc = *J(p.Add(a, u(l)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if bc != bd {
		l = U
		goto s
	}
	goto x
v:
	W = l
	goto w
c:
	return 0
d:
	if q != 0 {
		o = -1
		goto b
	}
	k = c
	goto a
o:
	ae = 0
	aI = *I(p.Add(a, v(u(c))+32))
	aJ = *I(p.Add(a, v(u(l1))+12))
	aK = *I(p.Add(a, v(u(l0))+12))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 72, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, ae, aI+aJ, e, ae, d+260)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM < 1 {
		goto d
	}
	aO = *I(p.Add(a, v(u(d))+260))
	if aO != e {
		goto d
	}
	x = *I(p.Add(a, v(u(l1))+12))
	if 8 < e {
		goto y
	}
	s = x
	af = x
z:
	if af+e <= s {
		goto e
	}
	aP = *I(p.Add(a, v(u(c))+36))
	ag = aP + s>>3
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	ah = 1
	aR = i(j(aQ) | j(ah<<(uint(s&7)%32)))
	*B(p.Add(a, u(ag))) = b(aR)
	aS = *I(p.Add(a, v(u(l1))+12))
	s = s + ah
	af = aS
	goto z
q:
	ad = r
	goto r
e:
	A = *I(p.Add(a, v(u(l1))+4))
	if A == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(c))+36))
	an = (A + -1) >> 3
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+an)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A&7)), 9374760, 1))))
	if a4 != a5 {
		goto f
	}
	D = an
A:
	if D < 1 {
		goto B
	}
	ao = D + -1
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+C)), 0, 1))))
	if a6 == 255 {
		D = ao
		goto A
	}
f:
	if q != 0 {
		o = w
		goto b
	}
	g = Fn124(m, d+264, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if g == 0 {
		k = c
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+924))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 272, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if aq == 0 {
		goto C
	}
	E = aq
	G = 0
	n = E
	F = G
D:
	if n == 0 {
		goto E
	}
	ar = Fn9463(m, n, g, 8)
	a = m.M
	if ar < 1 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = n
	if F != 0 {
		goto g
	}
C:
	*I(p.Add(a, u(ap))) = g
	K = g
h:
	if K == 0 {
		k = c
		goto a
	}
	o = w
	goto b
y:
	aT = *I(p.Add(a, v(u(c))+36))
	ai = 3
	aj = aT + x>>(uint(ai)%32)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(x&7)), 9374752, 1))))
	aW = aU | aV
	*B(p.Add(a, u(aj))) = b(aW)
	ak = *I(p.Add(a, v(u(l1))+12))
	y = ak>>(uint(ai)%32) + 1
	z = ak
G:
	al = (z + (e + -1)) >> 3
	if !(al <= y) {
		aX = *I(p.Add(a, v(u(c))+36))
		aY = 255
		*B(p.Add(a, base.MemoryEA(m, v(u(aX+y)), 0, 1))) = b(aY)
		aZ = *I(p.Add(a, v(u(l1))+12))
		y = y + 1
		z = aZ
		goto G
	}
	a0 = *I(p.Add(a, v(u(c))+36))
	am = a0 + al
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u((z+e)&7)), 9374760, 1))))
	a3 = a1 | a2
	*B(p.Add(a, u(am))) = b(a3)
	goto e
B:
	Fn3734(m, C, 523650, 690)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = g
	K = g
	goto h
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	goto g
F:
	if ar == 0 {
		K = 0
		goto h
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	E = ba
	G = n
	n = E
	F = G
	goto D
}
func Fn973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, t, h, j, d, w, x, y, z, k, A, C, D, E, F i
	var f, l, G, H, n, J, K, o, L, q, N, O, P, e, Q, R i
	var b, S, T, c, U, V, r, W i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	h = t & 8
	if h != 0 {
		goto f
	}
	j = *I(p.Add(a, u(g)))
	if j < 772 {
		goto f
	}
	if j == 65536 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch d + -30 {
	case 0, 1:
		goto k
	case 2:
		goto a
	case 3:
		goto l
	default:
	}
	switch d + -50 {
	case 0:
		goto m
	case 1, 2:
		goto a
	case 3:
		goto e
	default:
	}
	if d == 1 {
		goto n
	}
	if d == 40 {
		goto e
	}
a:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	Fn2573(m, 523954, 340, 265902)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	r = 0
	Fn863(m, l0, 10, 244, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	return 0
d:
	*I(p.Add(a, v(u(l0))+116)) = c
	return 1
h:
	c = 30
	goto d
g:
	c = 36
	goto d
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch f + -29 {
	case 0:
		goto o
	case 1:
		goto p
	case 2, 5, 7, 8, 9, 10:
		goto b
	case 3:
		goto q
	case 4:
		goto r
	case 6:
		goto s
	case 11:
		goto t
	default:
	}
	if 23 < u(f) {
		goto b
	}
	if i(1)<<(uint(f)%32)&8388611 == 0 {
		goto b
	}
	if l1 != 1 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 22
	return 1
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if D == 11 {
		goto a
	}
	if l1 != 11 {
		goto u
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if E == 4 {
		goto h
	}
u:
	if l1 != 24 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if F&32 != 0 {
		goto a
	}
	c = 48
	goto d
l:
	if l1 != 20 {
		goto a
	}
	goto g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 660, 4)))
	if A != 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 664, 4)))
	if C != 0 {
		goto i
	}
	if l1 != 20 {
		goto a
	}
	goto g
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4)))
	if z == 0 {
		goto v
	}
	if l1 != 11 {
		goto a
	}
	goto h
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if w != 1 {
		goto w
	}
	if l1 != 1 {
		goto a
	}
	c = 22
	goto d
w:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2204, 4)))
	if x != 2 {
		goto e
	}
	y = i(*B(p.Add(a, v(u(l0))+221)))
	if y&32 != 0 {
		goto e
	}
	if l1 != 5 {
		goto a
	}
	c = 53
	goto d
v:
	if l1 != 20 {
		goto a
	}
	goto g
i:
	if l1 != 15 {
		goto a
	}
	c = 33
	goto d
b:
	if l1 != 257 {
		goto a
	}
	if h == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = 3
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = e
	if l0 == e {
		b = e
		goto j
	}
	Q = *I(p.Add(a, u(l0)))
	if Q != 0 {
		b = e
		goto j
	}
	R = *I(p.Add(a, v(u(l0))+40))
	b = R
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = S & -16
	T = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = T | 9
	return 0
t:
	if l1 != 257 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 35
	return 1
s:
	if l1 != 20 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 36
	return 1
r:
	if l1 != 257 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 35
	return 1
q:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 660, 4)))
	if N != 0 {
		goto x
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	if O == 0 {
		goto y
	}
x:
	P = *I(p.Add(a, v(u(l0))+140))
	if P == 0 {
		goto z
	}
y:
	if l1 != 257 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 35
	return 1
p:
	if l1 != 16 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 32
	return 1
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4)))
	if l1 != 16 {
		goto A
	}
	if l == 0 {
		goto B
	}
	G = *I(p.Add(a, v(u(l0))+36))
	if G != 768 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	n = 3
	if H&n != n {
		goto C
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	Fn2573(m, 523954, 229, 265902)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	o = 0
	Fn863(m, l0, 40, 199, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	return 0
A:
	if l1 != 11 {
		goto b
	}
	if l == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 30
	return 1
B:
	*I(p.Add(a, v(u(l0))+116)) = 32
	return 1
C:
	*I(p.Add(a, v(u(l0))+116)) = 32
	return 1
c:
	return 0
z:
	if l1 != 15 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 33
	return 1
}
func Fn1982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, z, A, B, C, D, E, F, G, H, J, l, K, L, f i
	var N, e, O, b, P, Q, R, g, S, d, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, c, n i
	var bp, o, bq, h, q, r, s, j, k, br, bs, t, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if base.B2i32(y == 0) == 0 {
		goto f
	}
	z = Fn2064(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if base.B2i32(C == 0) == 0 {
		goto g
	}
	D = Fn2037(m, l1, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	F = Fn2072(m, l0, l1, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		w = 1
		goto c
	}
h:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 526315, 813, 59722)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 16, 524304, l, l)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return 0
	}
a:
	return 0
c:
	return w
g:
	Fn1421(m, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = Fn1423(m, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = Fn1423(m, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = Fn1423(m, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 526315, 824, 59722)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 524291, g, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = g
b:
	if l4 == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l4))+36)) = n + -1
k:
	w = c
	goto c
i:
	d = 0
	T = *I(p.Add(a, v(u(l1))+16))
	U = *I(p.Add(a, v(u(l2))+16))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 128, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, T, U, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		c = d
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	aa = *I(p.Add(a, v(u(l1))+16))
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 128, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, Z, aa, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		c = d
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+8))
	ag = Fn1938(m, e, af, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = d
		goto b
	}
	ai = *I(p.Add(a, v(u(l3))+8))
	aj = *I(p.Add(a, v(u(l2))+16))
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 128, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i, i) i)(m, l0, b, ai, aj, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		c = d
		goto b
	}
	ao = *I(p.Add(a, v(u(l1))+16))
	ap = *I(p.Add(a, v(u(l1))+8))
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 128, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i, i, i) i)(m, l0, ao, ap, b, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		c = d
		goto b
	}
	au = *I(p.Add(a, v(u(l2))+8))
	av = Fn1938(m, b, b, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		c = d
		goto b
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 128, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, b, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = d
		goto b
	}
	aB = *I(p.Add(a, v(u(l3))+8))
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 132, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, l0, b, aB, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = d
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aH = Fn1938(m, b, aG, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = d
		goto b
	}
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 128, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i, i, i) i)(m, l0, b, b, f, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		c = d
		goto b
	}
	aN = Fn1938(m, e, b, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		c = d
		goto b
	}
	aP = *I(p.Add(a, v(u(l3))+8))
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 128, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i, i, i) i)(m, l0, b, aP, f, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		c = d
		goto b
	}
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 140, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i, i) i)(m, l0, b, b, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		c = d
		goto b
	}
	aY = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 128, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, b, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		c = d
		goto b
	}
	a2 = *I(p.Add(a, v(u(l1))+8))
	a3 = *I(p.Add(a, v(u(l1))+16))
	a4 = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 128, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i, i) i)(m, l0, a2, a3, b, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		c = d
		goto b
	}
	a8 = *I(p.Add(a, v(u(l3))+8))
	a9 = *I(p.Add(a, v(u(l1))+8))
	ba = Fn1938(m, b, a8, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		c = d
		goto b
	}
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 128, 4)))
	be = m.T0[bd].(func(*base.Module, i, i, i, i, i) i)(m, l0, b, b, e, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		c = d
		goto b
	}
	bg = *I(p.Add(a, v(u(l1))+12))
	bh = *I(p.Add(a, v(u(l3))+12))
	bi = Fn1938(m, bg, bh, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c = d
		goto b
	}
	bk = *I(p.Add(a, v(u(l1))+16))
	bl = Fn1373(m, bk, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 1
	bn = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 12, 4))) = 0
	bo = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 12, 4))) = 0
	c = 1
	goto b
d:
	goto k
j:
	bp = *I(p.Add(a, v(u(l4))+24))
	o = bp + -1
	*I(p.Add(a, v(u(l4))+24)) = o
	bq = *I(p.Add(a, v(u(l4))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bq+o<<2)), 0, 4)))
	q = *I(p.Add(a, v(u(l4))+32))
	if u(q) <= u(h) {
		goto e
	}
	r = *I(p.Add(a, v(u(l4))+12))
	s = h - q
	*I(p.Add(a, v(u(l4))+12)) = r + s
	j = s
	k = (r + -1) & 15
l:
	if j == 0 {
		goto e
	}
	if k != 0 {
		goto m
	}
	br = *I(p.Add(a, v(u(l4))+4))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = bs
	t = 15
n:
	j = j + 1
	k = t
	goto l
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = h
	goto d
m:
	t = k + -1
	goto n
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, L, an, N, ao, g, d, bj, ap, aq, q, O, ar, P, as i
	var at, au, av, r, Q, R, aw, S, ax, h, e, bk, ay, az, s, T i
	var aA, U, aB, aC, aD, aE, t, V, aF, aG, aH, aI, aJ, aK, aL, aM i
	var bl, w, aN, aO, aP, aQ, x, bm, y, aR, z, aS, aT, aU, bn, bo i
	var f, W, bp, A, bq, B, k, aV, C, aW, X, br, D, bs, E, l i
	var aX, F, aY, Y, Z, bt, bu, aZ, bv, bw, bx, a0, aa, a1, a2, a3 i
	var ab, ac, ad, a4, a5, a6, ae, a7, c, G, a8, af, a9, ba, by, bb i
	var ag, ah, bc, bz, K, bd, be, ai, aj, bf, ak, bA, bB, bC, bD i
	var bE, al, bg, n, bF, bG, am, bh, o, bH j
	bi = m.G0
	b = bi - 4096
	m.G0 = b
	L = b + 2048
	bE = j(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	an = 1
	N = base.I32_div_u_s(i(446), i(6))
	*J(p.Add(a, base.MemoryEA(m, v(u(L+N<<3)), 16, 8))) = 4294967295
	ao = 64
	al = bE
	g = N + an
	d = an
c:
	if d == 30 {
		goto d
	}
	if u(d) < 28 {
		goto e
	}
	aq = d << 4
	bg = al
f:
	q = L + g<<3
	n = bg
	O = g
g:
	if n&65535 == 0 {
		goto h
	}
	ar = base.I32_wrap_i64(n)
	P = base.I32_ctz(ar)
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = aq + -16 + P
	as = i(u(ar) >> (uint(P) % 32))
	if as&ao != 0 {
		goto i
	}
	at = 0
j:
	au = as&63 - at
	*I(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 4))) = au
	q = q + -8
	n = n - base.I64_extend_i32_s(au<<(uint(P)%32))
	O = O + -1
	goto g
k:
	R = b + 2672
	bG = j(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	aw = 1
	S = base.I32_div_u_s(i(446), i(4))
	*J(p.Add(a, base.MemoryEA(m, v(u(R+S<<3)), 16, 8))) = 4294967295
	ax = 16
	am = bG
	h = S + aw
	e = aw
l:
	if e == 30 {
		goto m
	}
	if u(e) < 28 {
		goto n
	}
	az = e << 4
	bh = am
o:
	s = R + h<<3
	o = bh
	T = h
p:
	if o&65535 == 0 {
		goto q
	}
	aA = base.I32_wrap_i64(o)
	U = base.I32_ctz(aA)
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = az + -16 + U
	aB = i(u(aA) >> (uint(U) % 32))
	if aB&ax != 0 {
		goto r
	}
	aC = 0
s:
	aD = aB&15 - aC
	*I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4))) = aD
	s = s + -8
	o = o - base.I64_extend_i32_s(aD<<(uint(U)%32))
	T = T + -1
	goto p
d:
	av = 3
	r = L
	Q = N + (g ^ -1) + av
t:
	if Q == 0 {
		goto k
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(r+(g<<(uint(av)%32)+8))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bF
	r = r + 8
	Q = Q + -1
	goto t
e:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<1&-4)), 0, 4)))
	ap = d << 4
	aq = ap
	bg = al + base.I64_extend_i32_u(i(u(bj)>>(uint(ap)%32))<<16)
	goto f
h:
	al = j(v(n) >> 16)
	g = O
	d = d + 1
	goto c
i:
	at = ao
	goto j
u:
	aF = 64
	aG = l2 + aF
	Fn2205(m, b, aG, l2)
	a = m.M
	Fn2202(m, b+aF, l2, aG)
	a = m.M
	aH = 128
	aI = 192
	Fn2225(m, b+aH, l2+aI, -78164)
	a = m.M
	aJ = l2 + aH
	Fn2202(m, b+aI, aJ, aJ)
	a = m.M
	Fn2221(m, b+3840, l2, 0)
	a = m.M
	aK = b + 3840
	aL = b + 3904
	Fn2205(m, b+3584, aL, aK)
	a = m.M
	Fn2202(m, b+3648, aK, aL)
	a = m.M
	Fn2225(m, b+3712, b+4032, -78164)
	a = m.M
	aM = b + 3968
	Fn2202(m, b+3776, aM, aM)
	a = m.M
	bl = m.G0
	w = bl - 64
	m.G0 = w
	aN = b + 3968
	Fn2196(m, w, aN, b+192)
	a = m.M
	base.MemoryCopy(m, aN, w, i(64))
	Fn2229(m, b+3840, b, 0)
	a = m.M
	m.G0 = w + 64
	aO = b + 3840
	aP = b + 3904
	Fn2205(m, b+256, aP, aO)
	a = m.M
	Fn2202(m, b+320, aO, aP)
	a = m.M
	Fn2225(m, b+384, b+4032, -78164)
	a = m.M
	aQ = b + 3968
	Fn2202(m, b+448, aQ, aQ)
	a = m.M
	x = 512
v:
	if x == 2048 {
		goto w
	}
	bm = m.G0
	y = bm - 64
	m.G0 = y
	aR = b + 3968
	Fn2196(m, y, aR, b+3776)
	a = m.M
	base.MemoryCopy(m, aR, y, i(64))
	Fn2229(m, b+3840, b+3584, 0)
	a = m.M
	m.G0 = y + 64
	z = b + x
	aS = b + 3840
	aT = b + 3904
	Fn2205(m, z, aT, aS)
	a = m.M
	Fn2202(m, z+64, aS, aT)
	a = m.M
	Fn2225(m, z+128, b+4032, -78164)
	a = m.M
	aU = b + 3968
	Fn2202(m, z+192, aU, aU)
	a = m.M
	x = x + 256
	goto v
m:
	aE = 3
	t = R
	V = S + (h ^ -1) + aE
x:
	if V == 0 {
		goto u
	}
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(t+(h<<(uint(aE)%32)+8))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bH
	t = t + 8
	V = V + -1
	goto x
n:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l3+e<<1&-4)), 0, 4)))
	ay = e << 4
	az = ay
	bh = am + base.I64_extend_i32_u(i(u(bk)>>(uint(ay)%32))<<16)
	goto o
q:
	am = j(v(o) >> 16)
	h = T
	e = e + 1
	goto l
r:
	aC = ax
	goto s
w:
	Fn2233(m, b+3840)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn3737(m, b+3584, 256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2672, 4)))
	if -1 < f {
		goto y
	}
	base.MemoryCopy(m, l0, i(9473392), i(256))
z:
	m.G0 = b + 4096
	return
a:
	return
y:
	W = *I(p.Add(a, v(u(b))+2048))
	if f <= W {
		goto A
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2676, 4)))
	A = b + bp<<7&-256
	bq = m.G0
	B = 64
	k = bq - B
	m.G0 = k
	aV = A + B
	Fn2202(m, k, aV, A)
	a = m.M
	C = l0 + B
	Fn2205(m, C, aV, A)
	a = m.M
	aW = 192
	Fn2196(m, l0+aW, C, k)
	a = m.M
	X = A + aW
	Fn2196(m, l0, X, C)
	a = m.M
	Fn2196(m, C, X, k)
	a = m.M
	Fn2198(m, l0+128, X)
	a = m.M
	m.G0 = k + B
	ab = f
	ac = 1
	ad = 0
b:
	a4 = l0 + 128
	a5 = ab
	a6 = ac
	ae = ad
B:
	a7 = b + 2048 + ae<<3
	c = a5 + -1
	G = a6
C:
	a8 = 1
	if c+a8 < a8 {
		goto D
	}
	af = base.B2i32(c != 0)
	a9 = b + 2672 + G<<3
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	by = base.B2i32(c != ba)
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ag = base.B2i32(c != bb)
	Fn2221(m, l0, l0, af&by&ag)
	a = m.M
	if c != ba {
		ai = G
		goto E
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if ah < 1 {
		goto F
	}
	bc = b + ah<<7&-256
	bz = m.G0
	K = bz - 64
	m.G0 = K
	bd = l0 + 128
	Fn2196(m, K, bd, bc+192)
	a = m.M
	base.MemoryCopy(m, bd, K, i(64))
	Fn2229(m, l0, bc, af&ag)
	a = m.M
	m.G0 = K + 64
G:
	ai = G + 1
E:
	if c != bb {
		c = c + -1
		G = ai
		goto C
	}
	bD = 0
	aj = c + bD
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 14758404, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	if ak < 1 {
		goto H
	}
	Fn2229(m, l0, bf+i(u(ak)>>1)*192, aj)
	a = m.M
I:
	a5 = aj
	a6 = ai
	ae = ae + 1
	goto B
A:
	if f == W {
		br = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2676, 4)))
		D = b + br<<7&-256
		bs = m.G0
		E = 64
		l = bs - E
		m.G0 = l
		aX = D + E
		Fn2202(m, l, aX, D)
		a = m.M
		F = l0 + E
		Fn2205(m, F, aX, D)
		a = m.M
		aY = 192
		Fn2196(m, l0+aY, F, l)
		a = m.M
		Y = D + aY
		Fn2196(m, l0, Y, F)
		a = m.M
		Fn2196(m, F, Y, l)
		a = m.M
		Fn2198(m, l0+128, Y)
		a = m.M
		m.G0 = l + E
		Z = 1
		bt = *I(p.Add(a, base.MemoryEA(m, 0, 14758404, 4)))
		bu = *I(p.Add(a, v(u(b))+2052))
		Fn2229(m, l0, bt+i(u(bu)>>(uint(Z)%32))*192, f)
		a = m.M
		ab = f
		ac = Z
		ad = Z
		goto b
	}
	aZ = 1
	bv = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 14758404, 4)))
	bx = *I(p.Add(a, v(u(b))+2052))
	a0 = 192
	aa = bw + i(u(bx)>>(uint(aZ)%32))*a0
	a1 = 64
	a2 = l0 + a1
	a3 = aa + a1
	Fn2202(m, a2, a3, aa)
	a = m.M
	Fn2205(m, l0, a3, aa)
	a = m.M
	Fn2196(m, l0+a0, a2, l0)
	a = m.M
	base.MemoryCopy(m, l0+128, i(9473776), i(64))
	ab = W
	ac = bv
	ad = aZ
	goto b
D:
	Fn3737(m, b+2672, 912)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn3737(m, b+2048, 616)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn3737(m, b, 2048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto z
F:
	be = b + (0-ah)<<7&-256
	Fn2196(m, b+3840, a4, be+192)
	a = m.M
	base.MemoryCopy(m, a4, b+3840, i(64))
	Fn2243(m, l0, be, af&ag)
	a = m.M
	goto G
H:
	Fn2243(m, l0, bf+i(u(0-ak)>>1)*192, aj)
	a = m.M
	goto I
}
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, E, b, f, F, l, n, d, o, G, H, g, J, K, q, r i
	var s, L, N, O, P, Q, R, t, S, T, U, w, V, W, X, x i
	var Y, Z, y, aa, ab, ac, e, ad, ae, af, ag, ah, z, ai, aj, ak i
	var al, am, A, an, ao, ap, aq, ar, B, as, at, au, av, aw, h, ax i
	var j, ay, az, C, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, D i
	c = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	f = Fn3819(m, l1, 240467)
	a = m.M
	if f == 0 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if F != 4 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == 0 {
		goto a
	}
	n = 0
	d = n
g:
	o = d + 28
	if o == 420 {
		g = n
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	H = Fn3764(m, G, l)
	a = m.M
	if H != 0 {
		d = o
		goto g
	}
	g = d + 9499808
h:
	if g == 0 {
		goto a
	}
	J = Fn3406(m, l0, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto a
	}
f:
	q = Fn3819(m, l1, 253066)
	a = m.M
	r = Fn3819(m, l1, 356819)
	a = m.M
	s = Fn3819(m, l1, 239128)
	a = m.M
	if q == 0 {
		goto i
	}
	L = Fn3853(m, q, b+28)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto a
	}
i:
	if s == 0 {
		goto j
	}
	O = Fn3853(m, s, b+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto a
	}
j:
	if r == 0 {
		goto k
	}
	Q = Fn3853(m, r, b+20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		goto a
	}
k:
	t = Fn3819(m, l1, 35251)
	a = m.M
	if t == 0 {
		goto l
	}
	S = Fn3822(m, t, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = U
l:
	w = Fn3819(m, l1, 226495)
	a = m.M
	if w == 0 {
		goto m
	}
	V = Fn3822(m, w, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = X
m:
	x = Fn3819(m, l1, 322934)
	a = m.M
	if x == 0 {
		goto n
	}
	Y = Fn3853(m, x, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto a
	}
n:
	y = Fn3819(m, l1, 35244)
	a = m.M
	if y == 0 {
		goto o
	}
	aa = Fn3822(m, y, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = ac
o:
	e = Fn3819(m, l1, 484675)
	a = m.M
	if e == 0 {
		goto p
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ad != 5 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ag = Fn3416(m, l0, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		goto a
	}
p:
	z = Fn3819(m, l1, 238686)
	a = m.M
	if z == 0 {
		goto c
	}
	ai = Fn3822(m, z, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+12))
	if ak == 0 {
		goto q
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = al | 1
c:
	A = Fn3819(m, l1, 356800)
	a = m.M
	if A == 0 {
		goto d
	}
	an = Fn3822(m, A, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(b))+12))
	if ap == 0 {
		goto r
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = aq | 2
d:
	B = Fn3819(m, l1, 31939)
	a = m.M
	if B == 0 {
		goto e
	}
	as = Fn3822(m, B, b+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(b))+12))
	if au == 0 {
		goto s
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = av | 4
e:
	h = Fn3819(m, l1, 66308)
	a = m.M
	if h == 0 {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if ax != 4 {
		goto a
	}
	j = Fn3819(m, l1, 155499)
	a = m.M
	if j != 0 {
		goto u
	}
	C = 0
v:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = C
	*I(p.Add(a, v(u(l0))+44)) = aA
t:
	aB = *I(p.Add(a, v(u(b))+28))
	aC = *I(p.Add(a, v(u(b))+24))
	aD = *I(p.Add(a, v(u(b))+20))
	Fn3413(m, l0, aB, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(b))+16))
	Fn3415(m, l0, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	D = 1
w:
	m.G0 = b + 32
	return D
a:
	aH = *I(p.Add(a, v(u(b))+16))
	Fn1363(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(b))+28))
	Fn1363(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(b))+24))
	Fn1363(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *I(p.Add(a, v(u(b))+20))
	Fn1363(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		D = 0
		goto w
	}
b:
	return 0
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = am & -2
	goto c
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = ar & -3
	goto d
s:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = aw & -5
	goto e
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if ay != 4 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	C = az
	goto v
}
func Fn3563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var y, a0, b, K, n, a1, ak, al, am, z, k, L, N, an, a2, O i
	var a3, a4, a5, ao, ap, a6, a7, a8, l, e, aq, o, a9, ar, as, P i
	var at, ba, c, bb, bc, bd, au, be, bf, av, aw, Q, A, bg, C, ax i
	var ay, D, az, aA, bh, aB, bi, aC, E, R, bj, bk, bl, bm, aD, bn i
	var f, bo, bp, q, aE, bq, aF, aG, r, aH, br, aI, bs, d, s, t i
	var S, bt, T, bu, aJ, bv, bw, bx, by, aK, F, aL, U, bz, bA, bB i
	var bC, bD, G, bE, aM, bF, aN, bG, aO, bH, bI, V, bJ, g, bK, W i
	var aP, bL, X, bM, aQ, aR, bN, Y, Z, aa, bO, ab, bP, aS, bQ, ac i
	var aT, bR, h, bS, ad, aU, bT, ae, bU, aV, aW, bV, af, ag, ah, bW i
	var ai, bX, aX, bY, aj, bZ, b0, aY, w, x, b1, b2, H i
	var b3, b4, b5, b6, b7, b8, aZ, b9, ca j
	_, _, _, _, _ = a2, bN, bQ, bV, bY
	y = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	if l0 == y {
		H = y
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = K + -1
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if a1&4 == 0 {
		goto n
	}
	ak = *I(p.Add(a, v(u(l1))+8))
	al = 0
	if al < ak {
		goto o
	}
	am = al
p:
	z = 0
	k = z
	L = z
	N = z
	an = z
q:
	if am == k {
		goto r
	}
	a2 = base.B2i32(n == k)
	if n == k {
		goto s
	}
	O = an
t:
	a3 = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+L)), 0, 4)))
	a5 = Fn1357(m, a4)
	a = m.M
	if n == k {
		goto u
	}
	ao = 0
v:
	k = k + 1
	L = L + 4
	N = (O^-1)&32 + N + ao
	an = O
	goto q
b:
	m.G0 = b + 144
	return H
f:
	if l == 0 {
		H = y
		goto b
	}
	e = base.I32_div_s(l+7, i(8))
	aq = e*3 + 4
	o = Fn3731(m, aq, 529910, 206)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if o == 0 {
		H = y
		goto b
	}
	ar = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = ar
	as = o + 4
	P = as + e
	at = P + e
	ba = Fn1377(m, l2, at, e)
	a = m.M
	if i(u(ba^ar)>>31) == 0 {
		goto k
	}
	c = Fn1365(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	bc = Fn1374(m, l3, l4, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto c
	}
	au = l4<<3 - l
	if au < 1 {
		goto w
	}
	be = Fn1477(m, c, c, au)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto c
	}
w:
	av = 0
	if c == av {
		goto x
	}
	if l1 != 0 {
		goto y
	}
x:
	if c != 0 {
		goto z
	}
	aw = base.B2i32(l1 != 0)
A:
	R = aw
l:
	if R < 0 {
		goto B
	}
	bj = Fn1438(m, c, c, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
B:
	bl = Fn1377(m, c, P, e)
	a = m.M
	Fn1363(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if i(u(bl^-1)>>31) == 0 {
		aY = av
		goto C
	}
	aD = Fn2934(m, l6, 905965, l7)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = Fn2926(m, aD)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2939(m, aD)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if f == 0 {
		goto D
	}
	q = b + 32
	aE = 0
	if l5 == aE {
		aF = aE
		goto E
	}
	bq = Fn9478(m, l5)
	a = m.M
	aF = bq
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = -1
	*I(p.Add(a, v(u(q))+12)) = aF
	*I(p.Add(a, v(u(q))+8)) = l5
	*I(p.Add(a, v(u(q))+4)) = 4
	*I(p.Add(a, u(q))) = 66308
	aG = b + 52
	if l7 == 0 {
		d = aG
		goto F
	}
	r = b + 12
	aH = 0
	if l7 == aH {
		aI = aH
		goto G
	}
	br = Fn9478(m, l7)
	a = m.M
	aI = br
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = -1
	*I(p.Add(a, v(u(r))+12)) = aI
	*I(p.Add(a, v(u(r))+8)) = l7
	*I(p.Add(a, v(u(r))+4)) = 4
	*I(p.Add(a, u(r))) = 155499
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = bs
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = b3
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = b4
	d = b + 72
F:
	s = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = -1
	*I(p.Add(a, v(u(s))+12)) = e
	*I(p.Add(a, v(u(s))+8)) = at
	*I(p.Add(a, v(u(s))+4)) = 5
	*I(p.Add(a, u(s))) = 23309
	t = b + 12
	S = b + 28
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = bt
	T = b + 20
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = b5
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b6
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4))) = -1
	*I(p.Add(a, v(u(t))+12)) = e
	*I(p.Add(a, v(u(t))+8)) = P
	*I(p.Add(a, v(u(t))+4)) = 5
	*I(p.Add(a, u(t))) = 435899
	bu = *I(p.Add(a, u(S)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4))) = bu
	aJ = 28
	b7 = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aJ)), 0, 8))) = b7
	b8 = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = b8
	aZ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = aZ
	bv = *I(p.Add(a, u(S)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 4))) = bv
	b9 = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = b9
	ca = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = ca
	bw = Fn2933(m, f, b+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 < bw {
		goto H
	}
D:
	Fn2927(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
k:
	aY = 0
C:
	w = aY
	x = 0
d:
	Fn2927(m, w)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn3736(m, o, aq, 529910, 238)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	H = x
	goto b
n:
	if K != 0 {
		goto I
	}
	l = 0
	goto f
o:
	am = ak
	goto p
r:
	if K != 0 {
		goto J
	}
	ap = 0
K:
	l = ap
	goto f
s:
	O = -1
	goto t
u:
	ao = a5
	goto v
J:
	ap = N
	goto K
I:
	a6 = *I(p.Add(a, u(l1)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+n<<2)), 0, 4)))
	a8 = Fn1357(m, a7)
	a = m.M
	l = a8 + n<<5
	goto f
a:
	return 0
c:
	Fn1363(m, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto k
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if Q != 0 {
		goto L
	}
	A = 1
M:
	bg = *I(p.Add(a, v(u(l1))+12))
	if Q != bg {
		E = A
		goto e
	}
	C = *I(p.Add(a, v(u(c))+4))
	ax = *I(p.Add(a, v(u(l1))+4))
	if ax < C {
		E = A
		goto e
	}
	if Q != 0 {
		goto N
	}
	ay = -1
O:
	if C < ax {
		goto m
	}
	D = C<<2 + -4
	az = C + 1
P:
	aA = az + -1
	if 1 <= aA {
		goto Q
	}
	R = 0
	goto l
z:
	aw = -1
	goto A
L:
	A = -1
	goto M
e:
	R = E
	goto l
N:
	ay = 1
	goto O
m:
	E = ay
	goto e
Q:
	bh = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(bh+D)), 0, 4)))
	bi = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bi+D)), 0, 4)))
	if u(aC) < u(aB) {
		E = A
		goto e
	}
	if u(aC) <= u(aB) {
		D = D + -4
		az = aA
		goto P
	}
	goto m
H:
	aK = e + 4
	F = aK<<3 + -32
	aL = F - l
	U = 0
g:
	bz = Fn2931(m, f, as, e, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		w = f
		x = U
		goto d
	}
	bB = Fn1374(m, o, aK, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		w = f
		x = U
		goto d
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = bD | 4
	if F < 0 {
		goto h
	}
	G = i(u(F) >> 5)
	bE = *I(p.Add(a, v(u(l0))+4))
	if bE <= G {
		goto h
	}
	aM = F & 31
	if aM != 0 {
		goto R
	}
	*I(p.Add(a, v(u(l0))+4)) = G
S:
	if aL < 1 {
		goto T
	}
	bH = Fn1478(m, l0, l0, aL)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		w = f
		x = U
		goto d
	}
T:
	V = 0
	bJ = m.G0
	g = bJ - 16
	bK = *I(p.Add(a, v(u(l0))+12))
	if bK != 0 {
		ac = V
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+4))
	if W == 0 {
		ac = V
		goto i
	}
	aP = *I(p.Add(a, u(l0)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bL == V {
		goto U
	}
	X = 0
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = X
	bM = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, v(u(g))+12)) = X ^ -1
	aQ = 1
	if aQ < W {
		goto W
	}
	aR = aQ
X:
	bN = *I(p.Add(a, v(u(g))+12))
	Y = aR + -1
	Z = aP + 4
	aa = bM & 1
Y:
	if Y == 0 {
		ac = aa
		goto i
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if bO != 0 {
		goto Z
	}
	ab = -1
aa:
	*I(p.Add(a, v(u(g))+12)) = ab
	bP = *I(p.Add(a, v(u(g))+12))
	aS = -1
	*I(p.Add(a, v(u(g))+12)) = ab ^ aS
	bQ = *I(p.Add(a, v(u(g))+12))
	Y = Y + aS
	Z = Z + 4
	aa = bP & aa
	goto Y
ab:
	w = f
	x = 1
	goto d
h:
	goto S
R:
	*I(p.Add(a, v(u(l0))+4)) = G + 1
	bF = *I(p.Add(a, u(l0)))
	aN = bF + G<<2
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = -1
	*I(p.Add(a, u(aN))) = bG & i(j(aO<<(uint(aM)%32))^j(aO))
	goto h
ac:
	if ac != 0 {
		goto g
	}
	aT = 0
	bR = m.G0
	h = bR - 16
	bS = *I(p.Add(a, v(u(l0))+12))
	if bS != 0 {
		aj = aT
		goto j
	}
	ad = *I(p.Add(a, v(u(l0))+4))
	if ad == 0 {
		aj = aT
		goto j
	}
	aU = *I(p.Add(a, u(l0)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if bT == 1 {
		goto ad
	}
	ae = 0
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = ae
	bU = *I(p.Add(a, v(u(h))+12))
	*I(p.Add(a, v(u(h))+12)) = ae ^ -1
	aV = 1
	if aV < ad {
		goto af
	}
	aW = aV
ag:
	bV = *I(p.Add(a, v(u(h))+12))
	af = aW + -1
	ag = aU + 4
	ah = bU & 1
ah:
	if af == 0 {
		aj = ah
		goto j
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bW != 0 {
		goto ai
	}
	ai = -1
aj:
	*I(p.Add(a, v(u(h))+12)) = ai
	bX = *I(p.Add(a, v(u(h))+12))
	aX = -1
	*I(p.Add(a, v(u(h))+12)) = ai ^ aX
	bY = *I(p.Add(a, v(u(h))+12))
	af = af + aX
	ag = ag + 4
	ah = bX & ah
	goto ah
i:
	goto ac
U:
	X = -1
	goto V
W:
	aR = W
	goto X
Z:
	ab = 0
	goto aa
ak:
	if aj != 0 {
		goto g
	}
	bZ = Fn1388(m, l0, l1)
	a = m.M
	if -1 < bZ {
		goto g
	}
	goto ab
j:
	goto ak
ad:
	ae = -1
	goto ae
af:
	aW = ad
	goto ag
ai:
	ai = 0
	goto aj
}
func Fn5506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, z, A, T, C, D, e, k, o, U, V, W, d, X, Y i
	var Z, E, aa, ab, ac, F, q, r, ad, ae, af, g, f, ag, ah, ai i
	var G, aj, ak, al, H, J, am, an, ao, ap, K, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, h, j, aD, L, s, t, aE, aF i
	var aG, l, aH, N, w, x, aI, aJ, aK, n, aL, aM, aN, aO, O, aP i
	var aQ, aR, aS, P, aT, aU, aV, aW, aX, aY, y, aZ, a0, a1, a2, a3 i
	var a4, Q, a5, R, a6, a7, a8, a9, ba, bb, bc, bd, c i
	S = m.G0
	b = S - 160
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	A = *I(p.Add(a, v(u(l0))+80))
	if A != 0 {
		goto m
	}
	C = -1
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if D != 0 {
		f = D
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+80))
	k = C + -1
	if z < k {
		goto o
	}
	o = 0
	if e == o {
		d = o
		goto e
	}
	if k < 0 {
		d = o
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if U <= k {
		d = 0
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+k<<2)), 0, 4)))
	d = W
e:
	if d == 0 {
		goto i
	}
	X = *I(p.Add(a, v(u(l0))+36))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, l0, d, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = d
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 33
	E = 0
	aa = *I(p.Add(a, v(u(l0))+28))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, E, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		f = d
		goto c
	}
	c = E
b:
	m.G0 = b + 160
	return c
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = T
	goto n
i:
	c = 0
	goto b
c:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if ag != 0 {
		goto j
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 1))))
	if ah&2 == 0 {
		goto k
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	if ai&2 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+96)) = 35
	G = 0
	aj = *I(p.Add(a, v(u(l0))+28))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, G, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		c = G
		goto b
	}
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if H&128 != 0 {
		K = H
		goto p
	}
	*I(p.Add(a, v(u(l0))+96)) = 44
	J = 0
	am = *I(p.Add(a, v(u(l0))+28))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, J, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = J
		goto b
	}
	ap = *I(p.Add(a, v(u(l0))+112))
	K = ap
p:
	if K&8 != 0 {
		goto l
	}
	aq = *I(p.Add(a, v(u(l0))+104))
	base.MemoryFill(m, b+8, i(0), i(152))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if ar != 0 {
		goto d
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, v(u(l0))+8))
	au = Fn5501(m, b+8, as, aq, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = aw
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn5522(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = l0
	*I(p.Add(a, v(u(b))+24)) = ax
	aA = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(b))+36)) = aA
	aB = Fn5483(m, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 1 {
		goto q
	}
	h = *I(p.Add(a, v(u(l0))+80))
	j = *I(p.Add(a, v(u(b))+88))
	if h != 0 {
		goto r
	}
	L = -1
s:
	s = L + -1
	t = 0
	if h == t {
		l = t
		goto f
	}
	if s < 0 {
		l = t
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aE <= s {
		l = 0
		goto f
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+s<<2)), 0, 4)))
	l = aG
f:
	if j != 0 {
		goto t
	}
	N = -1
u:
	w = N + -1
	x = 0
	if j == x {
		n = x
		goto g
	}
	if w < 0 {
		n = x
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aI <= w {
		n = 0
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+w<<2)), 0, 4)))
	n = aK
g:
	aL = Fn5344(m, l, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn5499(m, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aL != 0 {
		goto d
	}
l:
	aS = i(*B(p.Add(a, v(u(l1))+84)))
	if aS&2 == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+96)) = 41
	P = 0
	aT = *I(p.Add(a, v(u(l0))+28))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, P, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		c = P
		goto b
	}
j:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
	if aW&64 != 0 {
		goto v
	}
	aX = Fn5512(m, l0, l1, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto i
	}
v:
	y = Fn5349(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if y != 0 {
		goto w
	}
	*I(p.Add(a, v(u(l0))+96)) = 6
	a0 = *I(p.Add(a, v(u(l0))+28))
	a1 = m.T0[a0].(func(*base.Module, i, i) i)(m, 0, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = base.B2i32(a1 != 0)
	goto b
o:
	F = 1
	q = z + F
	r = 0
	if e == r {
		g = r
		goto h
	}
	if q < 0 {
		g = r
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ad <= q {
		g = 0
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+q<<2)), 0, 4)))
	g = af
h:
	if g == 0 {
		c = F
		goto b
	}
	f = g
	goto c
a:
	return 0
d:
	*I(p.Add(a, v(u(l0))+96)) = 54
	O = 0
	aP = *I(p.Add(a, v(u(l0))+28))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, O, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = O
		goto b
	}
	goto l
q:
	Fn5499(m, b+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
r:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = aD
	goto s
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	N = aH
	goto u
w:
	a3 = *I(p.Add(a, v(u(l0))+16))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	Q = Fn5354(m, l1, y, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if Q == 0 {
		goto x
	}
	*I(p.Add(a, v(u(l0))+96)) = Q
	R = 0
	a6 = *I(p.Add(a, v(u(l0))+28))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, R, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		c = R
		goto b
	}
x:
	a9 = Fn5586(m, l1, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 0 < a9 {
		goto y
	}
	*I(p.Add(a, v(u(l0))+96)) = 8
	bb = *I(p.Add(a, v(u(l0))+28))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, 0, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		c = 0
		goto b
	}
y:
	c = 1
	goto b
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var w, R, b, S, T, k, U, V, W, X, Y, Z, aa, n, ab, x i
	var y, z, ac, ad, ae, af, A, ag, ah, o, ai, aj, B, ak, C, D i
	var E, F, al, am, an, q, r, G, ao, ap, s, aq, ar, as, H, at i
	var au, av, aw, ax, c, t, K, ay, L, d, N, az, e, aA, f, g i
	var O, aB, aC, h, aD, l, aE, aF, aG, aH, P, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, Q, aT, aU j
	_, _, _, _, _, _ = S, V, am, ao, ar, aw
	w = 0
	R = m.G0
	b = R - 1136
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1132, 4))) = l0
	*I(p.Add(a, v(u(b))+1128)) = w
	*I(p.Add(a, v(u(b))+1124)) = w
	S = Fn2576(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = Fn4214(m, 0, b+1132, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = 0
	V = Fn2580(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = m.T0[l5].(func(*base.Module, i, i, i, i, i) i)(m, b+96, 1024, b+32, 0, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 527023, 136, 433288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 159, n, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = l0
	E = l1
	F = n
d:
	Fn4216(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = D
	r = E
	G = F
e:
	ao = Fn2576(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+1132)) = q
	s = Fn1085(m, 0, b+1132, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn2578(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if s == 0 {
		P = G
		goto f
	}
	H = b + 1124
	if H == 0 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = at
g:
	*I(p.Add(a, v(u(b))+92)) = 2
	au = *I(p.Add(a, v(u(b))+1124))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	aw = Fn4148(m, b+32, 50, av, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = b + 96
	t = b + 32
	K = 0
	if t == K {
		L = K
		goto h
	}
	ay = Fn9478(m, t)
	a = m.M
	L = ay
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = L
	*I(p.Add(a, v(u(c))+8)) = t
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 390063
	d = b + 12
	N = 831768
	az = Fn9478(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = az
	*I(p.Add(a, v(u(d))+8)) = N
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = 389963
	e = b + 28
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 4))) = aA
	f = b + 20
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 8))) = aL
	aM = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+116)) = aM
	g = b + 12
	O = 256934
	aB = Fn9478(m, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = aB
	*I(p.Add(a, v(u(g))+8)) = O
	*I(p.Add(a, v(u(g))+4)) = 4
	*I(p.Add(a, u(g))) = 384686
	aC = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 4))) = aC
	aN = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = aN
	aO = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+136)) = aO
	h = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = r
	*I(p.Add(a, v(u(h))+8)) = q
	*I(p.Add(a, v(u(h))+4)) = 5
	*I(p.Add(a, u(h))) = 538467
	aD = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+172)), 0, 4))) = aD
	aP = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+164)), 0, 8))) = aP
	aQ = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+156)) = aQ
	l = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l))+8)) = b + 92
	*I(p.Add(a, v(u(l))+4)) = 1
	*I(p.Add(a, u(l))) = 392301
	aE = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 4))) = aE
	aR = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+176)) = aS
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = Q
	aF = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+212)), 0, 4))) = aF
	aT = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+204)), 0, 8))) = aT
	aU = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+196)) = aU
	aG = m.T0[l3].(func(*base.Module, i, i) i)(m, b+96, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	P = aG
f:
	Fn1088(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(b))+1128))
	Fn3734(m, aJ, 527023, 189)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		m.G0 = b + 1136
		return P
	}
a:
	return 0
b:
	am = Fn2578(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = l0
	r = l1
	G = 1
	goto e
c:
	x = 0
	*I(p.Add(a, v(u(b))+92)) = x
	y = b + 1124
	z = b + 12
	if y == x {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ac
i:
	if z == 0 {
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ad
j:
	ae = *I(p.Add(a, v(u(b))+1124))
	af = *I(p.Add(a, v(u(b))+32))
	A = *I(p.Add(a, v(u(b))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ah = *I(p.Add(a, u(A)))
	o = Fn4244(m, ae, b+96, af, ag, ah, b+1128, b+92, 0, l7, l8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+1124)) = 0
	aj = *I(p.Add(a, v(u(b))+1128))
	if o != 0 {
		goto k
	}
	B = l0
l:
	ak = *I(p.Add(a, v(u(b))+92))
	if o != 0 {
		goto m
	}
	C = l1
n:
	D = B
	E = C
	F = base.B2i32(o != 0)
	goto d
k:
	B = aj
	goto l
m:
	C = ak
	goto n
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, aI, c, aJ, aa, aK, aL, ab, aM, aN, ac, aO, aP, ad, aQ i
	var aR, ae, aS, aT, af, ag, y, z, ah, ai, aj, ak, al, am, aU, aV i
	var aW, an, aX, aY, aZ, a0, a1, a2, a3, a4, l, a5, a6, d, A, a7 i
	var C, D, ao, a8, ap, aq, ar, E, F, a9, G, as, K, q, ba, r i
	var at, L, au, av, n, e, N, o, bb, bc, f, O, bd, P, Q, aw i
	var be, ax, ay, az, R, S, bf, T, aA, U, s, bg, g, bh, aB, aC i
	var V, W, aD, aE, t, X, aF, Y, bi, aG, bj, bk, bl, bm, bn, bo i
	var bp, bq, br, bs, Z i
	var w, x j
	_, _, _, _, _, _ = aX, a2, a5, bb, bh, bk
	aH = m.G0
	b = aH - 208
	m.G0 = b
	switch l0 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	bl = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+28)), 0, 4))) = 5
k:
	Z = 0
c:
	m.G0 = b + 208
	return Z
d:
	bs = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+28)), 0, 4))) = 51
	goto k
i:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = bp
	*I(p.Add(a, v(u(b))+8)) = bo
	*I(p.Add(a, v(u(b))+4)) = bn
	*I(p.Add(a, u(b))) = bm
	bq = Fn9423(m, l2, l3, 494107, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if u(bq) < u(l3) {
		Z = l2
		goto c
	}
	goto d
j:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))))
	c = 8
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	aa = aI<<(uint(c)%32) | aJ
	aK = i(*B(p.Add(a, v(u(l1))+8)))
	aL = i(*B(p.Add(a, v(u(l1))+9)))
	ab = aK<<(uint(c)%32) | aL
	aM = i(*B(p.Add(a, v(u(l1))+6)))
	aN = i(*B(p.Add(a, v(u(l1))+7)))
	ac = aM<<(uint(c)%32) | aN
	aO = i(*B(p.Add(a, v(u(l1))+4)))
	aP = i(*B(p.Add(a, v(u(l1))+5)))
	ad = aO<<(uint(c)%32) | aP
	aQ = i(*B(p.Add(a, v(u(l1))+2)))
	aR = i(*B(p.Add(a, v(u(l1))+3)))
	ae = aQ<<(uint(c)%32) | aR
	aS = i(*B(p.Add(a, u(l1))))
	aT = i(*B(p.Add(a, v(u(l1))+1)))
	af = aS<<(uint(c)%32) | aT
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	y = l1
	z = 9720556
	ah = 12
l:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ai != aj {
		goto m
	}
	ak = 1
	al = ah + -1
	if al != 0 {
		y = y + ak
		z = z + ak
		ah = al
		goto l
	}
	am = 0
n:
	if am == 0 {
		goto o
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	aV = i(*B(p.Add(a, v(u(l1))+14)))
	aW = i(*B(p.Add(a, v(u(l1))+13)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = ab
	an = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = aW | ag<<(uint(an)%32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 4))) = aU | aV<<(uint(an)%32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = ac
	*I(p.Add(a, v(u(b))+72)) = ad
	*I(p.Add(a, v(u(b))+68)) = ae
	*I(p.Add(a, v(u(b))+64)) = af
	aX = Fn9423(m, b+96, 100, 40160, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
p:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 1))))
	if a4 == 0 {
		goto b
	}
	l = b + 96
	a5 = 1078049
	a6 = m.G0
	d = a6 - 32
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = w
	*J(p.Add(a, u(d))) = w
	A = i(*B(p.Add(a, base.MemoryEA(m, 1078049, 0, 1))))
	if A != 0 {
		goto q
	}
	r = 0
e:
	at = 2
	if at < r {
		goto r
	}
	L = at
s:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 97, 1))))
	if au != 0 {
		goto t
	}
	t = L
	X = 0
	aF = 2
u:
	if t < 4 {
		goto b
	}
	Y = b + 96 + X
	bi = 14906
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))) = h(bi)
	aG = aF - (t + X)
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, Y+2, Y+t, aG)
b:
	bj = Fn9478(m, b+96)
	a = m.M
	if u(l3) <= u(bj) {
		goto d
	}
	bk = Fn9465(m, l2, b+96)
	a = m.M
	Z = l2
	goto c
o:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = a0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = ac
	*I(p.Add(a, v(u(b))+24)) = ad
	*I(p.Add(a, v(u(b))+20)) = ae
	*I(p.Add(a, v(u(b))+16)) = af
	a2 = Fn9423(m, b+96, 100, 494089, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto p
m:
	am = ai - aj
	goto n
a:
	return 0
q:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, 1078049, 1, 1))))
	if a7 == 0 {
		goto v
	}
	C = 1078050
	D = A
w:
	ao = d + i(u(D)>>3)&28
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ao))) = i(j(a8) | j(ap<<(uint(D)%32)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aq != 0 {
		C = C + ap
		D = aq
		goto w
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ar == 0 {
		K = l
		goto f
	}
	E = l
	F = ar
x:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(F)>>3)&28)), 0, 4)))
	if i(u(a9)>>(uint(F)%32))&1 == 0 {
		K = E
		goto f
	}
	G = E + 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if as != 0 {
		E = G
		F = as
		goto x
	}
	K = G
f:
	r = K - l
	goto e
v:
	q = 0
y:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 1))))
	if ba == A {
		q = q + 1
		goto y
	}
	r = q + 0
	goto e
r:
	L = r
	goto s
t:
	av = au
	n = 2
	e = L
	N = 0
z:
	if av&255 != 58 {
		V = e
		W = N
		goto A
	}
	o = b + 96 + n + -1
	bb = 1078049
	bc = m.G0
	f = bc - 32
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = x
	*J(p.Add(a, u(f))) = x
	O = i(*B(p.Add(a, k[1])))
	if O != 0 {
		goto B
	}
	g = 0
g:
	bh = base.B2i32(e < g)
	if e < g {
		goto C
	}
	aB = e
D:
	if e < g {
		goto E
	}
	aC = N
F:
	V = aB
	W = aC
A:
	aD = n + 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+96+n)), 0, 1))))
	if aE != 0 {
		av = aE
		n = aD
		e = V
		N = W
		goto z
	}
	t = V
	X = W
	aF = aD
	goto u
B:
	bd = i(*B(p.Add(a, base.MemoryEA(m, 1078049, 1, 1))))
	if bd == 0 {
		goto G
	}
	P = 1078050
	Q = O
H:
	aw = f + i(u(Q)>>3)&28
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = 1
	*I(p.Add(a, u(aw))) = i(j(be) | j(ax<<(uint(Q)%32)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ay != 0 {
		P = P + ax
		Q = ay
		goto H
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if az == 0 {
		U = o
		goto h
	}
	R = o
	S = az
I:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(S)>>3)&28)), 0, 4)))
	if i(u(bf)>>(uint(S)%32))&1 == 0 {
		U = R
		goto h
	}
	T = R + 1
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aA != 0 {
		R = T
		S = aA
		goto I
	}
	U = T
h:
	g = U - o
	goto g
G:
	s = 0
J:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+s)), 0, 1))))
	if bg == O {
		s = s + 1
		goto J
	}
	g = s + 0
	goto g
C:
	aB = g
	goto D
E:
	aC = n + -1
	goto F
}
func Fn9880(m *base.Module, l0 int32) float64 {
	a := m.M
	var G, w, e, H, K, L, N, O, P, Q, R, S, n, q, aE, r d
	var T, aF, x, aG, y, g, h, b, U, k, z, l, A, c, V, aH i
	var aI, aJ, aK, W, X, Y, aL, Z, aM, aa, aN, ab, B, ac, aO, ad i
	var ae, aP, af, aQ, ag, ah, o, ai, s, aj, t i
	var ak, al, C, am j
	var aR, an, ao, ap, D, aq, ar, as, at, au, av, aw, E, ax, ay, az f
	var aA, aB, aC, aD f
	G = d(-1)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 96, 8)))
	if ak == 0 {
		r = G
		goto b
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	C = 0
	x = 0
e:
	if base.I32_wrap_i64(j(v(al)>>(uint(C)%64)))&1 != 0 {
		goto f
	}
	am = C + 1
	if am != 64 {
		C = am
		x = x + 1
		goto e
	}
	r = G
b:
	return r
f:
	w = base.F64_convert_i64_u(ak)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 160, 4)))
	y = x
	e = d(-1)
	g = 0
	h = -1
g:
	b = aG + y*112
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if U == 0 {
		n = e
		o = g
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	z = 0
	l = z
	A = z
	c = z
h:
	if k == 0 {
		goto i
	}
	aR = *F(p.Add(a, base.MemoryEA(m, v(u(k+c)), 0, 4)))
	if base.F32_ne(aR, f(-1)) != 0 {
		goto j
	}
i:
	V = *I(p.Add(a, v(u(b))+60))
	if V == 0 {
		n = e
		o = g
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(V+c)), 0, 4)))
	if aH == 0 {
		n = e
		o = g
		goto a
	}
j:
	aI = *I(p.Add(a, v(u(b))+52))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+A)), 0, 4)))
	if l0 != aJ {
		goto c
	}
	if l != 0 {
		goto k
	}
	an = *F(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if base.F32_ne(an, f(-1)) != 0 {
		ap = an
		goto l
	}
	aK = *I(p.Add(a, v(u(b))+60))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if W != 0 {
		goto m
	}
	ao = f(-1)
n:
	ap = ao
l:
	H = base.F64_div(base.F64_promote_f32(ap), w)
	K = d(1)
	if base.F64_lt(H, K) != 0 {
		goto o
	}
	L = K
p:
	return L
q:
	switch s {
	case 0:
		r = d(-1)
		goto b
	case 1:
		goto r
	default:
	}
	aE = Fn9793(m, q, base.F64_div(d(0.5), base.F64_convert_i32_s(s)))
	a = m.M
	r = aE
	goto b
d:
	aj = y
s:
	t = aj + 1
	if 63 < u(t) {
		goto q
	}
	if j(v(al)>>(uint(base.I64_extend_i32_u(t))%64))&1 == 0 {
		aj = t
		goto s
	}
	y = t
	e = q
	g = s
	h = ai
	goto g
a:
	ai = h
	q = n
	s = o
	goto d
t:
	n = e
	o = g
	goto a
c:
	ah = l + 1
	if U != ah {
		l = ah
		A = A + 24
		c = c + 4
		goto h
	}
	goto t
k:
	if u(h) <= u(l) {
		goto u
	}
	X = k + c
	D = *F(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = base.F32_ne(D, f(-1))
	if Y != 0 {
		ar = D
		goto v
	}
	aL = *I(p.Add(a, v(u(b))+60))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aL+c)), 0, 4)))
	if Z != 0 {
		goto w
	}
	aq = f(-1)
x:
	ar = aq
v:
	as = *F(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 4)))
	if base.F32_ne(as, f(-1)) != 0 {
		au = as
		goto y
	}
	aM = *I(p.Add(a, v(u(b))+60))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aM+c+-4)), 0, 4)))
	if aa != 0 {
		goto z
	}
	at = f(-1)
A:
	au = at
y:
	if Y != 0 {
		aw = D
		goto B
	}
	aN = *I(p.Add(a, v(u(b))+60))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aN+c)), 0, 4)))
	if ab != 0 {
		goto C
	}
	av = f(-1)
D:
	aw = av
B:
	N = base.F64_div(base.F64_promote_f32(aw), w)
	O = d(1)
	if base.F64_lt(N, O) != 0 {
		goto E
	}
	P = O
F:
	ai = l
	q = base.F64_mul(base.F64_div(base.F64_promote_f32(ar), base.F64_promote_f32(au)), P)
	s = 1
	goto d
m:
	ao = base.F32_convert_i32_u(W)
	goto n
o:
	L = H
	goto p
u:
	if h != l {
		goto c
	}
	B = h << 2
	E = *F(p.Add(a, base.MemoryEA(m, v(u(k+B)), 0, 4)))
	ac = base.F32_ne(E, f(-1))
	if ac != 0 {
		ay = E
		goto G
	}
	aO = *I(p.Add(a, v(u(b))+60))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aO+B)), 0, 4)))
	if ad != 0 {
		goto H
	}
	ax = f(-1)
I:
	ay = ax
G:
	ae = (h + -1) << 2
	az = *F(p.Add(a, base.MemoryEA(m, v(u(k+ae)), 0, 4)))
	if base.F32_ne(az, f(-1)) != 0 {
		aB = az
		goto J
	}
	aP = *I(p.Add(a, v(u(b))+60))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aP+ae)), 0, 4)))
	if af != 0 {
		goto K
	}
	aA = f(-1)
L:
	aB = aA
J:
	if ac != 0 {
		aD = E
		goto M
	}
	aQ = *I(p.Add(a, v(u(b))+60))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+B)), 0, 4)))
	if ag != 0 {
		goto N
	}
	aC = f(-1)
O:
	aD = aC
M:
	Q = base.F64_div(base.F64_promote_f32(aD), w)
	R = d(1)
	if base.F64_lt(Q, R) != 0 {
		goto P
	}
	S = R
Q:
	n = base.F64_mul(e, base.F64_mul(base.F64_div(base.F64_promote_f32(ay), base.F64_promote_f32(aB)), S))
	o = g + 1
	goto a
w:
	aq = base.F32_convert_i32_u(Z)
	goto x
z:
	at = base.F32_convert_i32_u(aa)
	goto A
C:
	av = base.F32_convert_i32_u(ab)
	goto D
E:
	P = N
	goto F
H:
	ax = base.F32_convert_i32_u(ad)
	goto I
K:
	aA = base.F32_convert_i32_u(af)
	goto L
N:
	aC = base.F32_convert_i32_u(ag)
	goto O
P:
	S = Q
	goto Q
r:
	return base.F64_sqrt(q)
}
func Fn10575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, x, l, X, C, ak, al, am, c, g, r, an, D, ao, Y, E i
	var ap, aq, ar, as, at, F, Z, au, G, av, aw, ax, d, e, s, ay i
	var H, az, aa, K, aA, aB, aC, aD, aE, L, ab, aF, N, aG, aH, aI i
	var aJ, aK, n, ac, t, ad, ae, af, w, ag, o, aL, bd, be, aM, ah i
	var ai, A, aj, aN, aO, aP, aQ, y, bf, bg, aR, z, aS, aT, f i
	var O, aU, aV, bh, bi, bj, bk, h, aW, aX, P, bl, bm, bn, bo, Q j
	var aY, aZ, bp, bq, br, bs, bt, bu, bv, bw, R, bx, by, bz, bA, S j
	var a0, a1, bB, bC, bD, bE, k, a2, a3, T, bF, bG, bH, bI, U, a4 j
	var a5, bJ, bK, bL, bM, bN, bO, bP, bQ, V, bR, bS, bT, bU, W, a6 j
	var a7, bV, bW, bX, bY, q, a8, a9, bZ, b0, ba, bb, b1, b2 j
	bc = m.G0
	x = bc - 32
	m.G0 = x
	l = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		f = l
		goto c
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	default:
	}
	d = l0 + 16
	e = l0 + 32
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if s == ay {
		goto O
	}
	if s == 0 {
		goto P
	}
	if k < 0 {
		goto d
	}
P:
	a2 = *J(p.Add(a, u(l0)))
	if ay == 0 {
		goto w
	}
	if -1 < a2 {
		goto w
	}
	if s != 0 {
		goto d
	}
t:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if H == s {
		goto Q
	}
	if H == 0 {
		goto R
	}
	if T < 0 {
		goto g
	}
R:
	if s == 0 {
		goto x
	}
	if -1 < k {
		goto x
	}
	if H == 0 {
		goto h
	}
g:
	bF = *J(p.Add(a, u(l0)))
	bG = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l0))) = bG
	az = l0 + 8
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	aa = l0 + 24
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(az))) = bI
	*J(p.Add(a, u(d))) = bF
	*J(p.Add(a, u(aa))) = bH
	U = *J(p.Add(a, u(e)))
	K = i(*B(p.Add(a, v(u(e))+8)))
	aA = i(*B(p.Add(a, u(aa))))
	if K == aA {
		goto S
	}
	if K == 0 {
		goto T
	}
	if U < 0 {
		goto a
	}
T:
	a4 = *J(p.Add(a, u(d)))
	if aA == 0 {
		goto y
	}
	if -1 < a4 {
		goto y
	}
	if K == 0 {
		goto i
	}
a:
	aJ = l0 + 48
	if aJ == l1 {
		f = l
		goto c
	}
	aK = 0
	ac = aJ
	ad = e
	af = aK
	ag = aK
	n = ac
	t = ad
	ae = af
	w = ag
U:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))))
	if o == aL {
		goto V
	}
	if o == 0 {
		goto W
	}
	if q < 0 {
		z = w
		goto e
	}
W:
	a8 = *J(p.Add(a, u(t)))
	if aL == 0 {
		goto z
	}
	if -1 < a8 {
		goto z
	}
	if o == 0 {
		goto j
	}
	z = w
e:
	aS = 16
	aT = n + aS
	if aT != l1 {
		ac = aT
		ad = n
		af = ae + aS
		ag = z
		n = ac
		t = ad
		ae = af
		w = ag
		goto U
	}
	f = 1
c:
	m.G0 = x + 32
	return f
N:
	Fn10574(m, l0, l0+16, l0+32, l0+48, l1+-16)
	a = m.M
	f = l
	goto c
M:
	Fn10573(m, l0, l0+16, l0+32, l1+-16)
	a = m.M
	f = l
	goto c
L:
	c = l0 + 16
	g = l1 + -16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if r == an {
		goto X
	}
	if r == 0 {
		goto Y
	}
	if h < 0 {
		goto f
	}
Y:
	aW = *J(p.Add(a, u(l0)))
	if an == 0 {
		goto A
	}
	if -1 < aW {
		goto A
	}
	if r != 0 {
		goto f
	}
u:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if D == r {
		goto Z
	}
	if D == 0 {
		goto aa
	}
	if P < 0 {
		goto k
	}
aa:
	if r == 0 {
		goto B
	}
	if -1 < h {
		goto B
	}
	if D == 0 {
		goto l
	}
k:
	bl = *J(p.Add(a, u(l0)))
	bm = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = bm
	ao = l0 + 8
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	Y = l0 + 24
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, u(ao))) = bo
	*J(p.Add(a, u(c))) = bl
	*J(p.Add(a, u(Y))) = bn
	Q = *J(p.Add(a, u(g)))
	E = i(*B(p.Add(a, v(u(g))+8)))
	ap = i(*B(p.Add(a, u(Y))))
	if E == ap {
		goto ab
	}
	if E == 0 {
		goto ac
	}
	if Q < 0 {
		goto b
	}
ac:
	aY = *J(p.Add(a, u(c)))
	if ap == 0 {
		goto C
	}
	if -1 < aY {
		goto C
	}
	if E == 0 {
		goto m
	}
b:
	f = l
	goto c
K:
	X = l1 + -16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if C == ak {
		goto ad
	}
	if C == 0 {
		goto ae
	}
	if O < 0 {
		f = l
		goto c
	}
ae:
	aU = *J(p.Add(a, u(l0)))
	if ak == 0 {
		goto D
	}
	if -1 < aU {
		goto D
	}
	if C != 0 {
		f = l
		goto c
	}
v:
	bh = *J(p.Add(a, u(l0)))
	bi = *J(p.Add(a, u(X)))
	*J(p.Add(a, u(l0))) = bi
	al = l0 + 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	am = l1 + -8
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, u(al))) = bk
	*J(p.Add(a, u(X))) = bh
	*J(p.Add(a, u(am))) = bj
	f = l
	goto c
ad:
	aV = *J(p.Add(a, u(l0)))
	if C == 0 {
		goto af
	}
	if v(O) < v(aV) {
		goto v
	}
	f = l
	goto c
D:
	if O < aU {
		goto v
	}
	f = l
	goto c
af:
	if aV <= O {
		f = l
		goto c
	}
	goto v
f:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if F == r {
		goto ag
	}
	if F == 0 {
		goto ah
	}
	if R < 0 {
		goto b
	}
ah:
	if r == 0 {
		goto E
	}
	if -1 < h {
		goto E
	}
	if F == 0 {
		goto n
	}
	goto b
A:
	if aW <= h {
		goto f
	}
	goto u
X:
	aX = *J(p.Add(a, u(l0)))
	if r == 0 {
		goto ai
	}
	if v(aX) <= v(h) {
		goto f
	}
	goto u
ai:
	if h < aX {
		goto u
	}
	goto f
l:
	bt = *J(p.Add(a, u(l0)))
	bu = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(l0))) = bu
	as = l0 + 8
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	at = l1 + -8
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(as))) = bw
	*J(p.Add(a, u(g))) = bt
	*J(p.Add(a, u(at))) = bv
	goto b
B:
	if P < h {
		goto l
	}
	goto k
Z:
	if D == 0 {
		goto aj
	}
	if v(P) < v(h) {
		goto l
	}
	goto k
aj:
	if h <= P {
		goto k
	}
	goto l
m:
	bp = *J(p.Add(a, u(c)))
	bq = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(c))) = bq
	aq = l0 + 24
	br = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l1 + -8
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bs
	*J(p.Add(a, u(g))) = bp
	*J(p.Add(a, u(ar))) = br
	goto b
ab:
	aZ = *J(p.Add(a, u(c)))
	if E == 0 {
		goto ak
	}
	if v(Q) < v(aZ) {
		goto m
	}
	goto b
C:
	if Q < aY {
		goto m
	}
	goto b
ak:
	if aZ <= Q {
		goto b
	}
	goto m
n:
	bx = *J(p.Add(a, u(c)))
	by = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(c))) = by
	Z = l0 + 24
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	au = l1 + -8
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(Z))) = bA
	*J(p.Add(a, u(g))) = bx
	*J(p.Add(a, u(au))) = bz
	S = *J(p.Add(a, u(c)))
	G = i(*B(p.Add(a, u(Z))))
	av = i(*B(p.Add(a, v(u(l0))+8)))
	if G == av {
		goto al
	}
	if G == 0 {
		goto am
	}
	if S < 0 {
		goto b
	}
am:
	a0 = *J(p.Add(a, u(l0)))
	if av == 0 {
		goto F
	}
	if -1 < a0 {
		goto F
	}
	if G == 0 {
		goto o
	}
	goto b
ag:
	if F == 0 {
		goto an
	}
	if v(R) < v(h) {
		goto n
	}
	goto b
E:
	if R < h {
		goto n
	}
	goto b
an:
	if h <= R {
		goto b
	}
	goto n
o:
	bB = *J(p.Add(a, u(l0)))
	bC = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = bC
	aw = l0 + 8
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	ax = l0 + 24
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, u(aw))) = bE
	*J(p.Add(a, u(c))) = bB
	*J(p.Add(a, u(ax))) = bD
	goto b
al:
	a1 = *J(p.Add(a, u(l0)))
	if G == 0 {
		goto ao
	}
	if v(S) < v(a1) {
		goto o
	}
	goto b
F:
	if S < a0 {
		goto o
	}
	goto b
ao:
	if a1 <= S {
		goto b
	}
	goto o
d:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if L == s {
		goto ap
	}
	if L == 0 {
		goto aq
	}
	if V < 0 {
		goto a
	}
aq:
	if s == 0 {
		goto G
	}
	if -1 < k {
		goto G
	}
	if L == 0 {
		goto p
	}
	goto a
w:
	if a2 <= k {
		goto d
	}
	goto t
O:
	a3 = *J(p.Add(a, u(l0)))
	if s == 0 {
		goto ar
	}
	if v(a3) <= v(k) {
		goto d
	}
	goto t
ar:
	if k < a3 {
		goto t
	}
	goto d
h:
	bN = *J(p.Add(a, u(l0)))
	bO = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(l0))) = bO
	aD = l0 + 8
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	aE = l0 + 40
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, u(aD))) = bQ
	*J(p.Add(a, u(e))) = bN
	*J(p.Add(a, u(aE))) = bP
	goto a
x:
	if T < k {
		goto h
	}
	goto g
Q:
	if H == 0 {
		goto as
	}
	if v(T) < v(k) {
		goto h
	}
	goto g
as:
	if k <= T {
		goto g
	}
	goto h
i:
	bJ = *J(p.Add(a, u(d)))
	bK = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(d))) = bK
	aB = l0 + 24
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	aC = l0 + 40
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*J(p.Add(a, u(aB))) = bM
	*J(p.Add(a, u(e))) = bJ
	*J(p.Add(a, u(aC))) = bL
	goto a
S:
	a5 = *J(p.Add(a, u(d)))
	if K == 0 {
		goto at
	}
	if v(U) < v(a5) {
		goto i
	}
	goto a
y:
	if U < a4 {
		goto i
	}
	goto a
at:
	if a5 <= U {
		goto a
	}
	goto i
p:
	bR = *J(p.Add(a, u(d)))
	bS = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(d))) = bS
	ab = l0 + 24
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	aF = l0 + 40
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*J(p.Add(a, u(ab))) = bU
	*J(p.Add(a, u(e))) = bR
	*J(p.Add(a, u(aF))) = bT
	W = *J(p.Add(a, u(d)))
	N = i(*B(p.Add(a, u(ab))))
	aG = i(*B(p.Add(a, v(u(l0))+8)))
	if N == aG {
		goto au
	}
	if N == 0 {
		goto av
	}
	if W < 0 {
		goto a
	}
av:
	a6 = *J(p.Add(a, u(l0)))
	if aG == 0 {
		goto H
	}
	if -1 < a6 {
		goto H
	}
	if N == 0 {
		goto q
	}
	goto a
ap:
	if L == 0 {
		goto aw
	}
	if v(V) < v(k) {
		goto p
	}
	goto a
G:
	if V < k {
		goto p
	}
	goto a
aw:
	if k <= V {
		goto a
	}
	goto p
q:
	bV = *J(p.Add(a, u(l0)))
	bW = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l0))) = bW
	aH = l0 + 8
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	aI = l0 + 24
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, u(aH))) = bY
	*J(p.Add(a, u(d))) = bV
	*J(p.Add(a, u(aI))) = bX
	goto a
au:
	a7 = *J(p.Add(a, u(l0)))
	if N == 0 {
		goto ax
	}
	if v(W) < v(a7) {
		goto q
	}
	goto a
H:
	if W < a6 {
		goto q
	}
	goto a
ax:
	if a7 <= W {
		goto a
	}
	goto q
j:
	bZ = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(n))) = bZ
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 4)))
	aM = 8
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(t+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+aM)), 0, 8))) = b0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = be
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 4))) = bd
	ah = ae
	ai = t
ay:
	A = l0 + ah
	aj = A + 16
	aN = A + 32
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+24)), 0, 1))))
	if o == aO {
		goto az
	}
	if o&base.B2i32(q < 0) != 0 {
		y = aN
		goto I
	}
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	if aO == 0 {
		goto J
	}
	if -1 < ba {
		goto J
	}
	if o != 0 {
		goto r
	}
s:
	aP = -16
	b1 = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = b1
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(A+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+40)), 0, 8))) = b2
	aQ = ah + aP
	if aQ != -32 {
		ah = aQ
		ai = ai + aP
		goto ay
	}
	y = l0
I:
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 1))) = b(o)
	*J(p.Add(a, u(y))) = q
	bf = *I(p.Add(a, v(u(x))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 9, 4))) = bf
	bg = *I(p.Add(a, v(u(x))+11))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bg
	aR = w + 1
	if aR != 8 {
		z = aR
		goto e
	}
	f = base.B2i32(n+16 == l1)
	goto c
V:
	a9 = *J(p.Add(a, u(t)))
	if o == 0 {
		goto aA
	}
	if v(a9) <= v(q) {
		z = w
		goto e
	}
	goto j
z:
	if a8 <= q {
		z = w
		goto e
	}
	goto j
aA:
	if a9 <= q {
		z = w
		goto e
	}
	goto j
r:
	y = ai
	goto I
az:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	if o == 0 {
		goto aB
	}
	if v(bb) <= v(q) {
		goto r
	}
	goto s
J:
	if q < ba {
		goto s
	}
	goto r
aB:
	if bb <= q {
		goto r
	}
	goto s
	goto s
}
func Fn12401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, d, B, g, C, n, D, E, c, F, G, e, H, o i
	var K, q, h, L, r, N, O, P, k, Q, s, R, T, U, V, f i
	var W, t, X, w, l, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, x, y, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN j
	_, _, _ = H, T, W
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn11138(m, b+52, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	g = Fn12956(m, d, 1409169, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = g + 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = D
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = aE
	*J(p.Add(a, u(g))) = 0
	*I(p.Add(a, u(n))) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = Fn11138(m, b+40, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	H = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	o = c
j:
	K = *I(p.Add(a, v(u(c))+4))
	if e < 0 {
		goto k
	}
	q = e
l:
	h = Fn12956(m, b+64, o, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	r = h + 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = N
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aF
	*J(p.Add(a, u(h))) = 0
	*I(p.Add(a, u(r))) = 0
	if l4 == 0 {
		goto m
	}
	O = Fn11138(m, b+12, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	k = Fn12957(m, O, 0, 1409169, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = k + 8
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = R
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(b))+24)) = aG
	*J(p.Add(a, u(k))) = 0
	*I(p.Add(a, u(s))) = 0
n:
	V = *I(p.Add(a, v(u(b))+24))
	f = i(*S(p.Add(a, v(u(b))+35)))
	W = base.B2i32(f < 0)
	if f < 0 {
		goto o
	}
	t = b + 24
p:
	X = *I(p.Add(a, v(u(b))+28))
	if f < 0 {
		goto q
	}
	w = f
r:
	l = Fn12956(m, b+80, t, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto s
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l))) = 0
	x = 8
	y = l + x
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = ar
	as = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < as {
		goto t
	}
	at = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, at)
	a = m.M
t:
	if l4 == 0 {
		goto f
	}
	au = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < au {
		goto f
	}
	av = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, av)
	a = m.M
f:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < aw {
		goto u
	}
	ax = *I(p.Add(a, v(u(b))+80))
	Fn9058(m, ax)
	a = m.M
u:
	ay = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ay {
		goto v
	}
	az = *I(p.Add(a, u(c)))
	Fn9058(m, az)
	a = m.M
v:
	aA = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < aA {
		goto w
	}
	aB = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, aB)
	a = m.M
w:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aC {
		goto x
	}
	aD = *I(p.Add(a, u(d)))
	Fn9058(m, aD)
	a = m.M
x:
	m.G0 = b + 96
	return
b:
	ao = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ap {
		goto y
	}
	aq = *I(p.Add(a, u(d)))
	Fn9058(m, aq)
	a = m.M
y:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
h:
	return
c:
	al = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < am {
		goto z
	}
	an = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, an)
	a = m.M
z:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto b
d:
	ai = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aj {
		goto A
	}
	ak = *I(p.Add(a, u(c)))
	Fn9058(m, ak)
	a = m.M
A:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto c
i:
	o = G
	goto j
k:
	q = K
	goto l
e:
	af = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < ag {
		goto B
	}
	ah = *I(p.Add(a, v(u(b))+80))
	Fn9058(m, ah)
	a = m.M
B:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto d
a:
	ac = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l4 == 0 {
		goto g
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ad {
		goto g
	}
	ae = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, ae)
	a = m.M
g:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto e
m:
	T = Fn11138(m, b+24, 9359917)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
s:
	Z = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aa {
		goto C
	}
	ab = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ab)
	a = m.M
C:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
o:
	t = V
	goto p
q:
	w = X
	goto r
}
func Fn12413(m *base.Module, l0 int32) int64 {
	a := m.M
	var C, O, c, P, D, Q, R, l, T, V, W, f, X, e, Y, Z i
	var aa, ab, ac, ad, d, ae, af, n, E, ag, o, F, ah, q, G, h i
	var H, r, K, s, ai, t, w, aj, x, y, ak, al, am, an, ao, ap i
	var aq, g, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, L, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, N, aM i
	var z, aN, aO, aP, aQ, aR, aS, A j
	_, _, _, _ = am, ap, as, aJ
	C = 0
	z = 0
	O = m.G0
	c = O - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(C)
	*I(p.Add(a, v(u(c))+40)) = C
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = z
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 144, 4)))
	l = m.T0[R].(func(*base.Module, i, i) i)(m, D, c+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		A = z
		goto d
	}
	V = Fn11009(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = Fn11138(m, c+12, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = Fn46546(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto h
	}
	ad = *I(p.Add(a, u(f)))
	Fn9058(m, ad)
	a = m.M
h:
	if e != 0 {
		goto i
	}
	d = Fn9626(m, c+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	E = Fn64572(m, af, 65536, n, n)
	a = m.M
	if E == n {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 2
j:
	ag = *I(p.Add(a, u(d)))
	o = 0
	F = Fn64572(m, ag, 2, o, o)
	a = m.M
	if F == o {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 13320
k:
	ah = *I(p.Add(a, u(d)))
	q = 0
	G = Fn64572(m, ah, 128, q, q)
	a = m.M
	if G == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 9565
l:
	h = 29
m:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if H == 47 {
		goto e
	}
	if H == 92 {
		goto e
	}
	r = -1
	K = h + r
	if K != r {
		h = K
		goto m
	}
	s = r
n:
	ai = *I(p.Add(a, u(d)))
	t = 0
	w = Fn64572(m, ai, 64, t, t)
	a = m.M
	if w == t {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 28 - s
	*I(p.Add(a, u(w))) = s + 517869
o:
	aj = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, aj, 256, x, x)
	a = m.M
	if y == x {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 7
	*I(p.Add(a, u(y))) = 77422
p:
	ak = Fn11009(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	*I(p.Add(a, u(c))) = ak
	am = Fn9627(m, d, 13320, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	aJ = Fn9629(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	A = z
d:
	aL = i(*B(p.Add(a, v(u(c))+44)))
	if aL != 1 {
		goto q
	}
	N = 0
	*I(p.Add(a, v(u(c))+40)) = N
	*B(p.Add(a, v(u(c))+44)) = b(N)
	aM = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aM)
	a = m.M
q:
	m.G0 = c + 48
	return A
r:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aE {
		goto s
	}
	aF = *I(p.Add(a, u(g)))
	Fn9058(m, aF)
	a = m.M
s:
	aS = j(*U(p.Add(a, v(u(c))+8)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 4)))
	m.T0[aH].(func(*base.Module, i))(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	A = aS
	goto d
a:
	aB = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aC != 1 {
		goto t
	}
	L = 0
	*I(p.Add(a, v(u(c))+40)) = L
	*B(p.Add(a, v(u(c))+44)) = b(L)
	aD = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aD)
	a = m.M
t:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
c:
	return 0
g:
	Z = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto u
	}
	ab = *I(p.Add(a, u(f)))
	Fn9058(m, ab)
	a = m.M
u:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
b:
	ax = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto v
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 64, 4)))
	m.T0[az].(func(*base.Module, i))(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
v:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
i:
	*I(p.Add(a, v(u(c))+8)) = 0
	g = Fn11138(m, c+12, 480640)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn46405(m, e, g, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto w
	}
	goto r
e:
	s = h
	goto n
f:
	ao = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn9629(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
w:
	au = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < av {
		goto x
	}
	aw = *I(p.Add(a, u(g)))
	Fn9058(m, aw)
	a = m.M
x:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
	goto c
}
func Fn13316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, k, l, e, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, b i
	var bb, bc, bd, be j
	var bf, bg d
	_, _, _ = aC, aL, aV
	g = m.G0
	c = g - 48
	m.G0 = c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch h + -1 {
	case 0:
		goto d
	case 1, 12:
		goto e
	case 2, 8:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
	case 6, 11:
		goto i
	case 7:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	e = m.T0[l].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, l1, o, q, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = w
b:
	m.G0 = c + 48
	return b
c:
	a3 = m.G1
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+384)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8964, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 72, 4)))
	if a6 == 3 {
		b = 1
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 24, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b = a9
	goto b
l:
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 236, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if aX != 0 {
		goto c
	}
	aY = i(*B(p.Add(a, v(u(l0))+104)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 68, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i) i)(m, l1, c+8, aY)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = a1
	goto b
i:
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 232, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i) i)(m, l0, c+8, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if aN != 0 {
		goto c
	}
	aO = i(*B(p.Add(a, v(u(l0))+104)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 60, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, l1, c+8, aO)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = aR
	goto b
k:
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 232, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, l0, c+8, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if aE != 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 64, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, l1, c+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = aH
	goto b
h:
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 128, 4)))
	bg = m.T0[as].(func(*base.Module, i) d)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if au != 0 {
		goto c
	}
	av = i(*B(p.Add(a, v(u(l0))+104)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 56, 4)))
	ay = m.T0[ax].(func(*base.Module, i, d, i, i) i)(m, l1, bg, av, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = ay
	goto b
g:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 128, 4)))
	bf = m.T0[aj].(func(*base.Module, i) d)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if al != 0 {
		goto c
	}
	am = i(*B(p.Add(a, v(u(l0))+104)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	ap = m.T0[ao].(func(*base.Module, i, f, i, i) i)(m, l1, base.F32_demote_f64(bf), am, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = ap
	goto b
j:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 132, 4)))
	be = m.T0[aa].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if ac != 0 {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i, i) i)(m, l1, be, ad, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
	goto b
f:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	bd = m.T0[S].(func(*base.Module, i) j)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if U != 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 36, 4)))
	X = m.T0[W].(func(*base.Module, i, j, i) i)(m, l1, bd, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
	goto b
e:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 132, 4)))
	bc = m.T0[J].(func(*base.Module, i) j)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, l1, bc, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = P
	goto b
d:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	bb = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, l1, bb, 0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = F
		goto b
	}
a:
	return 0
}
func Fn15147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var at, g, c, au, av, P, aw, ax, Q, ay, az, aA, aB, b, aC, aD i
	var aE, aF, aG, aH, aI, r, aJ, R, aK, T, aL, aM, C, aN, l, aO i
	var d, U, aP, s, aQ, V, W, f, n, aR, D, t, X, aS, E, F i
	var aT, G, Y, aU, Z, aV, aa, aW, ab, ac, w, x, ad, aX, H, J i
	var aY, K, ae, aZ, af, a0, ag, a1, ah, ai, L, N, y, e, o, h i
	var aj, ak, al, a2, a3, a4, a5, am, an, a6, O, a7, a8, a9, ba, bb i
	var bc, bd, z, be, ao, bf, bg, bh, bi, A, ap, bj, aq, ar, bk, bl i
	var as, bm, k, bn, bo, q, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz j
	_, _, _, _ = aA, aF, aJ, aL
	at = m.G0
	g = at - 32
	m.G0 = g
	c = Fn9646(m, g+20, l5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	if l7 == 0 {
		goto l
	}
	av = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ax < av {
		goto m
	}
	Q = c
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, P, Q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
l:
	b = Fn9646(m, g+8, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	Fn7959(m, b, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9478(m, l3)
	a = m.M
	aF = Fn7953(m, b, l3, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn7959(m, b, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aJ = base.B2i32(r < 0)
	if r < 0 {
		goto o
	}
	R = c
p:
	aK = *I(p.Add(a, v(u(c))+4))
	if r < 0 {
		goto q
	}
	T = r
r:
	aL = Fn7953(m, b, R, T)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	C = 0
	Fn7959(m, b, C)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = Fn12247(m, l0, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto d
	}
	U = base.I32_popcnt(d)
	if 1 < u(U) {
		goto s
	}
	s = (d + -1) & l
h:
	aQ = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+s<<2)), 0, 4)))
	if V == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if W == 0 {
		goto d
	}
	f = W
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if l == n {
		goto u
	}
	if 1 < u(U) {
		goto v
	}
	D = n & (d + -1)
i:
	if D != s {
		goto d
	}
w:
	ai = *I(p.Add(a, u(f)))
	if ai != 0 {
		f = ai
		goto t
	}
d:
	L = 0
	N = C
j:
	y = L
	e = 0
x:
	if y != N {
		goto y
	}
	O = e
k:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < a7 {
		goto z
	}
	a8 = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
z:
	ba = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ba {
		goto A
	}
	bb = *I(p.Add(a, u(c)))
	bc = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
A:
	m.G0 = g + 32
	return O
g:
	return 0
f:
	bu = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bv {
		goto B
	}
	bw = *I(p.Add(a, u(c)))
	bx = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto g
m:
	Q = aw
	goto n
a:
	bq = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < br {
		goto C
	}
	bs = *I(p.Add(a, u(b)))
	bt = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto f
o:
	R = aI
	goto p
q:
	T = aK
	goto r
s:
	if u(l) < u(d) {
		s = l
		goto h
	}
	aP = base.I32_rem_u_s(l, d)
	s = aP
	goto h
u:
	t = f + 8
	X = 0
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if E < X {
		goto D
	}
	F = E
E:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if G < 0 {
		goto F
	}
	Y = G
G:
	if F != Y {
		ab = X
		goto H
	}
	aU = *I(p.Add(a, u(t)))
	if E < 0 {
		goto I
	}
	Z = t
J:
	aV = *I(p.Add(a, u(b)))
	if G < 0 {
		goto K
	}
	aa = b
L:
	aW = Fn9463(m, Z, aa, F)
	a = m.M
	ab = base.B2i32(aW == 0)
H:
	if ab == 0 {
		goto w
	}
	ac = f
M:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if w == 0 {
		L = f
		N = C
		goto j
	}
	x = w + 8
	ad = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if H < ad {
		goto N
	}
	J = H
O:
	aY = *I(p.Add(a, v(u(b))+4))
	K = i(*S(p.Add(a, v(u(b))+11)))
	if K < 0 {
		goto P
	}
	ae = K
Q:
	if J != ae {
		ah = ad
		goto R
	}
	aZ = *I(p.Add(a, u(x)))
	if H < 0 {
		goto S
	}
	af = x
T:
	a0 = *I(p.Add(a, u(b)))
	if K < 0 {
		goto U
	}
	ag = b
V:
	a1 = Fn9463(m, af, ag, J)
	a = m.M
	ah = base.B2i32(a1 == 0)
R:
	if ah != 0 {
		ac = w
		goto M
	}
	L = f
	N = w
	goto j
v:
	if u(n) < u(d) {
		D = n
		goto i
	}
	aR = base.I32_rem_u_s(n, d)
	D = aR
	goto i
D:
	F = aS
	goto E
F:
	Y = aT
	goto G
I:
	Z = aU
	goto J
K:
	aa = aV
	goto L
N:
	J = aX
	goto O
P:
	ae = aY
	goto Q
S:
	af = aZ
	goto T
U:
	ag = a0
	goto V
b:
	bp = *I(p.Add(a, u(y)))
	y = bp
	e = q
	goto x
W:
	bd = m.G0
	z = bd - 16
	m.G0 = z
	if l2 == 0 {
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if be == 0 {
		goto e
	}
	ao = Fn15750(m, l2, z+12)
	a = m.M
	if ao == 0 {
		goto e
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if bf != 0 {
		goto e
	}
	bg = *I(p.Add(a, v(u(h))+12))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	bi = *I(p.Add(a, v(u(h))+8))
	k = base.B2i32(bg&bh == bi)
c:
	m.G0 = z + 16
	if k == 0 {
		q = e
		goto b
	}
	if e == 0 {
		goto X
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if u(bo) <= u(bn) {
		q = e
		goto b
	}
X:
	q = o
	goto b
y:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	h = o + 4
	if l6 == 0 {
		goto W
	}
	if l1 == 0 {
		goto Y
	}
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ak != 0 {
		goto Z
	}
	al = 9359917
aa:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 32, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, aj, l1, al)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		O = o
		goto k
	}
Y:
	if l2 == 0 {
		q = e
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if am != 0 {
		goto ab
	}
	an = 9359917
ac:
	a6 = Fn9471(m, l2, an)
	a = m.M
	if a6 != 0 {
		q = e
		goto b
	}
	O = o
	goto k
Z:
	al = ak
	goto aa
ab:
	an = am
	goto ac
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 0 {
		k = 1
		goto c
	}
	if l1 == 0 {
		goto ad
	}
	ap = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aq = Fn15753(m, bj, l1, A)
	a = m.M
	ar = base.B2i32(aq == ap)
	if aq == ap {
		k = ar
		goto c
	}
	if l2 == 0 {
		k = ar
		goto c
	}
ae:
	bk = Fn9478(m, l2)
	a = m.M
	bl = Fn9478(m, A)
	a = m.M
	as = 0
	bm = Fn52146(m, l2, bk, A, bl, as, 92, 95, 37)
	a = m.M
	k = base.B2i32(bm == as)
	goto c
ad:
	if l2 != 0 {
		goto ae
	}
	k = 0
	goto c
}
func Fn15313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, d, h, ag, n, aZ, o, a0, ah, a1, q, a2, ai, a3, r, a4 i
	var s, N, O, P, Q, aj, ak, al, am, an, t, ao, ap, a5, aq, a6 i
	var a7, ar, a8, as, at, au, k, R, c, T, U, V, W, X, a9, w i
	var ba, av, bb, x, bc, aw, bd, y, be, z, Y, Z, aa, ab, ax, ay i
	var az, aA, aB, A, aC, aD, aE, aF, C, bf, D, bg, E, aG, F, f i
	var l, G, bh, bi, bj, bk, aH, bl, aI, aJ, bm, H, bn, aK, bo, K i
	var ac, ad, ae, af, aL, aM, aN, aO, aP, L, aQ, g, bp, bq, br, aR i
	var aS, aT, aU, aV, aW, e i
	var bs, bt, bu, aX, bv, bw, bx j
	_, _, _, _, _, _ = a0, a2, ba, bc, bg, bn
	aY = m.G0
	d = aY - 32
	m.G0 = d
	h = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		e = h
		goto a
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
	as = l0 + 32
	Fn15312(m, l0, l0+16, as)
	a = m.M
	at = l0 + 48
	if at == l1 {
		e = h
		goto a
	}
	au = 0
	R = as
	T = at
	V = au
	X = au
	k = R
	c = T
	U = V
	W = X
j:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ba = base.B2i32(w < 0)
	if w < 0 {
		goto k
	}
	av = c
l:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	bc = base.B2i32(x < 0)
	if x < 0 {
		goto m
	}
	aw = k
n:
	bd = *I(p.Add(a, v(u(k))+4))
	if x < 0 {
		goto o
	}
	y = x
p:
	be = *I(p.Add(a, v(u(c))+4))
	if w < 0 {
		goto q
	}
	z = w
r:
	if u(y) < u(z) {
		goto s
	}
	Y = z
t:
	Z = 0
	if Y == Z {
		A = Z
		goto b
	}
	aa = av
	ab = aw
	ax = Y
u:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if ay != az {
		goto v
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		aa = aa + aA
		ab = ab + aA
		ax = aB
		goto u
	}
	A = Z
b:
	if A != 0 {
		goto w
	}
	aC = base.B2i32(u(z) <= u(y))
x:
	if aC != 1 {
		aU = W
		goto c
	}
	aD = 8
	aE = d + aD
	aF = c + aD
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = bu
	aX = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(c))) = 0
	C = 0
	*I(p.Add(a, u(aF))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aX
	bf = *I(p.Add(a, v(u(d))+4))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	bg = base.B2i32(D < C)
	if D < C {
		goto y
	}
	E = D
z:
	if D < C {
		goto A
	}
	aG = d
B:
	F = U
C:
	f = l0 + F
	l = f + 48
	G = f + 32
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bh {
		goto D
	}
	bi = *I(p.Add(a, u(l)))
	bj = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
D:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(l))) = bv
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 4))) = bk
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))) = b(aH)
	*B(p.Add(a, u(G))) = b(aH)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = bl
	if F != -32 {
		goto E
	}
	g = l0
F:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bp {
		goto G
	}
	bq = *I(p.Add(a, u(g)))
	br = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
G:
	bw = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(g))) = bw
	aR = 8
	bx = *J(p.Add(a, u(aE)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aR)), 0, 8))) = bx
	aS = 0
	*B(p.Add(a, u(d))) = b(aS)
	*B(p.Add(a, v(u(d))+11)) = b(aS)
	aT = W + 1
	if aT != aR {
		aU = aT
		goto c
	}
	e = base.B2i32(c+16 == l1)
a:
	m.G0 = d + 32
	return e
i:
	Fn15310(m, l0, l0+16, l0+32, l0+48, l1+-16)
	a = m.M
	e = h
	goto a
h:
	Fn15309(m, l0, l0+16, l0+32, l1+-16)
	a = m.M
	e = h
	goto a
g:
	Fn15312(m, l0, l0+16, l1+-16)
	a = m.M
	e = h
	goto a
f:
	ag = 1
	n = l1 + -16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1+-5)), 0, 1))))
	a0 = base.B2i32(o < 0)
	if o < 0 {
		goto H
	}
	ah = n
I:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	a2 = base.B2i32(q < 0)
	if q < 0 {
		goto J
	}
	ai = l0
K:
	a3 = *I(p.Add(a, v(u(l0))+4))
	if q < 0 {
		goto L
	}
	r = q
M:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 4)))
	if o < 0 {
		goto N
	}
	s = o
O:
	if u(r) < u(s) {
		goto P
	}
	N = s
Q:
	O = 0
	if N == O {
		t = O
		goto d
	}
	P = ah
	Q = ai
	aj = N
R:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ak != al {
		goto S
	}
	am = 1
	an = aj + -1
	if an != 0 {
		P = P + am
		Q = Q + am
		aj = an
		goto R
	}
	t = O
d:
	if t != 0 {
		goto T
	}
	ao = base.B2i32(u(s) <= u(r))
U:
	if ao != 1 {
		e = ag
		goto a
	}
	bs = *J(p.Add(a, u(l0)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l0))) = bt
	ap = l0 + 8
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = l1 + -8
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(ap))) = a6
	*J(p.Add(a, u(n))) = bs
	*I(p.Add(a, u(aq))) = a5
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ar = l1 + -4
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = a8
	*I(p.Add(a, u(ar))) = a7
	e = ag
	goto a
H:
	ah = aZ
	goto I
J:
	ai = a1
	goto K
L:
	r = a3
	goto M
N:
	s = a4
	goto O
P:
	N = r
	goto Q
S:
	t = ak - al
	goto d
T:
	ao = base.B2i32(t < 1)
	goto U
V:
	e = 1
	goto a
c:
	aV = 16
	aW = c + aV
	if aW != l1 {
		R = c
		T = aW
		V = U + aV
		X = aU
		k = R
		c = T
		U = V
		W = X
		goto j
	}
	goto V
k:
	av = a9
	goto l
m:
	aw = bb
	goto n
o:
	y = bd
	goto p
q:
	z = be
	goto r
s:
	Y = y
	goto t
v:
	A = ay - az
	goto b
w:
	aC = base.B2i32(A < 1)
	goto x
y:
	E = bf
	goto z
A:
	aG = base.I32_wrap_i64(aX)
	goto B
W:
	g = l0 + aI + 48
	goto F
E:
	aI = F + -16
	aJ = f + 16
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+27)), 0, 1))))
	bn = base.B2i32(H < 0)
	if H < 0 {
		goto X
	}
	aK = aJ
Y:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4)))
	if H < 0 {
		goto Z
	}
	K = H
aa:
	if u(K) < u(E) {
		goto ab
	}
	ac = E
ac:
	ad = 0
	if ac == ad {
		L = ad
		goto e
	}
	ae = aG
	af = aK
	aL = ac
ad:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aM != aN {
		goto ae
	}
	aO = 1
	aP = aL + -1
	if aP != 0 {
		ae = ae + aO
		af = af + aO
		aL = aP
		goto ad
	}
	L = ad
e:
	if L != 0 {
		goto af
	}
	aQ = base.B2i32(u(E) <= u(K))
ag:
	if aQ != 0 {
		F = aI
		goto C
	}
	goto W
X:
	aK = bm
	goto Y
Z:
	K = bo
	goto aa
ab:
	ac = K
	goto ac
ae:
	L = aM - aN
	goto e
af:
	aQ = base.B2i32(L < 1)
	goto ag
}
func Fn16144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, n, e, r, f, d, s, t, w, x, y, g, z, A, C i
	var D, E, F, G, H, J, K, L, N, O, P, h, Q, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, l, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, o i
	var aJ, aK, aL, aM, aN j
	_, _ = aB, aH
	q = m.G0
	c = q - 64
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n != 14814388 {
		goto d
	}
	o = 0
e:
	m.G0 = c + 64
	return o
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = e
	base.MemoryFill(m, c+20, i(0), i(40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = r
	*I(p.Add(a, v(u(e))+184)) = c + 16
	f = n
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == 0 {
		goto b
	}
	s = 0
	*B(p.Add(a, v(u(c))+15)) = b(s)
	t = *I(p.Add(a, v(u(l0))+1028))
	w = Fn47024(m, t, d, c+15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(c))+15)))
	if y != 1 {
		goto g
	}
	g = Fn9646(m, c, 78628)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn16146(m, l0, d, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	H = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < H {
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
i:
	if A != 0 {
		goto b
	}
g:
	L = *I(p.Add(a, v(u(l0))+1028))
	N = Fn47001(m, L, d, c+15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = i(*B(p.Add(a, v(u(c))+15)))
	if P != 1 {
		goto j
	}
	h = Fn9646(m, c, 42191)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn16146(m, l0, d, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	Y = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	if R != 0 {
		goto b
	}
j:
	ab = *I(p.Add(a, v(u(l0))+1028))
	ac = Fn47049(m, ab, d, c+15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	ae = i(*B(p.Add(a, v(u(c))+15)))
	if ae != 1 {
		goto m
	}
	k = Fn9646(m, c, 394282)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn16146(m, l0, d, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto n
	}
	am = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < am {
		goto o
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ao = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
o:
	if ag != 0 {
		goto b
	}
m:
	ap = *I(p.Add(a, v(u(l0))+1028))
	aq = Fn46830(m, ap, d, c+15)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	as = i(*B(p.Add(a, v(u(c))+15)))
	if as != 1 {
		goto p
	}
	l = Fn9646(m, c, 233568)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn16146(m, l0, d, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto q
	}
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		goto r
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
r:
	if au != 0 {
		goto b
	}
p:
	aG = *I(p.Add(a, u(f)))
	f = aG
	goto f
b:
	aH = Fn46843(m, c+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	o = base.B2i32(d != 0)
	goto e
a:
	aA = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn46843(m, c+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
c:
	return 0
h:
	D = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto s
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
k:
	U = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < V {
		goto t
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
n:
	ai = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aj {
		goto u
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	al = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
q:
	aw = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ax {
		goto v
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	az = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
}
func Fn16148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, S, d, c, j, T, U, V, o, q, r, s, l, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var t, w, ap, aq, x, ar, e, as, at, y, au, z, n, av, aw, A i
	var ax, ay, az, aA, aB, C, aC, aD, D, aE, aF, aG, E, aH, aI, aJ i
	var aK, aL, aM, aN, aO, F, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var G, aZ, a0, a1, J, a2, f, K, L, N, a3, a4, a5, g, O, a6 i
	var P, a7, Q, a8, a9, ba, R i
	_, _, _, _ = af, am, aM, aU
	h = 0
	S = m.G0
	d = S - 3088
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 10900, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(h)
	j = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = j
	*I(p.Add(a, v(u(d))+8)) = l0
	*B(p.Add(a, v(u(d))+4)) = b(j)
	*I(p.Add(a, u(d))) = 9969820
	if c == h {
		R = h
		goto h
	}
	T = Fn28112(m, d, l0, c, 9975160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		g = j
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = V + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = o
	*I(p.Add(a, v(u(c))+340)) = o
	q = *I(p.Add(a, v(u(c))+48))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	l = *I(p.Add(a, v(u(c))+4))
	if l == 0 {
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if W&1 == 0 {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 152, 4)))
	m.T0[Y].(func(*base.Module, i))(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, s, aa, ab, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aj = *I(p.Add(a, k[3]))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 24, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, r, ah, ai, aj)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(c))+56))
	t = *I(p.Add(a, v(u(c))+160))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 38, 2))))
	aq = i(*H(p.Add(a, v(u(w))+14)))
	x = ap + aq
	Fn16211(m, d+16, ao, t, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 468, 4)))
	y = m.T0[at].(func(*base.Module, i, i, i) i)(m, e, 0, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = z
	*B(p.Add(a, v(u(e))+177)) = b(z)
	L = y
j:
	N = *I(p.Add(a, v(u(c))+4))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 48, 4)))
	m.T0[a4].(func(*base.Module, i, i, i))(m, N, L, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = 1
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 288, 4)))
	if a6 == 0 {
		goto f
	}
	P = Fn14703(m, O)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if P == 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(c))+4))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 48, 4)))
	m.T0[a9].(func(*base.Module, i, i, i))(m, Q, P, 64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	R = g
h:
	m.G0 = d + 3088
	return R
a:
	return 0
i:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = n
	*B(p.Add(a, v(u(e))+177)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4))) = 1
	av = *I(p.Add(a, v(u(c))+4))
	aw = *I(p.Add(a, v(u(c))+56))
	A = Fn14719(m, av, aw, d+16, 3, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if A != 0 {
		f = A
		goto c
	}
k:
	ay = i(*B(p.Add(a, u(l5))))
	if ay != 0 {
		goto g
	}
	az = 1
	*B(p.Add(a, u(l5))) = b(az)
	if l2|base.B2i32(l4 != 0) != 0 {
		goto g
	}
	g = 0
	goto b
c:
	K = 0
	if f == 120 {
		g = K
		goto b
	}
	if f == 137 {
		g = K
		goto b
	}
	L = f
	goto j
l:
	f = J
	goto c
g:
	if l2 == 0 {
		goto m
	}
	aA = *I(p.Add(a, v(u(c))+4))
	aB = *I(p.Add(a, v(u(c))+56))
	C = Fn14822(m, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto c
	}
d:
	a0 = *I(p.Add(a, v(u(c))+4))
	a1 = *I(p.Add(a, v(u(c))+56))
	J = Fn14724(m, a0, a1, d+16, x)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if J == 0 {
		goto k
	}
	goto l
m:
	if l4 == 0 {
		goto d
	}
	aD = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 304, 4)))
	if D == 0 {
		goto n
	}
	aE = *I(p.Add(a, v(u(c))+60))
	aF = *I(p.Add(a, v(u(c))+56))
	base.MemoryCopy(m, aE, aF, D)
n:
	aG = *I(p.Add(a, v(u(c))+48))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aJ = *I(p.Add(a, k[3]))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 24, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i) i)(m, E, aH, aI, aJ)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+48))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	aR = *I(p.Add(a, k[3]))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 24, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i, i) i)(m, F, aP, aQ, aR)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(c))+4))
	aX = *I(p.Add(a, v(u(c))+60))
	aY = *I(p.Add(a, v(u(c))+56))
	G = Fn14821(m, aW, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if G != 0 {
		f = G
		goto c
	}
	goto d
	goto d
}
func Fn16400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, ak, b, al, am, E, an, ao, o, ap, aq, q, r, h, F, s i
	var ar, G, as, H, J, at, au, av, aw, K, ax, f, ay, L, az, N i
	var O, P, aA, aB, t, j, Q, w, aC, R, aD, T, U, aE, aF, aG i
	var aH, V, aI, g, aJ, aK, x, W, y, aL, X, aM, aN, aO, aP, z i
	var l, Y, A, aQ, Z, aR, aa, ab, ac, aS, d, aT, aU, B, ad, aV i
	var aW, ae, aX, aY, C, n, af, D, aZ, ag, a0, ah, ai, aj, a1, c i
	_ = aE
	e = 0
	ak = m.G0
	b = ak - 112
	m.G0 = b
	if 3151 < l2 {
		goto l
	}
	if 1738 < l2 {
		goto m
	}
	switch l2 + -1264 {
	case 0:
		goto d
	case 1:
		goto n
	default:
	}
	if l2 == 1292 {
		g = 3751
		goto e
	}
	if l2 != 1406 {
		c = e
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if am < 0 {
		goto o
	}
	E = l0 + 8
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = E
	Fn52178(m, 3907, 0, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 112
	return c
c:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if aU < 0 {
		goto q
	}
	B = l0 + 8
r:
	ad = 1
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch aV + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = ad
		goto a
	}
f:
	d = 3758
	goto c
e:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if aK < 0 {
		goto u
	}
	x = l0 + 8
v:
	W = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8964, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 644, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch aM + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		c = W
		goto a
	}
d:
	g = 3752
	goto e
y:
	d = 3904
	goto c
z:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if aH < 0 {
		goto A
	}
	V = l0 + 8
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = V
	Fn52178(m, 3800, 0, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = 1
	goto a
C:
	d = 3903
	goto c
D:
	d = 3909
	goto c
E:
	d = 3908
	goto c
F:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == -1 {
		c = e
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch ay + -1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		c = e
		goto a
	}
I:
	d = 3754
	goto c
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1756, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	q = 3751
	r = 0
	h = -40
J:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 0, 4)))
	if q < s {
		goto g
	}
	if F+s <= q {
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	G = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+(q-s)<<(uint(G)%32)+r<<(uint(G)%32))), 0, 4)))
	J = as
K:
	at = *I(p.Add(a, v(u(l0))+8))
	au = i(*S(p.Add(a, v(u(l0))+19)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8964, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = aw
	if au < 0 {
		goto L
	}
	K = l0 + 8
M:
	*I(p.Add(a, v(u(b))+64)) = K
	Fn25222(m, o, ao, 3751, J, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	c = 1
	goto a
l:
	switch l2 + -3152 {
	case 0:
		d = 3753
		goto c
	case 1, 2:
		c = e
		goto a
	case 3:
		goto y
	case 4:
		goto C
	default:
	}
	switch l2 + -3666 {
	case 0:
		goto E
	case 1, 2:
		c = e
		goto a
	case 3:
		goto d
	default:
	}
	switch l2 + -3763 {
	case 0:
		goto f
	case 1:
		goto z
	default:
		c = e
		goto a
	}
m:
	switch l2 + -3106 {
	case 0:
		goto F
	case 1, 2:
		c = e
		goto a
	case 3:
		goto I
	default:
	}
	if l2 == 1739 {
		goto D
	}
	if l2 != 3102 {
		c = e
		goto a
	}
	goto f
o:
	E = al
	goto p
b:
	return 0
N:
	J = 433701
	goto K
g:
	H = h + 4
	if H != 0 {
		r = F + r
		h = H
		goto J
	}
	goto N
L:
	K = at
	goto M
G:
	N = *I(p.Add(a, v(u(l0))+20))
	O = 1
	P = 0
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1756, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 52, 4)))
	t = P
	j = -40
O:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[4]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[5]))), 0, 4)))
	if f < w {
		goto h
	}
	if Q+w <= f {
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	R = 2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+(f-w)<<(uint(R)%32)+t<<(uint(R)%32))), 0, 4)))
	U = aD
P:
	aE = Fn24115(m, N, f, P, O, U, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	c = O
	goto a
H:
	L = 0
	Fn52178(m, f, L, L)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = 1
	goto a
Q:
	U = 433701
	goto P
h:
	T = j + 4
	if T != 0 {
		t = Q + t
		j = T
		goto O
	}
	goto Q
A:
	V = aG
	goto B
u:
	x = aJ
	goto v
w:
	aO = *I(p.Add(a, v(u(y))+1756))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 52, 4)))
	z = 0
	l = -40
R:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[5]))), 0, 4)))
	if g < A {
		goto i
	}
	if Y+A <= g {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	Z = 2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+(g-A)<<(uint(Z)%32)+z<<(uint(Z)%32))), 0, 4)))
	ab = aR
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = X
	*I(p.Add(a, v(u(b))+48)) = x
	ac = 1
	Fn25222(m, y, ac, g, ab, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = ac
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = X
	*I(p.Add(a, v(u(b))+32)) = x
	Fn52178(m, g, 0, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	c = W
	goto a
T:
	ab = 433701
	goto S
i:
	aa = l + 4
	if aa != 0 {
		z = Y + z
		l = aa
		goto R
	}
	goto T
q:
	B = aT
	goto r
s:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 1756, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	C = 0
	n = -40
U:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[4]))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[5]))), 0, 4)))
	if d < D {
		goto j
	}
	if af+D <= d {
		goto j
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	ag = 2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+(d-D)<<(uint(ag)%32)+C<<(uint(ag)%32))), 0, 4)))
	ai = a0
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = B
	aj = 1
	Fn25222(m, ae, aj, d, ai, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	c = aj
	goto a
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = B
	Fn52178(m, d, 0, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	c = ad
	goto a
k:
	ai = 433701
	goto V
j:
	ah = n + 4
	if ah != 0 {
		C = af + C
		n = ah
		goto U
	}
	goto k
	goto k
}
func Fn17261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var E, F, G, H, K, L, N, O, P, Q, R, S, T, c, U, V i
	var W, X, Y, f, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r, aj i
	var g, s, ak, al, am, an, ao, ap, aq, ar, as, t, at, au, av, aw i
	var ax, ay, w, az, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, d, aJ i
	var aK, aL, aM, aN, aO, aP, x, aQ, k, l, e, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, y, n, z, a0, b, a1, a2, a3, a4, a5, a6, o i
	var a7, a8, a9, ba, bb, A, bc, bd, be, bf, bg, bh, B, C i
	var D, q, bi j
	_, _, _ = R, W, aC
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 2 {
		goto c
	}
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 672, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		goto d
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 668, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 668, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l2))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 16 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 116, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 16 {
		goto e
	}
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 532, 4)))
	r = m.T0[ai].(func(*base.Module, i) i)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if r < 1 {
		goto d
	}
	g = r + 1
g:
	s = g + -2
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 536, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, c, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(f)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 536, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, f, s)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn17262(m, l0, l1, am, aq, l3, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = g + -1
	if 1 < u(t) {
		g = t
		goto g
	}
d:
	au = *I(p.Add(a, u(l2)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 192, 4)))
	D = m.T0[av].(func(*base.Module, i) j)(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	ax = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 672, 4)))
	w = m.T0[ay].(func(*base.Module, i) i)(m, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if w == 39 {
		goto h
	}
	if w != 13 {
		d = l2
		goto i
	}
h:
	aA = *I(p.Add(a, u(l2)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 668, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 116, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, h)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 2 {
		goto c
	}
	d = h
i:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 668, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	aO = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 668, 4)))
	x = m.T0[aP].(func(*base.Module, i) i)(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	if aL != 0 {
		goto j
	}
	k = 0
k:
	l = k
l:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 188, 4)))
	q = m.T0[aS].(func(*base.Module, i) j)(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if q&D == 0 {
		goto b
	}
	if l3 == 0 {
		goto m
	}
	if q&l3 == 0 {
		goto b
	}
m:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aV = *I(p.Add(a, u(e)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 416, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i) i)(m, e, aU)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 2 {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aZ == 0 {
		goto b
	}
	y = 0
	n = y
	z = y
n:
	a0 = *I(p.Add(a, v(u(l0))+32))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(a0+n)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 80, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, b, e, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto f
	}
	a5 = *I(p.Add(a, u(b)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 280, 4)))
	o = m.T0[a6].(func(*base.Module, i) i)(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if o == b {
		goto o
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 80, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i) i)(m, o, e, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto f
	}
o:
	A = z + 1
	bc = *I(p.Add(a, v(u(l0))+36))
	if u(A) < u(bc) {
		n = n + 4
		z = A
		goto n
	}
b:
	C = l + 4
	if C != k+x<<2 {
		l = C
		goto l
	}
c:
	return
a:
	return
e:
	Fn17262(m, l0, l1, c, f, l3, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
j:
	k = aN
	goto k
f:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if bd == 5 {
		goto b
	}
	be = *I(p.Add(a, u(b)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 280, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	B = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 84, 4))) = B
	*I(p.Add(a, v(u(b))+84)) = B
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*J(p.Add(a, v(u(l0))+56)) = bi | q
	goto b
}
func Fn18123(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Z, w, aa, ab, ac, x, h, k, ad, l, ae, af, ag, ah, y, ai i
	var aj, ak, z, al, am, an, ao, ap, aq, A, ar, as, at, au, av, C i
	var aw, ax, ay, az, aA, n, aB, D, aC, aD, aE, aF, E, aG, aH, b i
	var aI, F, aJ, aK, aL, G, e, o, aM, aN, aO, aP, K, aQ, aR, aS i
	var aT, L, aU, aV, aW, aX, aY, aZ, q, a0, a1, a2, a3, N, a4, a5 i
	var a6, O, a7, a8, a9, ba, bb, bc, c, bd, be, P, r i
	var Q, f, R, bf, bg, d, S, T, U, bh, s, V, t, W, bi, g j
	var X, Y, bj j
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 266, 1))))
	if Z != 1 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 80, 4)))
	m.T0[ab].(func(*base.Module, i))(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Q = *J(p.Add(a, v(u(l0))+240))
	if Q == 0 {
		goto h
	}
	x = 0
	h = x
	f = Q
	k = x
	R = 0
i:
	ad = *I(p.Add(a, v(u(l0))+216))
	l = ad + h
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 1))))
	if ae != 1 {
		d = f
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+k)), 0, 1))))
	if ag != 0 {
		d = f
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 4)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 408, 8)))
	if bf != 0 {
		d = f
		goto c
	}
	y = *I(p.Add(a, v(u(l1))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 84, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, y, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bg = *J(p.Add(a, v(u(l0))+240))
	d = bg
c:
	S = R + 1
	if v(S) < v(d) {
		h = h + 48
		f = d
		k = k + 1
		R = S
		goto i
	}
h:
	z = *I(p.Add(a, v(u(l1))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 88, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 15
	ap = Fn17669(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
d:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	if be&4096 != 0 {
		goto j
	}
	P = bd
k:
	*I(p.Add(a, v(u(l1))+20)) = P
	r = 0
f:
	return r
e:
	T = *J(p.Add(a, v(u(l0))+248))
	if v(T) <= v(l2) {
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 76, 4)))
	m.T0[as].(func(*base.Module, i, j, j))(m, A, l2, T)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 14
	au = Fn17677(m)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		c = au
		goto d
	}
a:
	return 0
l:
	U = *J(p.Add(a, v(u(l0))+256))
	if v(l2) <= v(U) {
		goto m
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 72, 4)))
	m.T0[ax].(func(*base.Module, i, j, j))(m, C, l2, U)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 13
	az = Fn17679(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto d
m:
	n = 1
	aB = i(*B(p.Add(a, v(u(l0))+265)))
	if aB != n {
		r = n
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 100, 4)))
	m.T0[aD].(func(*base.Module, i))(m, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bh = *J(p.Add(a, v(u(l0))+240))
	if bh == 0 {
		goto n
	}
	s = 0
o:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	E = base.I32_wrap_i64(s)
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF+E)), 0, 1))))
	if aG != 1 {
		goto b
	}
	aH = *I(p.Add(a, v(u(l0))+216))
	b = aH + E*48
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aI == 0 {
		goto p
	}
	F = *I(p.Add(a, v(u(l1))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 104, 4)))
	m.T0[aK].(func(*base.Module, i))(m, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = *J(p.Add(a, v(u(l0))+240))
	if V == 0 {
		goto q
	}
	G = 0
	e = G
	t = V
	o = G
	W = 0
r:
	aM = *I(p.Add(a, v(u(b))+40))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+e)), 0, 1))))
	if aN != 1 {
		g = t
		goto g
	}
	aO = *I(p.Add(a, v(u(l1))+96))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+e)), 0, 1))))
	if aP != 0 {
		g = t
		goto g
	}
	K = *I(p.Add(a, v(u(l1))+4))
	aQ = *I(p.Add(a, v(u(l0))+216))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 108, 4)))
	m.T0[aS].(func(*base.Module, i, i))(m, K, aQ+o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bi = *J(p.Add(a, v(u(l0))+240))
	g = bi
g:
	X = W + 1
	if v(X) < v(g) {
		e = e + 1
		t = g
		o = o + 48
		W = X
		goto r
	}
q:
	L = *I(p.Add(a, v(u(l1))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 112, 4)))
	m.T0[aV].(func(*base.Module, i, i))(m, L, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	Y = s + 1
	bj = *J(p.Add(a, v(u(l0))+240))
	if v(Y) < v(bj) {
		s = Y
		goto o
	}
n:
	O = *I(p.Add(a, v(u(l1))+4))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 120, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, O)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		r = n
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 18
	bb = Fn17670(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = bb
	goto d
p:
	aX = *I(p.Add(a, v(u(b))+28))
	if aX == 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(l1))+36))
	aZ = *I(p.Add(a, v(u(b))+32))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ<<2)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, q)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+4))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 116, 4)))
	m.T0[a5].(func(*base.Module, i, i, i))(m, N, b, q)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
j:
	P = c
	goto k
}
func Fn18201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, w, ap, aq, x, ar, as, at, g, au, av, y, aw, ax, ay i
	var az, aA, aB, aC, d, aD, aE, aF, aG, aH, D, aI, aJ, aK, aL, aM i
	var E, aN, aO, aP, aQ, aR, aS, F, aT, aU, aV, aW, aX, G, aY, aZ i
	var a0, H, K, a1, L, a2, N, a3, O, o, P, Q, R, S, T, U i
	var V, W, h, a4, a5, a6, X, e, Y, a7, a8, a9, ba, bb, bc, Z i
	var bd, be, bf, bg, bh, aa, bi, bj, bk, bl, ab, bm, ac, ad, bn, ae i
	var bo, af, q, ag, ah, ai, aj, z, f, bp, bq, br, A, ak, al, r i
	var bs, k, am, s, l, bt, C, an, t, n j
	ao = m.G0
	c = ao - 32
	m.G0 = c
	w = 1
	ap = Fn12006(m, l0, l1, 0, w, w, 15)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		r = w
		goto c
	}
	x = 1
	ar = Fn12006(m, l0, l1, x, 3, x, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		r = x
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if av == 5 {
		goto m
	}
	y = au
n:
	aw = *I(p.Add(a, u(g)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 84, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		d = y
		goto o
	}
	aA = *I(p.Add(a, v(u(g))+44))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 88, 4)))
	aC = base.I32_div_u_s(y, aB)
	d = aC
o:
	aD = *I(p.Add(a, v(u(l0))+116))
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 664, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = 1
	aI = Fn13022(m, l0+44, aG, aD, D, 11, D, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		r = 1
		goto c
	}
	aK = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aK)
	*I(p.Add(a, v(u(l0))+80)) = 0
	aL = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aL)
	aM = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 188, 4)))
	bs = m.T0[aO].(func(*base.Module, i) j)(m, E)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if bs != 0 {
		goto g
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 1022, 1))))
	if aR&2 == 0 {
		goto p
	}
	aS = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 196, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, F)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto g
	}
p:
	aX = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 132, 4)))
	k = m.T0[aZ].(func(*base.Module, i) j)(m, G)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	if a1 != 0 {
		f = d
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(L)
	*J(p.Add(a, v(u(c))+16)) = k
	if -1 < k {
		goto h
	}
	if L&1 != 0 {
		goto h
	}
	if v(k) < 18446744071562067969 {
		h = d
		goto d
	}
h:
	a2 = 0
	*B(p.Add(a, v(u(c))+8)) = b(a2)
	*J(p.Add(a, u(c))) = 2147483647
	N = c + 16
	am = 0
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 1))))
	O = -1
	s = *J(p.Add(a, u(N)))
	o = (a3 ^ O) & base.B2i32(s < am)
	P = i(*B(p.Add(a, v(u(c))+8)))
	l = *J(p.Add(a, u(c)))
	if o != (P^O)&base.B2i32(l < am) {
		goto q
	}
	if o == 0 {
		goto r
	}
	if l <= s {
		goto e
	}
i:
	Q = 1
s:
	if Q == 0 {
		h = d
		goto d
	}
	R = base.I32_wrap_i64(k)
	if -1 < k {
		goto t
	}
	S = 0
	T = S - R
	if u(d) < u(T) {
		goto u
	}
	U = T
v:
	h = U
d:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if a4 == 3 {
		X = H
		e = h
		goto j
	}
	f = h
b:
	bp = 31
	*B(p.Add(a, v(u(l0))+104)) = b(bp)
	bq = *I(p.Add(a, v(u(l0))+44))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 88, 4)))
	A = br * f
	*I(p.Add(a, v(u(l0))+80)) = A
	if u(A) < 16777216 {
		goto w
	}
	ak = -5
x:
	if u(A) < 65536 {
		goto y
	}
	al = ak
z:
	*B(p.Add(a, v(u(l0))+98)) = b(al)
	r = 0
c:
	m.G0 = c + 32
	return r
a:
	return 0
m:
	y = 22
	goto n
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 188, 4)))
	bt = m.T0[a8].(func(*base.Module, i) j)(m, Y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if bt != 0 {
		f = e
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 1022, 1))))
	if bb&2 == 0 {
		goto A
	}
	bc = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 196, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		f = e
		goto b
	}
A:
	bh = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 132, 4)))
	C = m.T0[bj].(func(*base.Module, i) j)(m, aa)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 106, 1))))
	if bm != 0 {
		f = e
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(ac)
	*J(p.Add(a, v(u(c))+16)) = C
	if -1 < C {
		goto B
	}
	ad = 0
	if ac&1 == ad {
		z = ad
		goto k
	}
B:
	bn = 0
	*B(p.Add(a, v(u(c))+8)) = b(bn)
	*J(p.Add(a, u(c))) = 2147483647
	ae = c + 16
	an = 0
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 1))))
	af = -1
	t = *J(p.Add(a, u(ae)))
	q = (bo ^ af) & base.B2i32(t < an)
	ag = i(*B(p.Add(a, v(u(c))+8)))
	n = *J(p.Add(a, u(c)))
	if q != (ag^af)&base.B2i32(n < an) {
		goto C
	}
	if q == 0 {
		goto D
	}
	if n <= t {
		goto f
	}
l:
	ah = 1
E:
	if ah != 0 {
		goto F
	}
	z = e
k:
	f = z
	goto b
g:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if a5 != 3 {
		f = d
		goto b
	}
	a6 = *I(p.Add(a, v(u(l0))+116))
	X = a6
	e = d
	goto j
e:
	Q = (o ^ (P | base.B2i32(-1 < l))) & base.B2i32(s == l)
	goto s
q:
	if o != 0 {
		goto i
	}
	goto e
r:
	if v(s) < v(l) {
		goto i
	}
	goto e
t:
	V = d - R + 1
	if u(d) < u(V) {
		goto G
	}
	W = V
H:
	h = W
	goto d
u:
	U = S
	goto v
G:
	W = 0
	goto H
F:
	ai = base.I32_wrap_i64(C)
	if u(e) < u(ai) {
		goto I
	}
	aj = ai
J:
	z = aj
	goto k
f:
	ah = (q ^ (ag | base.B2i32(-1 < n))) & base.B2i32(t == n)
	goto E
C:
	if q != 0 {
		goto l
	}
	goto f
D:
	if v(t) < v(n) {
		goto l
	}
	goto f
I:
	aj = e
	goto J
w:
	ak = -6
	goto x
y:
	al = 15
	goto z
}
func Fn18880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, l, g, C, n, e, h, E, F, G, H i
	var K, L, N, O, o, f, P, Q, c, R, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, q, ax, r, ay, s i
	var t, w, az, aA, aB, aC, aD j
	var aE d
	x = m.G0
	b = x - 128
	m.G0 = b
	y = Fn18717(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		s = 1
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = t
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	l = b + 92
	g = b + 20
	C = *I(p.Add(a, v(u(l0))+76))
	n = b + 44
	e = C
	h = B << 6
h:
	if h == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	w = 0
	*J(p.Add(a, v(u(b))+16)) = w
	*J(p.Add(a, v(u(b))+24)) = w
	E = 0
	F = *I(p.Add(a, k[6]))
	*I(p.Add(a, v(u(b))+32)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10836984
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = E
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = aA
	base.MemoryCopy(m, l, e+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = l
	G = Fn28951(m, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = Fn28843(m, b+12, 0, G)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto d
	}
	N = *I(p.Add(a, v(u(b))+20))
	O = *I(p.Add(a, v(u(b))+24))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	o = 16
	f = Fn52206(m, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aE
	*I(p.Add(a, u(f))) = 10035608
	*I(p.Add(a, v(u(f))+4)) = 0
k:
	ai = Fn28843(m, b+12, (O-N)>>2, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		goto d
	}
	ak = *I(p.Add(a, v(u(b))+44))
	al = *I(p.Add(a, v(u(b))+48))
	am = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 24, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = Fn28843(m, b+36, (al-ak)>>2, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+64)) = g
	q = 64
	Fn12948(m, b+q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aq == 0 {
		e = e + q
		h = h + -64
		goto h
	}
e:
	r = 1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = n
	Fn12948(m, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = r
g:
	m.G0 = b + 128
	return s
a:
	return 0
d:
	*I(p.Add(a, v(u(b))+64)) = g
	Fn12948(m, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
c:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = n
	Fn12948(m, b+60)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
b:
	as = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = g
	Fn12948(m, b+60)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
i:
	c = Fn9646(m, b+64, 113420)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	T = *I(p.Add(a, v(u(b))+36))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	X = Fn28845(m, l1, c, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ad {
		goto n
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
n:
	if X != 0 {
		goto e
	}
	ag = Fn18722(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	r = ag
	goto l
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
f:
	Z = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aa {
		goto o
	}
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto c
	goto c
}
func Fn19172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, ai, aj, G, c, H, ak, K, L, al, am, N, O, n, o, an i
	var ao, x, f, ap, aq, ar, q, r, as, P, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, Q, R, g, aD, aE, aF, aG, S, aH, aI, aJ, T i
	var U, V, y, aK, aL, aM, aN, s, aO, aP, aQ, aR, t, aS, aT, W i
	var X, aU, w, aV, aW, aX, aY, z, aZ, a0, a1, a2, A, d, Y, a3 i
	var h, k, a4, C, Z, aa, ab, ac, l, a5, a6, D, e, ad, a7, ae i
	var af, E, F, a8, a9 i
	var ba, bb, bc, ag j
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	aj = m.G0
	G = 32
	c = aj - G
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ai + G
	Fn13902(m, c+12, c+28)
	a = m.M
	H = *I(p.Add(a, v(u(c))+16))
	ak = *I(p.Add(a, v(u(c))+28))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	if H == K {
		r = 0
		goto c
	}
	L = *I(p.Add(a, v(u(c))+12))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	N = al + am<<2
	O = *I(p.Add(a, v(u(c))+24))
	n = H
	o = 0
g:
	if o == 0 {
		goto h
	}
	r = 0
c:
	m.G0 = c + 32
	if r == 0 {
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if as != 0 {
		goto i
	}
	P = *I(p.Add(a, u(l1)))
	if P != l0 {
		goto j
	}
	*I(p.Add(a, u(l1))) = 0
j:
	if P != 0 {
		goto b
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 188, 4)))
	ba = m.T0[au].(func(*base.Module, i) j)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if ba&4611686018427387904 != 0 {
		goto b
	}
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 188, 4)))
	bb = m.T0[ax].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if bb < 0 {
		goto b
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 692, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
i:
	Q = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, v(u(l1))+8))
	if Q == R {
		goto d
	}
	g = Q
k:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	if aD != l0 {
		goto l
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aF = i(*B(p.Add(a, v(u(l1))+16)))
	aG = aE | aF
	*B(p.Add(a, u(g))) = b(aG)
b:
	return 0
m:
	Fn9770(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn19173(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = x
	goto c
h:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(n)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+n&255<<2)), 0, 4)))
	if o != 0 {
		goto p
	}
	x = ao
q:
	f = n + 1
r:
	if O != f {
		goto s
	}
	q = O
t:
	*I(p.Add(a, v(u(c))+16)) = q
	if q != K {
		n = q
		o = x
		goto g
	}
	goto o
p:
	x = o
	goto q
u:
	q = f + 0
	goto t
s:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(f)>>6)&67108860)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+f&255<<2)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 109, 1))))
	if ar != 0 {
		f = f + 1
		goto r
	}
	goto u
a:
	return 0
d:
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 188, 4)))
	bc = m.T0[aI].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+20))
	U = i(*B(p.Add(a, v(u(l1))+16)))
	V = *I(p.Add(a, v(u(l0))+120))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 111, 1))))
	if aK&4 == 0 {
		goto e
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 596, 1))))
	if aL != 1 {
		goto e
	}
	aM = *I(p.Add(a, v(u(y))+156))
	if aM == 0 {
		goto v
	}
e:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 491, 1))))
	if aN != 1 {
		A = 0
		goto w
	}
v:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 1 {
		z = s
		goto x
	}
	t = s
y:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	W = 2
	X = *I(p.Add(a, v(u(t))+36))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aS+aT<<(uint(W)%32)+i(u(X)>>6)&67108860)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aU+X&255<<(uint(W)%32))), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, w)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 1 {
		t = w
		goto y
	}
	z = w
x:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, z)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	A = base.B2i32(u(a1+-5) < 4294967293)
w:
	ag = bc & 2305843009213693951
	d = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	if u(Y) <= u(d) {
		goto z
	}
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))) = b(a3)
	*B(p.Add(a, v(u(d))+20)) = b(A)
	*I(p.Add(a, v(u(d))+16)) = T
	*J(p.Add(a, v(u(d))+8)) = ag
	*I(p.Add(a, v(u(d))+4)) = l0
	*B(p.Add(a, u(d))) = b(U)
	F = d + 24
f:
	*I(p.Add(a, v(u(l1))+8)) = F
	goto b
l:
	S = g + 24
	if S != R {
		g = S
		goto k
	}
	goto d
z:
	h = *I(p.Add(a, v(u(l1))+4))
	k = d - h
	a4 = base.I32_div_s(k, i(24))
	C = a4 + 1
	if 178956971 <= u(C) {
		goto n
	}
	Z = Y - h
	aa = base.I32_div_s(Z, i(24))
	ab = aa << 1
	if u(C) < u(ab) {
		goto A
	}
	ac = C
B:
	if u(aa) < 89478485 {
		goto C
	}
	l = 178956970
D:
	if l == 0 {
		D = 0
		goto E
	}
	if 178956971 <= u(l) {
		goto m
	}
	a5 = Fn9012(m, l*24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	D = a5
E:
	e = D + k
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))) = b(ad)
	*B(p.Add(a, v(u(e))+20)) = b(A)
	*I(p.Add(a, v(u(e))+16)) = T
	*J(p.Add(a, v(u(e))+8)) = ag
	*I(p.Add(a, v(u(e))+4)) = l0
	*B(p.Add(a, u(e))) = b(U)
	a7 = base.I32_div_s(k, i(-24))
	ae = e + a7*24
	if k == ad {
		goto F
	}
	base.MemoryCopy(m, ae, h, k)
F:
	af = 24
	*I(p.Add(a, v(u(l1))+12)) = D + l*af
	E = e + af
	*I(p.Add(a, v(u(l1))+8)) = E
	*I(p.Add(a, v(u(l1))+4)) = ae
	if h == 0 {
		F = E
		goto f
	}
	Fn9018(m, h, Z)
	a = m.M
	F = E
	goto f
A:
	ac = ab
	goto B
C:
	l = ac
	goto D
}
func Fn19803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, L, N, O, P, al, am, c, an, Q, ao, ap, R, S i
	var aq, ar, as, T, s, at, au, t, av, U, w, n, V, aw, ax, x i
	var W, y, X, Y, ay, Z, az, o, aa, aA, aB, aC, ab, z, aD, aE i
	var aF, ac, ad, q, aG, aH, l, A, r, C, D, aI, E, aJ, ae, aK i
	var aL, af, aM, aN, f, aO, F, e i
	var g, aP, aQ, ag, G, k, aR, aS, ah, K, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	N = *I(p.Add(a, v(u(l3))+24))
	if L == N {
		goto c
	}
	O = L - N
	if u(O) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	P = 0
	Fn52178(m, 1582, P, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = P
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
	switch O + -1 {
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
	Q = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	R = 2
	S = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(R)%32)+i(u(S)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+S&255<<(uint(R)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	T = 15060140
	*I(p.Add(a, v(u(c))+44)) = T
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = T
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	t = 1
	*B(p.Add(a, v(u(c))+76)) = b(t)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(t)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	U = 3
h:
	*I(p.Add(a, v(u(c))+52)) = U
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	*I(p.Add(a, v(u(c))+128)) = w
	n = 0
	*I(p.Add(a, v(u(c))+112)) = n
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = n
	*B(p.Add(a, v(u(c))+176)) = b(n)
	*I(p.Add(a, v(u(c))+172)) = n
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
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
	r = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(r)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+r&E<<(uint(l)%32))), 0, 4)))
	ae = r + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ae&E<<(uint(l)%32))), 0, 4)))
	af = r + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(af)>>(uint(C)%32))&D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+af&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = F
	*B(p.Add(a, v(u(f))+176)) = b(F)
	*I(p.Add(a, v(u(f))+172)) = F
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
	V = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	x = 2
	W = aw + ax<<(uint(x)%32)
	y = *I(p.Add(a, v(u(l3))+24))
	X = 6
	Y = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(y)>>(uint(X)%32))&Y)), 0, 4)))
	Z = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+y&Z<<(uint(x)%32))), 0, 4)))
	o = 1
	aa = y + o
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(aa)>>(uint(X)%32))&Y)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aa&Z<<(uint(x)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	ab = 15060140
	*I(p.Add(a, v(u(c))+44)) = ab
	z = 0
	*B(p.Add(a, v(u(c))+40)) = b(z)
	*I(p.Add(a, v(u(c))+36)) = z
	*I(p.Add(a, v(u(c))+32)) = ab
	*I(p.Add(a, v(u(c))+28)) = z
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ac = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ac
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = K
	ad = 1
	*I(p.Add(a, v(u(c))+136)) = ad
	*B(p.Add(a, v(u(c))+132)) = b(ad)
	*I(p.Add(a, v(u(c))+128)) = 2
	q = 0
	*I(p.Add(a, v(u(c))+112)) = q
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = q
	*B(p.Add(a, v(u(c))+176)) = b(q)
	*I(p.Add(a, v(u(c))+172)) = q
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = K
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = K
	e = c
	goto a
g:
	U = t
	goto h
i:
	ac = o
	goto j
}
func Fn19807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, L, N, O, P, al, am, c, an, Q, ao, ap, R, S i
	var aq, ar, as, T, r, at, au, s, av, U, n, t, V, aw, ax, w i
	var W, x, X, Y, ay, Z, az, o, aa, aA, aB, aC, ab, y, aD, aE i
	var aF, ac, z, A, aG, aH, l, C, q, D, E, aI, F, aJ, ad, aK i
	var aL, ae, aM, aN, f, aO, af, e i
	var g, aP, aQ, ag, G, k, aR, aS, ah, K, ai j
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	N = *I(p.Add(a, v(u(l3))+24))
	if L == N {
		goto c
	}
	O = L - N
	if u(O) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ak
	P = 0
	Fn52178(m, 1582, P, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = P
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
	switch O + -1 {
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
	Q = d + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	R = 2
	S = *I(p.Add(a, v(u(l3))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(R)%32)+i(u(S)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+S&255<<(uint(R)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aP
	as = 12
	aQ = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 8))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	T = 15060140
	*I(p.Add(a, v(u(c))+44)) = T
	r = 0
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = T
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	at = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	au = 256
	*H(p.Add(a, v(u(c))+96)) = h(au)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	s = 1
	*B(p.Add(a, v(u(c))+76)) = b(s)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(s)
	*J(p.Add(a, v(u(c))+56)) = g
	av = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if av&4096 != 0 {
		goto g
	}
	U = 3
h:
	*I(p.Add(a, v(u(c))+52)) = U
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ag
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	n = 1
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = n
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = n
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = G
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = G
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
	C = aG + aH<<(uint(l)%32)
	q = *I(p.Add(a, v(u(l3))+24))
	D = 6
	E = 67108860
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(q)>>(uint(D)%32))&E)), 0, 4)))
	F = 255
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+q&F<<(uint(l)%32))), 0, 4)))
	ad = q + 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(ad)>>(uint(D)%32))&E)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+ad&F<<(uint(l)%32))), 0, 4)))
	ae = q + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(ae)>>(uint(D)%32))&E)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+ae&F<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aJ, aL, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 1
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
	V = d + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	aw = *I(p.Add(a, v(u(l3))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	W = aw + ax<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	X = 6
	Y = 67108860
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(x)>>(uint(X)%32))&Y)), 0, 4)))
	Z = 255
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+x&Z<<(uint(w)%32))), 0, 4)))
	o = 1
	aa = x + o
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(aa)>>(uint(X)%32))&Y)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aa&Z<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aR
	aC = 12
	aS = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	ab = 15060140
	*I(p.Add(a, v(u(c))+44)) = ab
	y = 0
	*B(p.Add(a, v(u(c))+40)) = b(y)
	*I(p.Add(a, v(u(c))+36)) = y
	*I(p.Add(a, v(u(c))+32)) = ab
	*I(p.Add(a, v(u(c))+28)) = y
	*J(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, u(c))) = 9948048
	aD = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aD)
	aE = 256
	*H(p.Add(a, v(u(c))+96)) = h(aE)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(o)
	*J(p.Add(a, v(u(c))+56)) = k
	aF = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aF&4096 != 0 {
		goto i
	}
	ac = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ac
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = K
	z = 1
	*I(p.Add(a, v(u(c))+136)) = z
	*B(p.Add(a, v(u(c))+132)) = b(z)
	*I(p.Add(a, v(u(c))+128)) = 2
	A = 0
	*I(p.Add(a, v(u(c))+112)) = A
	*I(p.Add(a, v(u(c))+124)) = aB
	*I(p.Add(a, v(u(c))+120)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = z
	*B(p.Add(a, v(u(c))+176)) = b(A)
	*I(p.Add(a, v(u(c))+172)) = A
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = K
	*I(p.Add(a, u(c))) = 10847004
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = K
	e = c
	goto a
g:
	U = s
	goto h
i:
	ac = o
	goto j
}
func Fn19811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, d, al, K, L, N, O, am, an, c, ao, P, ap, aq, Q, R i
	var ar, as, at, S, q, au, av, r, aw, T, s, t, U, ax, ay, w i
	var V, x, W, X, az, Y, aA, n, Z, aB, aC, aD, aa, y, aE, aF i
	var aG, ab, ac, ad, z, aH, aI, l, A, o, C, D, aJ, E, aK, ae i
	var aL, aM, af, aN, aO, f, aP, ag, e i
	var g, aQ, aR, ah, F, k, aS, aT, ai, G, aj j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = al
	O = 0
	Fn52178(m, 1582, O, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	e = O
a:
	m.G0 = d + 32
	return e
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, an, 9685386)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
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
	ap = *I(p.Add(a, v(u(l3))+20))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	Q = 2
	R = *I(p.Add(a, v(u(l3))+24))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap+aq<<(uint(Q)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+R&255<<(uint(Q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aQ
	at = 12
	aR = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 8))) = aR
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
	au = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(au)
	av = 256
	*H(p.Add(a, v(u(c))+96)) = h(av)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	aw = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aw&4096 != 0 {
		goto g
	}
	T = 3
h:
	*I(p.Add(a, v(u(c))+52)) = T
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ah
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = F
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 2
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
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aj
	aH = *I(p.Add(a, v(u(l3))+20))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	A = aH + aI<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+o&E<<(uint(l)%32))), 0, 4)))
	ae = o + 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(ae)>>(uint(C)%32))&D)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+ae&E<<(uint(l)%32))), 0, 4)))
	af = o + l
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(af)>>(uint(C)%32))&D)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+af&E<<(uint(l)%32))), 0, 4)))
	f = Fn19406(m, c, d+16, aK, aM, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 2
	ag = 0
	*B(p.Add(a, v(u(f))+176)) = b(ag)
	*I(p.Add(a, v(u(f))+172)) = ag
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
	ax = *I(p.Add(a, v(u(l3))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	V = ax + ay<<(uint(w)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	W = 6
	X = 67108860
	az = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(x)>>(uint(W)%32))&X)), 0, 4)))
	Y = 255
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+x&Y<<(uint(w)%32))), 0, 4)))
	n = 1
	Z = x + n
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(Z)>>(uint(W)%32))&X)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+Z&Y<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aS
	aD = 12
	aT = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aD)), 0, 8))) = aT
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
	aE = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aE)
	aF = 256
	*H(p.Add(a, v(u(c))+96)) = h(aF)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = k
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = k
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = k
	aG = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aG&4096 != 0 {
		goto i
	}
	ab = 3
j:
	*I(p.Add(a, v(u(c))+52)) = ab
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ai
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = G
	ac = 1
	*I(p.Add(a, v(u(c))+136)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	ad = 2
	*I(p.Add(a, v(u(c))+128)) = ad
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = aC
	*I(p.Add(a, v(u(c))+120)) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = ad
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
func Fn19821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 3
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
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 3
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 3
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
func Fn19857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 4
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
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 4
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 4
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
func Fn19874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 5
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
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 5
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 5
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
func Fn19900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 8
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
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 180, 4))) = 8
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = 8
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
func Fn20615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, r, g, s, t, ag, ah, ai, w, k, aj, x, ak, y, al i
	var am, an, ao, z, l, ap, A, aq, d, ar, as, at, au, C, n, av i
	var D, aw, e, ax, ay, az, E, o, aA, F, G, K, aB, aC, aD, aE i
	var aF, aG, aH, aI, L i
	var aJ, aK, N, aL, f, aM, O, q, aN, aO, aP, aQ j
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, l0, 18)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, l0, 19)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, l0, 20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, l0, 21)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		L = 0
		goto h
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 264, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1392, 8)))
	if aK&524288 == 0 {
		goto i
	}
	N = -1
j:
	aL = *J(p.Add(a, v(u(r))+256))
	f = N & aL
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 8))) = f
	*J(p.Add(a, v(u(l2))+144)) = f
	*J(p.Add(a, v(u(l2))+136)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	g = l2 + 136
	s = l2 + 144
	t = l2 + 152
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if ag != 1 {
		goto d
	}
	ah = i(*B(p.Add(a, v(u(l0))+26)))
	if ah&4 != 0 {
		x = l0
		goto k
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776068, 1))))
	if ai != 1 {
		goto d
	}
	w = l0
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 26, 1))))
	if aj&4 == 0 {
		w = k
		goto l
	}
	x = k
k:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 18, 1))))
	if ak&4 != 0 {
		goto m
	}
d:
	y = 0
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if al != 1 {
		d = y
		goto e
	}
	am = i(*B(p.Add(a, v(u(l0))+26)))
	if am&8 != 0 {
		A = l0
		goto n
	}
	an = 0
	ao = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776076, 1))))
	if ao != 1 {
		d = an
		goto e
	}
	z = l0
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 26, 1))))
	if ap&8 == 0 {
		z = l
		goto o
	}
	A = l
n:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 18, 1))))
	d = i(u(aq&8) >> 3)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1692, 1))) = b(d)
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))))
	if ar != 1 {
		e = y
		goto f
	}
	as = i(*B(p.Add(a, v(u(l0))+26)))
	if as&16 != 0 {
		D = l0
		goto p
	}
	at = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776084, 1))))
	if au != 1 {
		e = at
		goto f
	}
	C = l0
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 26, 1))))
	if av&16 == 0 {
		C = n
		goto q
	}
	D = n
p:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 18, 1))))
	e = i(u(aw&16) >> 4)
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1694, 1))) = b(e)
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))))
	if ax != 1 {
		goto g
	}
	ay = i(*B(p.Add(a, v(u(l0))+26)))
	if ay&32 != 0 {
		F = l0
		goto r
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776092, 1))))
	if az != 1 {
		goto g
	}
	E = l0
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 26, 1))))
	if aA&32 == 0 {
		E = o
		goto s
	}
	F = o
r:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	O = j(v(aM&2097152) >> 21)
	*B(p.Add(a, v(u(l2))+1693)) = b(O)
	if d != 0 {
		goto c
	}
	K = base.I32_wrap_i64(O)
t:
	if e|K != 1 {
		goto u
	}
c:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+152)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8))) = q
u:
	Fn20614(m, l0, g, c+8, 18)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn20614(m, l0, s, c+8, 18)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn20614(m, l0, t, c+8, 18)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn20614(m, l0, g, c+8, 19)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn20614(m, l0, s, c+8, 20)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn20614(m, l0, t, c+8, 21)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aN = *J(p.Add(a, v(u(l2))+104))
	aO = *J(p.Add(a, v(u(l2))+144))
	aP = *J(p.Add(a, v(u(l2))+136))
	aQ = *J(p.Add(a, v(u(l2))+152))
	*J(p.Add(a, v(u(l2))+104)) = aN & (aO | aP | aQ)
	L = 1
h:
	m.G0 = c + 16
	return L
a:
	return 0
i:
	N = aJ
	goto j
m:
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1694, 1))) = b(aB)
	aC = 257
	*H(p.Add(a, v(u(l2))+1692)) = h(aC)
	goto c
g:
	G = 0
	*B(p.Add(a, v(u(l2))+1693)) = b(G)
	if d != 0 {
		goto c
	}
	K = G
	goto t
}
func Fn21576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, c, w, l, x, n, V, o, W, X, Y, Z, y, z, aa, ab i
	var A, ac, ad, ae, af, ag, ah, ai, C, aj, ak, al, am, an, ao, ap i
	var aq, ar, D, as, at, au, av, e, aw, ax, f, ay, E, az, F, g i
	var G, aA, aB, aC, K, L, N, aD, aE, aF, aG, O, aH, d, P, aI i
	var q, aJ, Q, k, aK, aL, aM, aN, aO, aP, R, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, T, a0, a1, r, a2, a3, s i
	var a4, t, a5 j
	_, _, _, _, _, _ = ah, ay, aN, aW, aY, a0
	U = m.G0
	c = U - 48
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if l != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	x = 1
	n = 0
	V = m.G1
	o = V + 384
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1384, 1))))
	Y = Fn20677(m, c+36, x, n, X, n, n, x, -1, 128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = y
	*J(p.Add(a, u(c))) = 0
	z = *I(p.Add(a, v(u(c))+36))
	if z == y {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == 0 {
		goto f
	}
	Fn20658(m, c, c+36, 1, 0, 128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	A = *I(p.Add(a, v(u(l0))+28))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, A, c+36)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto j
	}
	an = i(*B(p.Add(a, u(c))))
	if an&1 == 0 {
		goto k
	}
	ao = *I(p.Add(a, v(u(c))+4))
	ap = *I(p.Add(a, v(u(c))+8))
	aq = i(*B(p.Add(a, v(u(c))+2)))
	ar = i(*B(p.Add(a, v(u(c))+1)))
	if ar != 0 {
		goto l
	}
	D = 2
m:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 10214465, 1))))
	Fn20663(m, ao, ap, aq, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto n
	}
k:
	if ae != 0 {
		goto e
	}
	Fn20679(m, c+36)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+36))
	if e == 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	if aw < 1 {
		goto b
	}
	ax = *I(p.Add(a, v(u(e))+88))
	f = *I(p.Add(a, v(u(e))+80))
	ay = base.B2i32(f < 0)
	if f < 0 {
		goto o
	}
	E = f
p:
	if E < 1 {
		goto b
	}
	az = *I(p.Add(a, v(u(e))+84))
	if f < 0 {
		goto q
	}
	F = e + 84
r:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if g == 0 {
		goto b
	}
	G = 0
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if aA != 0 {
		K = 9359917
		L = G
		goto s
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aC = *I(p.Add(a, v(u(g))+100))
	K = aC
	L = aB
s:
	N = Fn9798(m, 128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if N == 0 {
		k = G
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aF = Fn11994(m, N, K, L, aE, 4, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = aF
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = k
	aK = *I(p.Add(a, u(o)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = t
	aM = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 2))) = h(aM)
	*J(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+28)) = aL
	aN = Fn12335(m, c, c+44)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(c))+44))
	if aP != 0 {
		goto t
	}
	T = 1
u:
	a0 = Fn20673(m, c+36)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	r = T
g:
	a2 = *I(p.Add(a, v(u(l0))+28))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+28)) = a3
	s = r
h:
	m.G0 = c + 48
	return s
e:
	aY = Fn20673(m, c+36)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	s = 1
	goto h
a:
	aV = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = Fn20673(m, c+36)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
c:
	return 0
i:
	C = 0
	if l1 != 11 {
		r = C
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 68, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, l, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al == 0 {
		s = 1
		goto h
	}
	r = C
	goto g
j:
	ag = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn10058(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = 3
	goto m
b:
	O = Fn9798(m, 120)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if O != 0 {
		goto v
	}
	k = 0
	goto d
o:
	E = ax
	goto p
q:
	F = az
	goto r
v:
	d = Fn12990(m, O)
	a = m.M
	P = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(P)
	*I(p.Add(a, u(d))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*I(p.Add(a, v(u(d))+48)) = P
	*I(p.Add(a, v(u(d))+44)) = 15060140
	aI = 257
	*H(p.Add(a, v(u(d))+105)) = h(aI)
	*I(p.Add(a, v(u(d))+80)) = 0
	q = 1
	*B(p.Add(a, v(u(d))+103)) = b(q)
	*B(p.Add(a, v(u(d))+64)) = b(q)
	*J(p.Add(a, v(u(d))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	aJ = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aJ&4096 != 0 {
		goto w
	}
	Q = 3
x:
	*I(p.Add(a, v(u(d))+52)) = Q
	k = d
	goto d
w:
	Q = q
	goto x
t:
	R = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(o)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i) i)(m, R, aQ, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = aT
	goto u
}
func Fn22141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, aj, e, ak, al, s, am, G, an, H, ao, ap, g, d, K, aq i
	var h, ar, L, N, k, o, as, A, t, at, au, w, av, O, aw, P i
	var ax, x, ay, Q, az, R, aA, aB, aC, T, q, U, c, aD, C, V i
	var aE, W, aF, X, Y, Z, aG, aH, aI, aJ, aK, aL, l, aM, n, y i
	var aa, ab, D, aN, ac, z, ad, aO, E, aP, ae, aQ, af, ag i
	var aR, aS j
	var ah, ai f
	_, _, _ = am, av, ay
	r = 0
	aj = m.G0
	e = aj - 32
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	am = base.B2i32(s < r)
	if s < r {
		goto j
	}
	G = l2
k:
	an = *I(p.Add(a, v(u(l2))+4))
	if s < r {
		goto l
	}
	H = s
m:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[ao].(func(*base.Module, i, i, i, i, i))(m, ak, G, H, e+8, e+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(e))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	if d != 0 {
		goto n
	}
	q = r
b:
	U = l1 + 16
	c = Fn22165(m, U, 1, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	C = 0
	*I(p.Add(a, u(c))) = C
	V = l3 + 8
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aE
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aR
	*J(p.Add(a, u(l3))) = 0
	*I(p.Add(a, u(V))) = C
	*I(p.Add(a, v(u(e))+12)) = U
	W = 1
	*B(p.Add(a, v(u(e))+16)) = b(W)
	ah = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aF = *I(p.Add(a, v(u(l1))+20))
	ai = base.F32_convert_i32_u(aF + W)
	if d == C {
		goto o
	}
	if base.F32_lt(base.F32_mul(ah, base.F32_convert_i32_u(d)), ai) == 0 {
		n = d
		y = q
		goto c
	}
o:
	X = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	Y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ai, ah)))
	if u(Y) < u(X) {
		goto p
	}
	Z = Y
q:
	Fn22139(m, l1, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto r
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto s
	}
	n = l
	y = (l + -1) & g
c:
	aa = *I(p.Add(a, u(l1)))
	ab = aa + y<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if D != 0 {
		goto t
	}
	aN = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(c))) = aN
	*I(p.Add(a, v(u(l1))+12)) = c
	*I(p.Add(a, u(ab))) = l1 + 12
	ac = *I(p.Add(a, u(c)))
	if ac == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = n + -1
	if n&ad != 0 {
		goto u
	}
	E = z & ad
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+E<<2)), 0, 4))) = c
d:
	ae = 1
	aQ = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aQ + ae
	af = c
	ag = ae
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ag)
	*I(p.Add(a, u(l0))) = af
	m.G0 = e + 32
	return
j:
	G = al
	goto k
l:
	H = an
	goto m
a:
	return
n:
	K = base.I32_popcnt(d)
	if 1 < u(K) {
		goto w
	}
	h = (d + -1) & g
f:
	ar = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ar+h<<2)), 0, 4)))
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
x:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if o == g {
		goto y
	}
	if 1 < u(K) {
		goto z
	}
	A = o & (d + -1)
g:
	if A == h {
		goto h
	}
	q = h
	goto b
w:
	if u(g) < u(d) {
		h = g
		goto f
	}
	aq = base.I32_rem_u_s(g, d)
	h = aq
	goto f
A:
	q = h
	goto b
h:
	T = *I(p.Add(a, u(k)))
	if T != 0 {
		k = T
		goto x
	}
	goto A
y:
	t = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	av = base.B2i32(w < t)
	if w < t {
		goto B
	}
	O = k + 8
C:
	aw = *I(p.Add(a, v(u(k))+12))
	if w < t {
		goto D
	}
	P = w
E:
	ax = *I(p.Add(a, u(l2)))
	x = i(*S(p.Add(a, v(u(l2))+11)))
	ay = base.B2i32(x < 0)
	if x < 0 {
		goto F
	}
	Q = l2
G:
	az = *I(p.Add(a, v(u(l2))+4))
	if x < 0 {
		goto H
	}
	R = x
I:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i, i, i) i)(m, at, O, P, Q, R)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		af = k
		ag = t
		goto v
	}
	goto h
z:
	if u(o) < u(d) {
		A = o
		goto g
	}
	as = base.I32_rem_u_s(o, d)
	A = as
	goto g
B:
	O = au
	goto C
D:
	P = aw
	goto E
F:
	Q = ax
	goto G
H:
	R = az
	goto I
r:
	aH = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 1))))
	if aI != 1 {
		goto J
	}
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aJ {
		goto i
	}
	aK = *I(p.Add(a, v(u(c))+8))
	aL = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
i:
	Fn9058(m, c)
	a = m.M
K:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
p:
	Z = X
	goto q
J:
	if c == 0 {
		goto K
	}
	goto i
s:
	if !(u(l) <= u(g)) {
		n = l
		y = g
		goto c
	}
	aM = base.I32_rem_u_s(g, l)
	n = l
	y = aM
	goto c
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(c))) = aP
	*I(p.Add(a, u(D))) = c
	goto d
u:
	if u(z) < u(n) {
		E = z
		goto e
	}
	aO = base.I32_rem_u_s(z, n)
	E = aO
	goto e
}
func Fn22741(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, c, D, ah, ai, l, aj, E, F, G, ak, al, am, f, H, K i
	var L, an, x, N, y, z, n, ao, O, ap, aq, ar, as, o, at, au i
	var P, av, g, q, aw, Q, R, T, W, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, h, aM, d, A, X, aN, aO, Y i
	var aP, Z, r, aQ, aa, C, aR, aS, ab, aT, ac, s, aU, aV, ad, t i
	var aW, ae, aX, aY, aZ, a0, a1, a2, af i
	var w, a3, a4, e, a5 j
	_, _, _, _, _, _, _, _, _, _, _ = aj, aq, ar, aC, aE, aG, aI, aN, aR, aY, aZ
	ag = m.G0
	c = ag - 1344
	m.G0 = c
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))) = b(D)
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	l = i(*S(p.Add(a, v(u(l0))+15)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10271696
	aj = base.B2i32(l < 0)
	if l < 0 {
		goto f
	}
	E = l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E
	if l < 0 {
		goto h
	}
	F = l0 + 4
i:
	*I(p.Add(a, v(u(c))+20)) = F
	G = *I(p.Add(a, v(u(l0))+76))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4584, 4)))
	if ak != 0 {
		goto j
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9228, 1))))
	if al != 1 {
		goto k
	}
j:
	*I(p.Add(a, u(c))) = 238282
	Fn52178(m, 6120, 0, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	af = D
l:
	m.G0 = c + 1344
	return af
f:
	E = ai
	goto g
h:
	F = ah
	goto i
k:
	f = l0 + 116
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H == 0 {
		goto m
	}
	K = 0
	*I(p.Add(a, u(f))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = K
	L = 18399584
	*I(p.Add(a, v(u(f))+8)) = L
	*I(p.Add(a, v(u(f))+4)) = L
	an = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+12)) = an
	x = H
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	if N != 0 {
		x = N
		goto n
	}
m:
	w = 0
	*J(p.Add(a, v(u(l0))+156)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = w
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 4))) = y
	*I(p.Add(a, v(u(l0))+188)) = y
	*J(p.Add(a, v(u(l0))+80)) = w
	z = *I(p.Add(a, v(u(l0))+76))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 6184, 8)))
	a4 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, y, i(14770832), 8))), base.Ui64(j(1))))
	n = z + 3128
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ao&15 != 0 {
		goto o
	}
	O = 0
	ap = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if ap == O {
		goto p
	}
o:
	aq = Fn9547(m, n, 0)
	a = m.M
p:
	*J(p.Add(a, v(u(z))+v(k[7]))) = a4 + 1
	ar = Fn9550(m, n)
	a = m.M
	Fn22742(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 9076, 4)))
	*I(p.Add(a, v(u(o))+v(k[8]))) = 1
	au = *I(p.Add(a, v(u(o))+v(k[9])))
	P = Fn22743(m, c+680, o, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+596)), 0, 8))) = e
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+604)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+615)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = e
	q = *I(p.Add(a, v(u(l0))+76))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6192, 4)))
	Q = 1
	R = aw + Q
	*I(p.Add(a, v(u(q))+v(k[10]))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = e
	*B(p.Add(a, v(u(c))+44)) = b(g)
	*I(p.Add(a, v(u(c))+40)) = c + 640
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = 9761244
	*I(p.Add(a, v(u(c))+28)) = 10809764
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 623, 1))) = b(Q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8))) = e
	*I(p.Add(a, v(u(c))+584)) = R
	*B(p.Add(a, base.MemoryEA(m, v(u(c+668)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4))) = g
	T = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 660, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 672, 4))) = 4192
	*B(p.Add(a, v(u(c))+72)) = b(g)
	W = *I(p.Add(a, v(u(q))+1620))
	*I(p.Add(a, v(u(c))+652)) = W
	*I(p.Add(a, v(u(c))+656)) = W
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 17901704, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 676, 4))) = ax
	ay = Fn26470(m, c+28, q, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	Fn22740(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	aG = Fn26453(m, c+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn22744(m, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn22745(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+84)) = aL
	h = *I(p.Add(a, v(u(l0))+76))
	aM = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aM+544)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1160, 4)))
	if A == 0 {
		goto q
	}
	if d == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(h))+1156))
	aN = 2200
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(2200), 4)))))
	Y = aO & -4
	aP = Y | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(2200), 4))), u(aP))
	Z = 1024
	if u(A) < u(Z) {
		goto r
	}
	r = Z
s:
	if X == 0 {
		goto e
	}
	if r == 0 {
		goto e
	}
	base.MemoryCopy(m, d+2212, X, r)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3236, 4))) = r
	aQ = Y + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(2200), 4))), u(aQ))
b:
	aV = 1
	base.AtomicStore32_8(m, h, i(1060), aV)
	ad = *I(p.Add(a, v(u(l0))+76))
	t = ad + 3128
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aW&15 != 0 {
		goto t
	}
	ae = 0
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(ae), base.Ui32(i(10))))
	if aX == ae {
		goto u
	}
t:
	aY = Fn9547(m, t, 0)
	a = m.M
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 6184, 8))) = a3
	aZ = Fn9550(m, t)
	a = m.M
	a0 = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 9076, 4))) = at
	Fn22746(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		a2 = *I(p.Add(a, v(u(l0))+76))
		*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 6268, 4))) = au
		af = ay
		goto l
	}
a:
	return 0
d:
	aB = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn26453(m, c+28)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn22744(m, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
q:
	if d == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(h))+1032))
	C = *I(p.Add(a, v(u(h))+1036))
	aR = 2200
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(2200), 4)))))
	ab = aS & -4
	aT = ab | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(2200), 4))), u(aT))
	ac = 1024
	if u(C) < u(ac) {
		goto v
	}
	s = ac
w:
	if aa == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	base.MemoryCopy(m, d+2212, aa, s)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3236, 4))) = s
	aU = ab + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(2200), 4))), u(aU))
	goto b
r:
	r = A
	goto s
v:
	s = C
	goto w
}
func Fn24119(m *base.Module, l0 int32) {
	a := m.M
	var O, b, c, P, Q, R, S, T, V, W, d, X, Y, h, A, Z i
	var l, C, aa, n, D, e, E, o, F, q, ab, r, s, ac, t, w i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, f, G i
	var ar, as, at, au, av, aw, ax, g, ay, H, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, K, x, aI, aJ, aK, aL, aM, y, z, aN, aO, aP, L i
	var aQ, N i
	var aR j
	_, _, _, _, _, _, _, _, _ = ad, ag, ai, al, an, aA, aC, aE, aL
	O = m.G0
	b = O - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	P = 1053
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4))), u(P))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	if Q != 3 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17827376, 4)))
	S = *I(p.Add(a, v(u(c))+44))
	T = *I(p.Add(a, v(u(c))+48))
	V = Fn20474(m, R, l0+776, c+44, S+T+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	d = Fn9626(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 0
	A = Fn64572(m, Y, 65536, h, h)
	a = m.M
	if A == h {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 1
f:
	Z = *I(p.Add(a, u(d)))
	l = 0
	C = Fn64572(m, Z, 2, l, l)
	a = m.M
	if C == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 13477
g:
	aa = *I(p.Add(a, u(d)))
	n = 0
	D = Fn64572(m, aa, 128, n, n)
	a = m.M
	if D == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1272
h:
	e = 29
i:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 1))))
	if E == 47 {
		goto b
	}
	if E == 92 {
		goto b
	}
	o = -1
	F = e + o
	if F != o {
		e = F
		goto i
	}
	q = o
j:
	ab = *I(p.Add(a, u(d)))
	r = 0
	s = Fn64572(m, ab, 64, r, r)
	a = m.M
	if s == r {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 28 - q
	*I(p.Add(a, u(s))) = q + 506235
k:
	ac = *I(p.Add(a, u(d)))
	t = 0
	w = Fn64572(m, ac, 256, t, t)
	a = m.M
	if w == t {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 7
	*I(p.Add(a, u(w))) = 240605
l:
	ad = Fn9627(m, d, 13477, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto m
	}
	al = Fn9629(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = Fn28509(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
n:
	Fn23834(m, l0+6388, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn25367(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = l0 + 776
	G = 0
	Fn15023(m, f, G, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15023(m, f, 1, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if at == 0 {
		goto o
	}
	Fn23150(m, l0+5852, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
o:
	Fn12239(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10284880
	Fn15035(m, f, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10281964
	Fn15035(m, f, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = l0 + 3128
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ay&15 != 0 {
		goto p
	}
	H = 0
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(H), base.Ui32(i(10))))
	if az == H {
		goto q
	}
p:
	aA = Fn9547(m, g, 0)
	a = m.M
q:
	Fn24089(m, l0+1264)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9550(m, g)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6252, 4)))
	if aD < 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+v(k[12]))) = 0
s:
	aE = Fn23926(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn23179(m, l0+6344)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn23179(m, l0+6348)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if x == K {
		goto c
	}
	aI = *I(p.Add(a, v(u(c))+204))
	if aI == 3 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i) i)(m, x, l0, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	y = K
t:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+9012+y)), 0, 4)))
	if z == 0 {
		goto u
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	m.T0[aO].(func(*base.Module, i))(m, z)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
u:
	L = y + 4
	if L != 24 {
		y = L
		goto t
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6536, 4)))
	if aQ != 0 {
		goto v
	}
	N = 1
w:
	*I(p.Add(a, v(u(l0))+v(k[13]))) = N
	m.G0 = b + 16
	return
d:
	*I(p.Add(a, v(u(c))+204)) = 0
	ai = Fn28314(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn28517(m, c)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto n
	}
a:
	return
b:
	q = e
	goto j
m:
	af = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn9629(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6260, 4))) = 0
	goto s
v:
	N = 3
	goto w
}
func Fn26436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, V, d, W, w, X, Y, Z, aa, x, ab, ac, h, ad, y, ae i
	var af, ag, z, k, g, c, A, C, ah, ai, n, aj, D, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, f, aw, ax, ay, az, E, aA i
	var l, aB, aC, o, F, aD, q, aE, aF, r, G, aG, aH, aI, H, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, K, aW, aX, L i
	var N, aY, O, s, e, aZ, a0, a1, a2, a3, a4, a5, P, a6, a7, a8 i
	var Q, a9, R, ba, T, bb i
	var bc, bd, be, bf, bg, bh j
	_, _, _, _, _, _, _ = ab, af, au, a2, a3, a4, a6
	t = 0
	V = m.G0
	d = V - 112
	m.G0 = d
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(t)
	*I(p.Add(a, v(u(d))+24)) = 80
	*I(p.Add(a, v(u(d))+20)) = 15060140
	*I(p.Add(a, v(u(d))+12)) = d + 29
	*I(p.Add(a, v(u(d))+16)) = t
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 594, 1))))
	if X != 1 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	Z = *I(p.Add(a, v(u(l0))+568))
	aa = *I(p.Add(a, v(u(l3))+4))
	x = Z + w<<5 + aa
	if u(x) <= u(Y) {
		goto f
	}
	ab = Fn28751(m, l3, x, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	h = l1 + 3128
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ad&15 != 0 {
		goto m
	}
	y = 0
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(y), base.Ui32(i(10))))
	if ae == y {
		goto n
	}
m:
	af = Fn9547(m, h, 0)
	a = m.M
n:
	ag = *I(p.Add(a, v(u(l0))+24))
	z = l2
	k = ag
	g = 0
o:
	if u(W+w<<2) <= u(k) {
		goto p
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	n = Fn9782(m, d, ah, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = Fn12269(m, l1+1264, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto q
	}
	if D != 0 {
		goto r
	}
	f = 0
s:
	aw = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aw {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ay = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
t:
	az = i(*B(p.Add(a, v(u(l0))+594)))
	if az != 1 {
		goto u
	}
	if f == 0 {
		goto v
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if 4 < u(E) {
		l = 243
		goto w
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 10809952, 4)))
	l = aA
w:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 1))))
	aC = *I(p.Add(a, v(u(f))+32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))) = b(aB)
	*I(p.Add(a, v(u(c))+236)) = l
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto c
	case 13, 14:
		goto g
	case 15:
		goto h
	default:
	}
	o = l + -245
	if 9 < u(o) {
		goto g
	}
	F = i(1) << (uint(o) % 32)
	if F&240 != 0 {
		goto x
	}
	if F&769 != 0 {
		goto h
	}
	if o == 1 {
		goto c
	}
g:
	aD = 0
	*B(p.Add(a, v(u(c))+244)) = b(aD)
	*I(p.Add(a, v(u(c))+236)) = 243
d:
	aH = Fn13197(m, c, l1, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	H = Fn13207(m, c, l1, d+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	aK = Fn13208(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+564))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	aO = Fn28764(m, l3, aM+g, aN-g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto b
	}
	aQ = Fn28763(m, l3, H)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto b
	}
	aS = *I(p.Add(a, v(u(c))+268))
	L = aS + 1
y:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4)))
	if N == 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(c))+280))
	O = N << 2
	s = aY
A:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aZ = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = aZ
	a0 = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = a0
	bd = *J(p.Add(a, v(u(c))+256))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 256, 8))) = bd
	base.MemoryCopy(m, e+192, c+192, i(40))
	be = *J(p.Add(a, v(u(c))+236))
	*J(p.Add(a, v(u(e))+236)) = be
	a1 = i(*B(p.Add(a, v(u(c))+244)))
	*B(p.Add(a, v(u(e))+244)) = b(a1)
	bf = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(e))+248)) = bf
	a2 = Fn9901(m, e+136, c+136)
	a = m.M
	a3 = Fn9992(m, e+24, c+24)
	a = m.M
	a4 = Fn9992(m, e+116, c+116)
	a = m.M
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4))) = a5
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, v(u(e))+44)) = bg
	P = O + -4
	if P != 0 {
		O = P
		s = s + 4
		goto A
	}
z:
	z = A
	k = k + 4
	g = L
	goto o
i:
	ba = i(*B(p.Add(a, v(u(d))+28)))
	if ba != 1 {
		goto B
	}
	T = 0
	*I(p.Add(a, v(u(d))+24)) = T
	*B(p.Add(a, v(u(d))+28)) = b(T)
	bb = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, bb)
	a = m.M
B:
	m.G0 = d + 112
	return R
C:
	R = 1
	goto i
a:
	a7 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if a8 != 1 {
		goto D
	}
	Q = 0
	*I(p.Add(a, v(u(d))+24)) = Q
	*B(p.Add(a, v(u(d))+28)) = b(Q)
	a9 = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, a9)
	a = m.M
D:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
b:
	a6 = Fn9550(m, h)
	a = m.M
	goto C
p:
	ap = i(*B(p.Add(a, v(u(l0))+594)))
	if ap != 1 {
		goto E
	}
	aq = *I(p.Add(a, v(u(l0))+564))
	ar = *I(p.Add(a, v(u(l0))+568))
	as = Fn28764(m, l3, aq+g, ar-g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto b
	}
E:
	au = Fn9550(m, h)
	a = m.M
	R = 0
	goto i
q:
	al = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < am {
		goto F
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	f = av
	goto s
u:
	aT = Fn13197(m, c, l1, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto b
	}
	if f == 0 {
		K = g
		goto G
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	K = aV + g
G:
	aW = Fn13208(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto b
	}
	L = K
	goto y
v:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	aF = *I(p.Add(a, v(u(c))+44))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))) = b(aE)
	*I(p.Add(a, v(u(c))+236)) = q
	switch q {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto e
	case 13, 14:
		goto j
	case 15:
		goto k
	default:
	}
	r = q + -245
	if 9 < u(r) {
		goto j
	}
	G = i(1) << (uint(r) % 32)
	if G&240 != 0 {
		goto H
	}
	if G&769 != 0 {
		goto k
	}
	if r == 1 {
		goto e
	}
j:
	aG = 0
	*B(p.Add(a, v(u(c))+244)) = b(aG)
	*I(p.Add(a, v(u(c))+236)) = 243
l:
	goto d
c:
	goto d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4))) = aC
	goto c
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4))) = 15060140
	goto d
e:
	goto l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4))) = aF
	goto e
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4))) = 15060140
	goto l
}
func Fn26687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, P, Q, o, R, r, S, T, U, c, x, V, W, X, Y, Z i
	var q, aa, s, ab, ac, ad, d, y, ae, af, ag, ah, g, ai, l, z i
	var aj, ak, al, f, am, an, ao, e, A, t, ap, h, C, aq, ar, D i
	var as, at, au, E, av, aw, ax, ay, F, k, G, H, az, aA, aB, aC i
	var aD, aE, aF, w i
	var K, L, N, O, aG, aH, aI j
	n = m.G0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 1168, 4)))
	if Q == 0 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = *I(p.Add(a, v(u(o))+4))
	if u(R-r) < 32 {
		goto h
	}
	*I(p.Add(a, v(u(o))+4)) = r + 32
	c = r
i:
	if c != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	return 1
b:
	*I(p.Add(a, v(u(l0))+20)) = 0
	return 1
c:
	ap = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 64, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	D = m.T0[ar].(func(*base.Module, i) i)(m, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 352, 4)))
	if at != 0 {
		goto k
	}
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 498, 1))) = b(au)
k:
	E = *I(p.Add(a, v(u(h))+16))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto l
	}
	F = 1
	k = *I(p.Add(a, v(u(h))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 288, 1))) = b(F)
	G = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 540, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = G
	H = *I(p.Add(a, v(u(k))+236))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 1112, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 544, 8)))
	az = *I(p.Add(a, v(u(H))+228))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 1440, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 552, 8))) = aG | aH | aI
	aA = Fn26499(m, k, l1, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		w = F
		goto d
	}
	aC = 1
	*B(p.Add(a, v(u(h))+24)) = b(aC)
e:
	w = 0
d:
	return w
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto m
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = *I(p.Add(a, v(u(q))+4))
	if u(aa-s) < 32 {
		goto n
	}
	*I(p.Add(a, v(u(q))+4)) = s + 32
	d = s
o:
	if d == 0 {
		goto b
	}
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = L
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(y)
	*I(p.Add(a, u(d))) = 10269440
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = L
	t = d
f:
	*I(p.Add(a, v(u(l0))+20)) = t
	goto c
h:
	S = Fn52150(m, o, 32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		c = S
		goto i
	}
	m.ExcPending = 0
	m.G0 = n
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
j:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = K
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = K
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(x)
	*I(p.Add(a, u(c))) = 10269440
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	goto c
m:
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	z = ai - l
	if ag != 77 {
		goto p
	}
	if u(z) < 24 {
		goto q
	}
	*I(p.Add(a, v(u(g))+4)) = l + 24
	f = l
r:
	if f == 0 {
		goto b
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = N
	*I(p.Add(a, u(f))) = 10812216
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = N
	t = f
	goto f
n:
	ab = Fn52150(m, q, 32)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		d = ab
		goto o
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if u(z) < 32 {
		goto s
	}
	*I(p.Add(a, v(u(g))+4)) = l + 32
	e = l
t:
	if e == 0 {
		goto b
	}
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = O
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(A)
	*I(p.Add(a, u(e))) = 10269440
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = O
	t = e
	goto f
q:
	aj = Fn52150(m, g, 24)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		f = aj
		goto r
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	am = Fn52150(m, g, 32)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		e = am
		goto t
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aD = *I(p.Add(a, v(u(l0))+20))
	aE = Fn27393(m, h, l1, aD, 0, 268435456, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		w = 1
		goto d
	}
	goto e
	goto e
}
func Fn27046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, P, b, l, r, c, Q, R, T, d, U, V, W, e, X, s i
	var Y, t, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, f, al i
	var w, am, x, an, ao, ap, aq, ar, as, at, au, av, aw, y, z, A i
	var ax, B, n, C, ay, az, g, aA, D, aB, E, aC, aD, aE, F, G i
	var h, aF, aG, H, aH, aI, K, aJ, aK, aL, aM, aN, aO, aP, k, aQ i
	var L, aR, N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, o, a2, a3 i
	var a4, a5, a6, a7 i
	var O, a8, a9, ba, bb j
	_, _, _, _, _, _, _, _ = R, X, Z, al, an, aA, aC, aQ
	q = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	l = q
	r = q
c:
	c = Fn9646(m, b+36, 1504125)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	R = Fn7953(m, c, base.I32_wrap_i64(O), base.I32_wrap_i64(j(v(O)>>32)))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = Fn9646(m, b+24, 1508999)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn7985(m, b+12, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	X = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	s = b + 12
f:
	Y = *I(p.Add(a, v(u(b))+16))
	if e < 0 {
		goto g
	}
	t = e
h:
	Z = Fn7953(m, d, s, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto i
	}
	af = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < af {
		goto j
	}
	ag = *I(p.Add(a, v(u(b))+12))
	ah = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
j:
	Fn7959(m, d, 33)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn7985(m, b+12, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+12))
	f = i(*S(p.Add(a, v(u(b))+23)))
	al = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	w = b + 12
l:
	am = *I(p.Add(a, v(u(b))+16))
	if f < 0 {
		goto m
	}
	x = f
n:
	an = Fn7953(m, d, w, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto o
	}
	at = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < at {
		goto p
	}
	au = *I(p.Add(a, v(u(b))+12))
	av = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, au, av&2147483647)
	a = m.M
p:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if y < 0 {
		goto q
	}
	z = y
r:
	A = 64 - z
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if B < 0 {
		goto s
	}
	n = B
t:
	if u(A) < u(n) {
		goto u
	}
	C = n
v:
	Fn7968(m, c, C, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = i(*S(p.Add(a, v(u(b))+35)))
	aA = base.B2i32(g < 0)
	if g < 0 {
		goto w
	}
	D = d
x:
	aB = *I(p.Add(a, v(u(b))+28))
	if g < 0 {
		goto y
	}
	E = g
z:
	aC = Fn7953(m, c, D, E)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	G = l2
A:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aF = base.B2i32(h == F)
	if h == F {
		goto B
	}
	aG = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aI = i(*S(p.Add(a, v(u(b))+47)))
	if aI < aG {
		goto C
	}
	K = c
D:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i) i)(m, H, K, aK)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		G = h
		goto A
	}
	o = r
E:
	a2 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < a2 {
		goto F
	}
	a3 = *I(p.Add(a, u(d)))
	a4 = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
F:
	a5 = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < a5 {
		goto G
	}
	a6 = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
G:
	if aF == 0 {
		l = l + 1
		r = o
		goto c
	}
	m.G0 = b + 48
	return o
b:
	aY = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < aZ {
		goto H
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a1 = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
d:
	return 0
I:
	o = aS
	goto E
a:
	aU = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aV {
		goto J
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aX = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto b
i:
	ab = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ac {
		goto K
	}
	ad = *I(p.Add(a, v(u(b))+12))
	ae = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
e:
	s = W
	goto f
g:
	t = Y
	goto h
o:
	ap = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < aq {
		goto L
	}
	ar = *I(p.Add(a, v(u(b))+12))
	as = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ar, as&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
k:
	w = ak
	goto l
m:
	x = am
	goto n
q:
	z = aw
	goto r
s:
	n = ax
	goto t
u:
	C = A
	goto v
w:
	D = az
	goto x
y:
	E = aB
	goto z
B:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = i(*S(p.Add(a, v(u(b))+47)))
	aQ = base.B2i32(k < 0)
	if k < 0 {
		goto M
	}
	L = c
N:
	aR = *I(p.Add(a, v(u(b))+40))
	if k < 0 {
		goto O
	}
	N = k
P:
	aS = Fn52155(m, l3, L, N)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto I
C:
	K = aH
	goto D
M:
	L = aP
	goto N
O:
	N = aR
	goto P
}
func Fn27359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, aj, e, ak, al, s, am, G, an, H, ao, ap, g, d, K, aq i
	var h, ar, L, N, k, o, as, A, t, at, au, w, av, O, aw, P i
	var ax, x, ay, Q, az, R, aA, aB, aC, T, q, c, aD, C, U, V i
	var aE, aF, W, aG, X, Y, Z, aH, aI, aJ, aK, aL, aM, l, aN, n i
	var y, aa, ab, D, aO, ac, z, ad, aP, E, aQ, ae, aR, af, ag i
	var aS, aT j
	var ah, ai f
	_, _, _ = am, av, ay
	r = 0
	aj = m.G0
	e = aj - 32
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	am = base.B2i32(s < r)
	if s < r {
		goto j
	}
	G = l2
k:
	an = *I(p.Add(a, v(u(l2))+4))
	if s < r {
		goto l
	}
	H = s
m:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[ao].(func(*base.Module, i, i, i, i, i))(m, ak, G, H, e+8, e+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(e))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	if d != 0 {
		goto n
	}
	q = r
b:
	c = Fn27362(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	C = 0
	*I(p.Add(a, u(c))) = C
	U = 16
	V = l3 + 8
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 4))) = aE
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aS
	*J(p.Add(a, u(l3))) = 0
	*I(p.Add(a, u(V))) = C
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aF
	*I(p.Add(a, v(u(e))+12)) = l1 + U
	ah = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	W = 1
	*B(p.Add(a, v(u(e))+16)) = b(W)
	aG = *I(p.Add(a, v(u(l1))+20))
	ai = base.F32_convert_i32_u(aG + W)
	if d == C {
		goto o
	}
	if base.F32_lt(base.F32_mul(ah, base.F32_convert_i32_u(d)), ai) == 0 {
		n = d
		y = q
		goto c
	}
o:
	X = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	Y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ai, ah)))
	if u(Y) < u(X) {
		goto p
	}
	Z = Y
q:
	Fn27364(m, l1, Z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto r
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto s
	}
	n = l
	y = (l + -1) & g
c:
	aa = *I(p.Add(a, u(l1)))
	ab = aa + y<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if D != 0 {
		goto t
	}
	aO = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(c))) = aO
	*I(p.Add(a, v(u(l1))+12)) = c
	*I(p.Add(a, u(ab))) = l1 + 12
	ac = *I(p.Add(a, u(c)))
	if ac == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = n + -1
	if n&ad != 0 {
		goto u
	}
	E = z & ad
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+E<<2)), 0, 4))) = c
d:
	ae = 1
	aR = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aR + ae
	af = c
	ag = ae
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ag)
	*I(p.Add(a, u(l0))) = af
	m.G0 = e + 32
	return
j:
	G = al
	goto k
l:
	H = an
	goto m
a:
	return
n:
	K = base.I32_popcnt(d)
	if 1 < u(K) {
		goto w
	}
	h = (d + -1) & g
f:
	ar = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ar+h<<2)), 0, 4)))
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
x:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if o == g {
		goto y
	}
	if 1 < u(K) {
		goto z
	}
	A = o & (d + -1)
g:
	if A == h {
		goto h
	}
	q = h
	goto b
w:
	if u(g) < u(d) {
		h = g
		goto f
	}
	aq = base.I32_rem_u_s(g, d)
	h = aq
	goto f
A:
	q = h
	goto b
h:
	T = *I(p.Add(a, u(k)))
	if T != 0 {
		k = T
		goto x
	}
	goto A
y:
	t = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	av = base.B2i32(w < t)
	if w < t {
		goto B
	}
	O = k + 8
C:
	aw = *I(p.Add(a, v(u(k))+12))
	if w < t {
		goto D
	}
	P = w
E:
	ax = *I(p.Add(a, u(l2)))
	x = i(*S(p.Add(a, v(u(l2))+11)))
	ay = base.B2i32(x < 0)
	if x < 0 {
		goto F
	}
	Q = l2
G:
	az = *I(p.Add(a, v(u(l2))+4))
	if x < 0 {
		goto H
	}
	R = x
I:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i, i, i) i)(m, at, O, P, Q, R)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		af = k
		ag = t
		goto v
	}
	goto h
z:
	if u(o) < u(d) {
		A = o
		goto g
	}
	as = base.I32_rem_u_s(o, d)
	A = as
	goto g
B:
	O = au
	goto C
D:
	P = aw
	goto E
F:
	Q = ax
	goto G
H:
	R = az
	goto I
r:
	aI = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 1))))
	if aJ != 1 {
		goto J
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aK {
		goto i
	}
	aL = *I(p.Add(a, v(u(c))+8))
	aM = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
i:
	Fn9058(m, c)
	a = m.M
K:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
p:
	Z = X
	goto q
J:
	if c == 0 {
		goto K
	}
	goto i
s:
	if !(u(l) <= u(g)) {
		n = l
		y = g
		goto c
	}
	aN = base.I32_rem_u_s(g, l)
	n = l
	y = aN
	goto c
t:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(c))) = aQ
	*I(p.Add(a, u(D))) = c
	goto d
u:
	if u(z) < u(n) {
		E = z
		goto e
	}
	aP = base.I32_rem_u_s(z, n)
	E = aP
	goto e
}
func Fn27459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, Y, c, Z, aa, ab, ac, n, z, o, f, h, d, ad, ae i
	var A, C, af, ag, ah, e, D, ai, aj, ak, q, al, am, k, r, an i
	var ao, ap, s, aq, t, E, F, ar, as, G, at, au, l, av, aw, ax i
	var ay, w, az, aA, aB, aC, aD, aE, H, aF, aG, aH, aI, aJ, aK, aL i
	var aM, K, aN, aO, aP, aQ, x, aR, aS, aT, aU, aV, aW, L, aX, aY i
	var N, aZ, a0, O, P, a1, a2, y, a3, a4, a5, a6, a7, a8, Q, a9 i
	var ba, bb, bc, bd, be, g i
	var R, S, T, U, V, W j
	X = m.G0
	b = X - 80
	m.G0 = b
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 68, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	if Z == 0 {
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 4)))
	ab = Fn25537(m, aa, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		g = 1
		goto b
	}
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = c + 32
	o = b + 56
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	R = 32
	S = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.I64_extend_i32_u(h)<<(uint(R)%64) | S
	d = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(o))) = base.I64_extend_i32_u(d)<<(uint(R)%64) | S
	if d == h {
		goto e
	}
	ad = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	A = 2
	C = ad + ae<<(uint(A)%32)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(d)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+d&255<<(uint(A)%32))), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 109, 1))))
	if ah != 1 {
		q = d
		goto c
	}
	e = d + 1
h:
	if h == e {
		goto i
	}
	D = 1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(e)>>6)&67108860)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+e&255<<2)), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 109, 1))))
	if ak != D {
		goto j
	}
	e = e + D
	goto h
b:
	m.G0 = b + 80
	return g
a:
	return 0
k:
	al = *I(p.Add(a, v(u(l0))+72))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if z == am {
		goto f
	}
	k = z
l:
	r = *I(p.Add(a, v(u(b))+60))
	an = *I(p.Add(a, v(u(c))+40))
	if r == an {
		goto f
	}
	ao = *I(p.Add(a, u(n)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	s = 2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap<<(uint(s)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aq+k&255<<(uint(s)%32))), 0, 4)))
	E = k + 1
	F = *I(p.Add(a, v(u(b))+56))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	G = ar + as<<(uint(s)%32)
	at = *I(p.Add(a, v(u(b))+68))
m:
	au = *I(p.Add(a, v(u(b))+60))
	l = au + 1
	*I(p.Add(a, v(u(b))+60)) = l
	if l == at {
		goto n
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(l)>>6)&67108860)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+l&255<<2)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 109, 1))))
	if ax != 0 {
		goto m
	}
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(r)>>6)&67108860)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ay+r&255<<2)), 0, 4)))
	if w == 0 {
		goto o
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = T
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 300, 4)))
	*J(p.Add(a, v(u(b))+32)) = T
	if aB != 0 {
		goto p
	}
	H = 6
q:
	aF = m.T0[aE].(func(*base.Module, i, i, i, i) i)(m, w, b+32, H, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto d
	}
o:
	if t == 0 {
		goto r
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = U
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 300, 4)))
	*J(p.Add(a, v(u(b))+24)) = U
	if aJ != 0 {
		goto s
	}
	K = 6
t:
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, t, b+24, K, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto d
	}
r:
	aP = *I(p.Add(a, v(u(l0))+72))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if E != aQ {
		k = E
		goto l
	}
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4)))
	if x == 0 {
		goto u
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 300, 4)))
	*J(p.Add(a, v(u(b))+16)) = V
	if aT != 0 {
		goto v
	}
	L = 6
w:
	aX = m.T0[aW].(func(*base.Module, i, i, i, i) i)(m, x, b+16, L, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto d
	}
u:
	N = *I(p.Add(a, v(u(c))+140))
	*I(p.Add(a, v(u(b))+44)) = N
	aZ = *I(p.Add(a, v(u(c))+144))
	*I(p.Add(a, v(u(b))+48)) = aZ
	a0 = *I(p.Add(a, v(u(c))+148))
	if N != 0 {
		goto x
	}
	O = b + 48
y:
	*I(p.Add(a, v(u(b))+52)) = O
	P = 1
	a1 = Fn25534(m, b+44, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		g = P
		goto b
	}
	y = *I(p.Add(a, v(u(c))+352))
	if y == 0 {
		goto z
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	W = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = W
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = W
	if a5 != 0 {
		goto A
	}
	Q = 6
B:
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, y, b+8, Q, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		g = P
		goto b
	}
z:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, l2, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = bd
	goto b
e:
	goto k
c:
	*I(p.Add(a, v(u(o))+4)) = q
	goto e
j:
	q = e + 0
	goto c
i:
	q = h
	goto c
d:
	g = 1
	goto b
p:
	H = 5
	goto q
s:
	K = 5
	goto t
v:
	L = 5
	goto w
x:
	O = a0
	goto y
A:
	Q = 5
	goto B
}
func Fn28246(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, c, h, l, F, f, G, K, L, N, O, P, Q, r, R, S i
	var g, T, U, V, n, W, X, Y, Z, s, aa, ab, ac, t, ad, ae i
	var af, ag, ah, w, ai, aj, ak, al, am, an, ao, ap, aq, x, ar, y i
	var as, z, at, o, A, e, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, C, q, aL, D, aM, d i
	var aN, aO, aP, aQ j
	_ = ak
	E = m.G0
	c = E - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h
	l = 1
	F = m.G1
	f = F + 384
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, h, G, c+28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = l
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+v(k[14])))
	Q = *I(p.Add(a, u(f)))
	r = 0
	R = Fn9863(m, P, Q, 15, r, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		d = l
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+v(k[14])))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 111, 1))))
	if T&5 != 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(c))+28))
	if g == U {
		goto h
	}
g:
	*I(p.Add(a, u(c))) = 938199
	Fn52178(m, 1210, 0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = l
b:
	m.G0 = c + 32
	return d
a:
	return 0
h:
	n = 1
	W = *I(p.Add(a, u(g)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 544, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, g, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = n
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+v(k[14])))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 188, 4)))
	aN = m.T0[ab].(func(*base.Module, i) j)(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if aN != 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+24)) = b(t)
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	ad = *I(p.Add(a, v(u(l0))+v(k[14])))
	*I(p.Add(a, v(u(c))+4)) = ad
	ae = Fn17311(m, c+4, 0, c+8, 414312, l0+544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto i
	}
	if ae != 0 {
		goto j
	}
	x = 1
	*B(p.Add(a, v(u(l0))+v(k[15]))) = b(x)
	ar = i(*B(p.Add(a, v(u(c))+24)))
	if ar != x {
		goto d
	}
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	*B(p.Add(a, v(u(c))+24)) = b(y)
	as = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, as)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l0))+v(k[16])))
	if z == 0 {
		goto k
	}
	at = *I(p.Add(a, v(u(l0))+v(k[17])))
	o = at
	A = z << 2
l:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if au != 1 {
		goto e
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 142, 2))))
	if av != 2 {
		goto m
	}
	aw = *I(p.Add(a, u(f)))
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ay+az<<2)), 0, 4)))
	aB = Fn17406(m, aw, aA, e+152, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
m:
	aD = i(*H(p.Add(a, v(u(e))+140)))
	if aD != 2 {
		goto e
	}
	aE = *I(p.Add(a, u(f)))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 48, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG+aH<<2)), 0, 4)))
	aJ = Fn17406(m, aE, aI, e+192, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto f
	}
e:
	C = A + -4
	if C != 0 {
		o = o + 4
		A = C
		goto l
	}
k:
	d = 0
	goto b
f:
	d = 1
	goto b
j:
	q = 1
	aL = i(*B(p.Add(a, v(u(c))+24)))
	if aL != q {
		d = q
		goto b
	}
	D = 0
	*I(p.Add(a, v(u(c))+20)) = D
	*B(p.Add(a, v(u(c))+24)) = b(D)
	aM = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aM)
	a = m.M
	d = q
	goto b
c:
	aj = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	if aj == 0 {
		goto n
	}
	m.ExcPending = 1
	goto a
i:
	ag = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ah != 1 {
		goto o
	}
	w = 0
	*I(p.Add(a, v(u(c))+20)) = w
	*B(p.Add(a, v(u(c))+24)) = b(w)
	ai = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ai)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
o:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto c
n:
	m.G0 = c
	ak = Fn9042(m, i(aP))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn25232(m, 414312)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto p
	}
	Fn9043(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = n
	goto b
p:
	an = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		{
			m.ExcTag = u(an)
			m.ExcVals[0] = v(aQ)
			m.ExcPending = 1
		}
		goto a
	}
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
func Fn30079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32 {
	a := m.M
	var a8, b, a9, s, Y, ba, bb, t, Z, bc, bd, w, aa, be, bf, x i
	var ab, bg, aw, bh, ax, ac, bi, bj, ay, ad, bk, ae, bl, az, af, bm i
	var ag, bn, ah, bo, ai, aA, aj, aB, aC, G, y, H, z, aD, aE, bp i
	var A, ak, bq, aF, br, B, al, bs, aG i
	var aH, aI, aJ, aK, bt, bu, e, bv, I, K, bw, bx, by, bz, n, bA d
	var bB, f, bC, L, N, bD, bE, bF, bG, o, bH, O, P, bI, bJ, bK d
	var bL, q, bM, bN, Q, R, bO, bP, bQ, bR, r, bS, bT, bU, bV, bW d
	var bX, am, bY, bZ, an, b0, b1, aL, b2, ao, aM, aN, aO, aP, aQ, aR d
	var aS, h, C, b3, b4, b5, E, b6, ap, g, F, S, T, aT, b7, aU d
	var b8, aV, b9, aW, ca, aX, cb, aY, cc, aZ, cd, a0, ce, a1, aq, ar d
	var a2, as, at, a3, cf, a4, c, cg, a5, ch, U, V, ci, cj, ck, cl d
	var k, au, a6, cm, W, X, cn, co, cp, cq, l, cr d
	var a7, av j
	a8 = m.G0
	b = a8 - 48
	m.G0 = b
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = base.F64_sub(bt, bu)
	a9 = m.G0
	s = a9 - 16
	m.G0 = s
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto j
	}
	if u(Y) < 1045430272 {
		n = e
		goto b
	}
	bv = Fn11985(m, e, d(0), 0)
	a = m.M
	n = bv
b:
	m.G0 = s + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = base.F64_sub(bA, bB)
	bb = m.G0
	t = bb - 16
	m.G0 = t
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto k
	}
	if u(Z) < 1045430272 {
		o = f
		goto c
	}
	bC = Fn11985(m, f, d(0), 0)
	a = m.M
	o = bC
c:
	m.G0 = t + 16
	*D(p.Add(a, v(u(b))+32)) = o
	bd = m.G0
	w = bd - 16
	m.G0 = w
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto l
	}
	if u(aa) < 1044816030 {
		q = d(1)
		goto d
	}
	bH = Fn11982(m, e, d(0))
	a = m.M
	q = bH
d:
	m.G0 = w + 16
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(base.F64_mul(aJ, bM), base.F64_mul(aK, q))
	bf = m.G0
	x = bf - 16
	m.G0 = x
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto m
	}
	if u(ab) < 1044816030 {
		r = d(1)
		goto e
	}
	bN = Fn11982(m, f, d(0))
	a = m.M
	r = bN
e:
	m.G0 = x + 16
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(base.F64_mul(aH, bS), base.F64_mul(aI, r))
	*J(p.Add(a, v(u(b))+8)) = 0
	aw = 1
	bh = m.G0
	ax = 16
	ac = bh - ax
	m.G0 = ac
	bi = Fn29441(m, b+40, b+8, ac+15)
	a = m.M
	m.G0 = ac + ax
	if bi != 0 {
		ae = aw
		goto n
	}
	bj = m.G0
	ay = 16
	ad = bj - ay
	m.G0 = ad
	bk = Fn29441(m, b+24, b+8, ad+15)
	a = m.M
	m.G0 = ad + ay
	ae = bk
n:
	bl = m.G0
	az = 16
	af = bl - az
	m.G0 = af
	bm = Fn29441(m, b+32, b+8, af+15)
	a = m.M
	m.G0 = af + az
	if bm != 0 {
		ai = aw
		goto o
	}
	ag = 16
	bn = m.G0
	ah = bn - ag
	m.G0 = ah
	bo = Fn29441(m, b+ag, b+8, ah+15)
	a = m.M
	m.G0 = ah + ag
	ai = bo
o:
	aA = ae & ai
	if aA != 0 {
		goto p
	}
	if ae == 0 {
		goto q
	}
	bT = *D(p.Add(a, v(u(b))+32))
	bU = *D(p.Add(a, v(u(b))+16))
	bV = *D(p.Add(a, u(l0)))
	F = bV
	S = d(0)
	T = base.F64_div(bT, bU)
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 8))) = F
	if base.F64_gt(F, d(0)) != 0 {
		goto r
	}
	aT = d(3.141592653589793)
s:
	*D(p.Add(a, u(b))) = base.F64_add(F, aT)
	b7 = Fn29860(m, l0, l14)
	a = m.M
	aU = base.F64_abs(b7)
	b8 = Fn29860(m, l1, l14)
	a = m.M
	aV = base.F64_abs(b8)
	b9 = Fn29860(m, l2, l14)
	a = m.M
	aW = base.F64_abs(b9)
	ca = Fn29860(m, l3, l14)
	a = m.M
	aX = base.F64_abs(ca)
	cb = Fn29860(m, l0, b)
	a = m.M
	aY = base.F64_abs(cb)
	cc = Fn29860(m, l1, b)
	a = m.M
	aZ = base.F64_abs(cc)
	cd = Fn29860(m, l2, b)
	a = m.M
	a0 = base.F64_abs(cd)
	ce = Fn29860(m, l3, b)
	a = m.M
	a1 = base.F64_abs(ce)
	if base.F64_lt(a1, a0) != 0 {
		goto t
	}
	aq = a0
u:
	if base.F64_lt(aZ, aY) != 0 {
		goto v
	}
	ar = aY
w:
	if base.F64_lt(ar, aq) != 0 {
		goto x
	}
	a2 = ar
y:
	if base.F64_lt(aX, aW) != 0 {
		goto z
	}
	as = aW
A:
	if base.F64_lt(aV, aU) != 0 {
		goto B
	}
	at = aU
C:
	if base.F64_lt(at, as) != 0 {
		goto D
	}
	a3 = at
E:
	if base.F64_lt(a2, a3) != 0 {
		goto F
	}
	cf = *D(p.Add(a, u(l14)))
	c = cf
G:
	z = base.F64_ge(base.F64_abs(S), base.F64_abs(T))
	if z != 0 {
		goto H
	}
	aD = l10
I:
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	if z != 0 {
		goto J
	}
	aE = l8
K:
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	bp = m.G0
	A = bp - 16
	m.G0 = A
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		goto L
	}
	if u(ak) < 1045430272 {
		k = c
		goto f
	}
	ch = Fn11985(m, c, d(0), 0)
	a = m.M
	k = ch
f:
	m.G0 = A + 16
	if z != 0 {
		goto M
	}
	au = T
N:
	if z != 0 {
		goto O
	}
	aF = l9
P:
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	br = m.G0
	B = br - 16
	m.G0 = B
	al = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(al) {
		goto Q
	}
	if u(al) < 1044816030 {
		l = d(1)
		goto g
	}
	cm = Fn11982(m, c, d(0))
	a = m.M
	l = cm
g:
	m.G0 = B + 16
	if z != 0 {
		goto R
	}
	aG = l11
S:
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l15)), 0, 8))) = base.F64_div(base.F64_add(base.F64_mul(base.F64_mul(cg, au), base.F64_add(base.F64_mul(a6, l), base.F64_mul(k, a5))), base.F64_sub(base.F64_mul(k, a6), base.F64_mul(l, a5))), base.F64_mul(au, cr))
p:
	m.G0 = b + 48
	return aA ^ 1
j:
	if !(u(Y) < 2146435072) {
		n = base.F64_sub(e, e)
		goto b
	}
	ba = Fn11984(m, e, s)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	K = *D(p.Add(a, u(s)))
	switch ba & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	bw = Fn11985(m, K, I, 1)
	a = m.M
	n = bw
	goto b
V:
	bz = Fn11982(m, K, I)
	a = m.M
	n = base.F64_neg(bz)
	goto b
U:
	by = Fn11985(m, K, I, 1)
	a = m.M
	n = base.F64_neg(by)
	goto b
T:
	bx = Fn11982(m, K, I)
	a = m.M
	n = bx
	goto b
k:
	if !(u(Z) < 2146435072) {
		o = base.F64_sub(f, f)
		goto c
	}
	bc = Fn11984(m, f, t)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	N = *D(p.Add(a, u(t)))
	switch bc & 3 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	bD = Fn11985(m, N, L, 1)
	a = m.M
	o = bD
	goto c
Y:
	bG = Fn11982(m, N, L)
	a = m.M
	o = base.F64_neg(bG)
	goto c
X:
	bF = Fn11985(m, N, L, 1)
	a = m.M
	o = base.F64_neg(bF)
	goto c
W:
	bE = Fn11982(m, N, L)
	a = m.M
	o = bE
	goto c
l:
	if !(u(aa) < 2146435072) {
		q = base.F64_sub(e, e)
		goto d
	}
	be = Fn11984(m, e, w)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	P = *D(p.Add(a, u(w)))
	switch be & 3 {
	default:
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	}
	bI = Fn11982(m, P, O)
	a = m.M
	q = bI
	goto d
ab:
	bL = Fn11985(m, P, O, 1)
	a = m.M
	q = bL
	goto d
aa:
	bK = Fn11982(m, P, O)
	a = m.M
	q = base.F64_neg(bK)
	goto d
Z:
	bJ = Fn11985(m, P, O, 1)
	a = m.M
	q = base.F64_neg(bJ)
	goto d
m:
	if !(u(ab) < 2146435072) {
		r = base.F64_sub(f, f)
		goto e
	}
	bg = Fn11984(m, f, x)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	R = *D(p.Add(a, u(x)))
	switch bg & 3 {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	}
	bO = Fn11982(m, R, Q)
	a = m.M
	r = bO
	goto e
ae:
	bR = Fn11985(m, R, Q, 1)
	a = m.M
	r = bR
	goto e
ad:
	bQ = Fn11982(m, R, Q)
	a = m.M
	r = base.F64_neg(bQ)
	goto e
ac:
	bP = Fn11985(m, R, Q, 1)
	a = m.M
	r = base.F64_neg(bP)
	goto e
q:
	bW = *D(p.Add(a, v(u(b))+40))
	bX = *D(p.Add(a, v(u(b))+24))
	am = base.F64_div(bW, bX)
	if ai != 0 {
		bY = *D(p.Add(a, u(l2)))
		F = bY
		S = am
		T = d(0)
		goto h
	}
	bZ = *D(p.Add(a, u(l7)))
	an = base.F64_mul(am, bZ)
	b0 = *D(p.Add(a, v(u(b))+32))
	b1 = *D(p.Add(a, v(u(b))+16))
	aL = base.F64_div(b0, b1)
	b2 = *D(p.Add(a, u(l11)))
	ao = base.F64_mul(aL, b2)
	aM = base.F64_mul(an, ao)
	aN = base.F64_div(aK, aJ)
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aP = base.F64_div(aI, aH)
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	h = base.F64_add(base.F64_mul(aM, base.F64_sub(base.F64_mul(aN, aO), base.F64_mul(aP, aQ))), base.F64_sub(base.F64_mul(an, aR), base.F64_mul(ao, aS)))
	C = base.F64_sub(base.F64_sub(base.F64_mul(an, aQ), base.F64_mul(ao, aO)), base.F64_mul(aM, base.F64_sub(base.F64_mul(aN, aS), base.F64_mul(aP, aR))))
	if base.F64_eq(C, C)&base.F64_eq(h, h) != 0 {
		goto af
	}
	g = base.F64_add(h, C)
a:
	F = g
	S = am
	T = aL
	goto h
af:
	a7 = base.I64_reinterpret_f64(C)
	aj = base.I32_wrap_i64(j(v(a7) >> 32))
	aB = base.I32_wrap_i64(a7)
	if aj+-1072693248|aB == 0 {
		b3 = Fn11980(m, h)
		a = m.M
		g = b3
		goto a
	}
	aC = i(u(aj)>>30) & 2
	av = base.I64_reinterpret_f64(h)
	G = aC | base.I32_wrap_i64(j(v(av)>>63))
	y = base.I32_wrap_i64(j(v(av)>>32)) & 2147483647
	if y|base.I32_wrap_i64(av) != 0 {
		goto ag
	}
	switch G {
	default:
		ap = h
	case 2:
		goto ah
	case 3:
		goto ai
	}
i:
	g = ap
	goto a
ag:
	H = aj & 2147483647
	if H|aB != 0 {
		goto aj
	}
	g = base.F64_copysign(d(1.5707963267948966), h)
	goto a
ai:
	g = d(-3.141592653589793)
	goto a
ah:
	g = d(3.141592653589793)
	goto a
aj:
	if H != 2146435072 {
		goto ak
	}
	if y == 2146435072 {
		b4 = *D(p.Add(a, base.MemoryEA(m, v(u(G<<3)), 9826144, 8)))
		g = b4
		goto a
	}
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(G<<3)), 9826176, 8)))
	ap = b6
	goto i
ak:
	if y == 2146435072 {
		goto al
	}
	if u(y) <= u(H+67108864) {
		goto am
	}
al:
	g = base.F64_copysign(d(1.5707963267948966), h)
	goto a
am:
	if aC == 0 {
		goto an
	}
	if u(y+67108864) < u(H) {
		E = d(0)
		goto ao
	}
an:
	b5 = Fn11980(m, base.F64_abs(base.F64_div(h, C)))
	a = m.M
	E = b5
ao:
	switch G {
	default:
		ap = E
		goto i
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
	}
	g = base.F64_add(base.F64_add(E, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aq:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(E, d(-1.2246467991473532e-16)))
	goto a
ap:
	g = base.F64_neg(E)
	goto a
r:
	aT = d(-3.141592653589793)
	goto s
F:
	a4 = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(l14))) = a4
	c = a4
	goto G
t:
	aq = a1
	goto u
v:
	ar = aZ
	goto w
x:
	a2 = aq
	goto y
z:
	as = aX
	goto A
B:
	at = aV
	goto C
D:
	a3 = as
	goto E
H:
	aD = l6
	goto I
J:
	aE = l4
	goto K
L:
	if !(u(ak) < 2146435072) {
		k = base.F64_sub(c, c)
		goto f
	}
	bq = Fn11984(m, c, A)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	V = *D(p.Add(a, u(A)))
	switch bq & 3 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	}
	ci = Fn11985(m, V, U, 1)
	a = m.M
	k = ci
	goto f
at:
	cl = Fn11982(m, V, U)
	a = m.M
	k = base.F64_neg(cl)
	goto f
as:
	ck = Fn11985(m, V, U, 1)
	a = m.M
	k = base.F64_neg(ck)
	goto f
ar:
	cj = Fn11982(m, V, U)
	a = m.M
	k = cj
	goto f
M:
	au = S
	goto N
O:
	aF = l5
	goto P
Q:
	if !(u(al) < 2146435072) {
		l = base.F64_sub(c, c)
		goto g
	}
	bs = Fn11984(m, c, B)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	X = *D(p.Add(a, u(B)))
	switch bs & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	cn = Fn11982(m, X, W)
	a = m.M
	l = cn
	goto g
aw:
	cq = Fn11985(m, X, W, 1)
	a = m.M
	l = cq
	goto g
av:
	cp = Fn11982(m, X, W)
	a = m.M
	l = base.F64_neg(cp)
	goto g
au:
	co = Fn11985(m, X, W, 1)
	a = m.M
	l = base.F64_neg(co)
	goto g
R:
	aG = l7
	goto S
}
func Fn32929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, aJ, c, t, ah, aK, aL, aM, aN, w, e, aO, aP, k, ai, O i
	var P, g, f, aQ, aR, aS, aT, aU, aV, aj, aW, aX, ak, aY, aZ, al i
	var am, a0, a1, an, ao, ap, Q, a2, aq, ar, as, a3, a4, a5, a6, a7 i
	var a8, R, at, a9, au, z, ba, bb, bc, bd, S, T, U, be, n, bf i
	var bg, bh, bi, A, av, aw, C, V, W, X, bj, o, bk, bl, bm, bn i
	var E, ax, F, Y, bo, bp, bq, br, Z, aa, bs, q, bt, bu, bv, bw i
	var G, H, ay, az, K, ab, ac, bx, r, by, bz, bA, bB, x, L, ad i
	var ae, y, bC, bD, l, af, bE, bF, bG, bH, aA, bI, aB, bJ, bK, aC i
	var aD, aE, aF, s, aG, bL, aH, aI, bM, h i
	var ag, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	var bZ, b0, b1, b2, b3, b4, b5, b6 d
	N = 0
	aJ = m.G0
	c = aJ - 224
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if t == N {
		h = N
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 96, 1))))
	if aK != 1 {
		goto k
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aM = *I(p.Add(a, v(u(ah))+72))
	if aL == aM {
		goto l
	}
k:
	aN = Fn32994(m, l0)
	a = m.M
	if base.B2i32(aN == 2) == 0 {
		h = N
		goto a
	}
l:
	w = 0
	e = c + 200
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	ai = Fn32994(m, l0)
	a = m.M
	O = base.B2i32(ai == 2)
	P = 0
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ag
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 4)))
	f = *I(p.Add(a, v(u(k))+204))
	aQ = *I(p.Add(a, v(u(k))+180))
	aR = *I(p.Add(a, v(u(k))+184))
	if aQ|aR != 0 {
		goto m
	}
	aS = *I(p.Add(a, u(k)))
	if aS != 2 {
		goto n
	}
	*I(p.Add(a, u(e))) = 2
	aT = i(*B(p.Add(a, v(u(k))+169)))
	if aT != 0 {
		goto o
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aU = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aU
	aV = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aV
	aj = l3 + 64
	aW = Fn29296(m, aO, aj)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aW)
	aX = Fn29296(m, aP, aj)
	a = m.M
	ak = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ak))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ak))
	*B(p.Add(a, v(u(e))+10)) = b(aX)
c:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 225, 1))))
	a3 = Fn32994(m, l0)
	a = m.M
	if base.B2i32(a3 == 2) == 0 {
		h = w
		goto a
	}
	if t == 1 {
		goto p
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if a4 != 1 {
		h = w
		goto a
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if a5&1 == 0 {
		goto h
	}
	h = w
a:
	m.G0 = c + 224
	return h
m:
	ap = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ap))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ap))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == Q))
	a2 = base.B2i32(f == Q)
	*B(p.Add(a, v(u(e))+9)) = b(a2)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == Q {
		goto q
	}
	aq = 1
r:
	if ai == 2 {
		goto s
	}
	ar = 1
t:
	*I(p.Add(a, u(e))) = ar
	goto c
n:
	a0 = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, u(e))) = a0
	a1 = Fn29628(m, g, P)
	a = m.M
	an = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == an))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == an))
	*I(p.Add(a, v(u(e))+4)) = a1
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ao))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ao))
	goto c
o:
	aY = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aY
	aZ = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aZ
	al = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != al))
	am = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != am))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != am))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != al))
	goto c
q:
	aq = 3
	goto r
s:
	ar = aq
	goto t
h:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = bO
	base.MemoryCopy(m, c+56, l2+24, i(144))
	a8 = *I(p.Add(a, u(k)))
	if u(a8) < 2 {
		goto u
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(R)
	if as&R != 0 {
		goto v
	}
	at = R
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = at
x:
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = aC
	aD = base.B2i32(t != 1)
	if t != 1 {
		goto y
	}
	aE = aC
z:
	aF = l3 + aE
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(aF+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(aF+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bS
	s = l3 + aD*56
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(s+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = bU
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(s+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bW
	*I(p.Add(a, v(u(c))+128)) = 2
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 8)))
	*J(p.Add(a, v(u(c))+96)) = bX
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 136, 8)))
	*J(p.Add(a, v(u(c))+160)) = bY
	if t != 1 {
		goto A
	}
	aG = c + 211
B:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	aH = 3
	*I(p.Add(a, v(u(c))+72)) = aH
	if bL&1 != 0 {
		goto C
	}
	aI = 4
D:
	*I(p.Add(a, v(u(c))+56)) = aI
	Fn32933(m, l5, c+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto E
	}
	h = aD&as ^ 1
	goto a
p:
	a6 = i(*B(p.Add(a, v(u(e))+9)))
	if a6 != 1 {
		h = w
		goto a
	}
	a7 = i(*B(p.Add(a, v(u(e))+10)))
	if a7&1 != 0 {
		h = w
		goto a
	}
	goto h
u:
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = bQ
	a9 = i(*B(p.Add(a, v(u(e))+11)))
	if a9 != 1 {
		goto F
	}
	au = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ba != 0 {
		goto G
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn32985(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
G:
	bd = *I(p.Add(a, v(u(l1))+16))
	S = bd + -24
	T = *I(p.Add(a, v(u(l0))+8))
	U = 0
	be = m.G0
	n = be - 16
	m.G0 = n
	bf = Fn29296(m, T, z)
	a = m.M
	if bf != 0 {
		A = U
		goto d
	}
	bg = Fn29296(m, T, S)
	a = m.M
	if bg != 0 {
		A = U
		goto d
	}
	bh = Fn29296(m, z, S)
	a = m.M
	if bh != 0 {
		A = U
		goto d
	}
	bZ = Fn30095(m, z, T, au)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bZ
	b0 = Fn30095(m, z, S, au)
	a = m.M
	*D(p.Add(a, u(n))) = b0
	bi = Fn30049(m, n+8, n)
	a = m.M
	A = bi
d:
	m.G0 = n + 16
	av = 16
	aw = c + av
	C = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	bj = m.G0
	o = bj - av
	m.G0 = o
	bk = Fn29296(m, W, C)
	a = m.M
	if bk != 0 {
		E = X
		goto e
	}
	bl = Fn29296(m, W, V)
	a = m.M
	if bl != 0 {
		E = X
		goto e
	}
	bm = Fn29296(m, C, V)
	a = m.M
	if bm != 0 {
		E = X
		goto e
	}
	b1 = Fn30095(m, C, W, aw)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = b1
	b2 = Fn30095(m, C, V, aw)
	a = m.M
	*D(p.Add(a, u(o))) = b2
	bn = Fn30049(m, o+8, o)
	a = m.M
	E = bn
e:
	m.G0 = o + 16
	ax = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	bo = i(*B(p.Add(a, v(u(l1))+32)))
	if bo != 0 {
		goto H
	}
	bp = *I(p.Add(a, v(u(l1))+12))
	Fn32985(m, l1, bp, l1+16)
	a = m.M
	bq = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bq)
H:
	br = *I(p.Add(a, v(u(l1))+16))
	Z = br + -24
	aa = 0
	bs = m.G0
	q = bs - 16
	m.G0 = q
	bt = Fn29296(m, Z, F)
	a = m.M
	if bt != 0 {
		G = aa
		goto f
	}
	bu = Fn29296(m, Z, Y)
	a = m.M
	if bu != 0 {
		G = aa
		goto f
	}
	bv = Fn29296(m, F, Y)
	a = m.M
	if bv != 0 {
		G = aa
		goto f
	}
	b3 = Fn30095(m, F, Z, ax)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b3
	b4 = Fn30095(m, F, Y, ax)
	a = m.M
	*D(p.Add(a, u(q))) = b4
	bw = Fn30049(m, q+8, q)
	a = m.M
	G = bw
f:
	m.G0 = q + 16
	L = E
	ad = G
	ae = A
I:
	y = c + 8
	if ae != 0 {
		goto i
	}
	if L != ad {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 17179869188
b:
	bC = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bC
	bD = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bD
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if u(af+-1) < 2 {
		goto J
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if 1 < u(bE+-1) {
		goto K
	}
J:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+24)) = bF
K:
	bG = base.B2i32(af != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 1))) = b(bG)
	if af != 3 {
		goto L
	}
	*I(p.Add(a, v(u(l))+40)) = 4
L:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	switch bH + -2 {
	case 0:
		goto M
	case 1:
		aA = 4
		goto j
	default:
	}
N:
	bI = *I(p.Add(a, v(u(c))+72))
	aB = 4
	bJ = *I(p.Add(a, v(u(c))+136))
	bK = base.B2i32(bI == aB) & base.B2i32(bJ == aB)
	*B(p.Add(a, v(u(c))+132)) = b(bK)
	goto x
v:
	at = 4
	goto w
F:
	H = 0
	ay = 16
	az = c + ay
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, v(u(l0))+8))
	bx = m.G0
	r = bx - ay
	m.G0 = r
	by = Fn29296(m, ac, K)
	a = m.M
	if by != 0 {
		x = H
		goto g
	}
	bz = Fn29296(m, ac, ab)
	a = m.M
	if bz != 0 {
		x = H
		goto g
	}
	bA = Fn29296(m, K, ab)
	a = m.M
	if bA != 0 {
		x = H
		goto g
	}
	b5 = Fn30095(m, K, ac, az)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b5
	b6 = Fn30095(m, K, ab, az)
	a = m.M
	*D(p.Add(a, u(r))) = b6
	bB = Fn30049(m, r+8, r)
	a = m.M
	x = bB
g:
	m.G0 = r + 16
	L = x
	ad = H
	ae = x
	goto I
i:
	if ad*L == -1 {
		goto O
	}
	if ae == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 8589934593
	goto b
O:
	if L == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 8589934593
	goto b
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 4294967298
	goto b
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 4294967298
	goto b
j:
	*I(p.Add(a, v(u(l))+104)) = aA
	goto N
M:
	aA = 1
	goto j
y:
	aE = 24
	goto z
A:
	aG = c + 223
	goto B
C:
	aI = aH
	goto D
E:
	return 0
}
func Fn35216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, k, l, n, o, e, c, q, r, s, t, w, x, y, z i
	var A, B, C, E, F, f, G, H, J, K, L, N, O, P, Q, R i
	var S, T, g, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA d
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ d
	var aR, aS, aT, aU d
	var aV j
	_ = ai
	h = m.G0
	b = h - 112
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
d:
	e = 10841228
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = e
	c = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = c
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+80)) = al
	am = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+72)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = an
	ao = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+96)) = ao
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+32)) = c
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = ap
	aq = *D(p.Add(a, u(l2)))
	*D(p.Add(a, v(u(b))+16)) = aq
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(b))+48)) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+40)) = as
	Fn35146(m, b+56, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	at = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(l1))) = at
	au = *D(p.Add(a, v(u(b))+96))
	*D(p.Add(a, v(u(l1))+8)) = au
	av = *D(p.Add(a, v(u(b))+80))
	*D(p.Add(a, v(u(l1))+16)) = av
	aw = *D(p.Add(a, v(u(b))+104))
	*D(p.Add(a, v(u(l1))+24)) = aw
b:
	m.G0 = b + 112
	return
f:
	*D(p.Add(a, v(u(l1))+24)) = aU
	goto b
a:
	ah = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	if ah == 0 {
		goto g
	}
	m.ExcPending = 1
c:
	return
e:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	ay = m.T0[s].(func(*base.Module, i, d) d)(m, l0, ax)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 148, 4)))
	aA = m.T0[x].(func(*base.Module, i, d) d)(m, l0, az)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aB = *D(p.Add(a, v(u(l1))+8))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 148, 4)))
	aC = m.T0[A].(func(*base.Module, i, d) d)(m, l0, aB)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 148, 4)))
	aE = m.T0[E].(func(*base.Module, i, d) d)(m, l0, aD)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aA
	*D(p.Add(a, v(u(b))+72)) = ay
	*I(p.Add(a, v(u(b))+56)) = 10841468
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = aE
	*D(p.Add(a, v(u(b))+96)) = aC
	f = 10841392
	*I(p.Add(a, v(u(b))+64)) = f
	*I(p.Add(a, v(u(b))+88)) = f
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 148, 4)))
	aG = m.T0[H].(func(*base.Module, i, d) d)(m, l0, aF)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 148, 4)))
	aI = m.T0[L].(func(*base.Module, i, d) d)(m, l0, aH)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aJ = *D(p.Add(a, v(u(l2))+8))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 148, 4)))
	aK = m.T0[P].(func(*base.Module, i, d) d)(m, l0, aJ)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 148, 4)))
	aM = m.T0[S].(func(*base.Module, i, d) d)(m, l0, aL)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+24)) = aI
	*D(p.Add(a, v(u(b))+16)) = aG
	*I(p.Add(a, u(b))) = 10841468
	*D(p.Add(a, v(u(b))+48)) = aM
	*D(p.Add(a, v(u(b))+40)) = aK
	g = 10841392
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(b))+32)) = g
	Fn35217(m, b+56, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aN = *D(p.Add(a, v(u(b))+72))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 152, 4)))
	aO = m.T0[W].(func(*base.Module, i, d) d)(m, l0, aN)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*D(p.Add(a, u(l1))) = aO
	aP = *D(p.Add(a, v(u(b))+96))
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 152, 4)))
	aQ = m.T0[Z].(func(*base.Module, i, d) d)(m, l0, aP)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*D(p.Add(a, v(u(l1))+8)) = aQ
	aR = *D(p.Add(a, v(u(b))+80))
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 152, 4)))
	aS = m.T0[ac].(func(*base.Module, i, d) d)(m, l0, aR)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*D(p.Add(a, v(u(l1))+16)) = aS
	aT = *D(p.Add(a, v(u(b))+104))
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 152, 4)))
	aU = m.T0[af].(func(*base.Module, i, d) d)(m, l0, aT)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
g:
	m.G0 = b
	ai = Fn9042(m, i(aV))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn36161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, c, O, P, Q, f, ar, as, C, e, q, r, s, at, au, av i
	var R, h, aw, E, ax, S, ay, az, aA, T, U, aB, aC, aD, l, g i
	var t, V, w, W, aE, X, n, Y, Z, aa, aF, F, G, aG, ab, ac i
	var ad, aH, ae, aI, aJ, aK, aL, o, H, aM, af, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, ag, x, aW, ah, y, aX, ai, z, aY, k, aZ, a0 i
	var a1, a2, a3, aj, a4, K, L, a5, ak i
	var N, al, am, an, a6 d
	var a7, A, ao, ap, a8, a9, ba j
	_, _, _ = aP, aS, a2
	aq = m.G0
	c = aq - 48
	m.G0 = c
	O = 4
	P = l3 + O
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	f = Fn31093(m, c+36, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *I(p.Add(a, u(l3)))
	C = 0
	e = as
	q = C
	r = C
	s = C
f:
	if e == P {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))))
	N = *D(p.Add(a, v(u(e))+64))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = s * 80
	h = av + R
	a7 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a7
	A = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8))) = A
	*J(p.Add(a, v(u(h))+64)) = A
	*J(p.Add(a, v(u(h))+48)) = A
	*J(p.Add(a, v(u(h))+40)) = A
	*D(p.Add(a, v(u(h))+24)) = base.F64_abs(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = at
	if au != 0 {
		goto h
	}
	al = N
i:
	*D(p.Add(a, v(u(h))+16)) = al
	aw = *I(p.Add(a, u(f)))
	E = aw + R
	ax = *I(p.Add(a, v(u(e))+16))
	switch ax {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
m:
	W = E + 32
	aE = m.G0
	X = 16
	n = aE - X
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = W
	Fn31844(m, n+12)
	a = m.M
	*I(p.Add(a, v(u(n))+8)) = W
	Fn31845(m, n+8)
	a = m.M
	m.G0 = n + X
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	Y = base.F64_gt(a6, d(0))
	if Y != 0 {
		goto n
	}
	Z = q
o:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto p
	}
	aF = Fn31424(m, aa)
	a = m.M
	ab = aF
q:
	e = ab
	q = Z
	r = r + Y
	s = s + 1
	goto f
b:
	return
d:
	m.G0 = c + 48
	return
r:
	aX = m.G0
	ai = 16
	z = aX - ai
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = f
	Fn31833(m, z+12)
	a = m.M
	m.G0 = z + ai
	aY = *I(p.Add(a, u(l3)))
	k = aY
s:
	if k == P {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	if aZ < 0 {
		goto t
	}
	a0 = Fn30633(m, l3, k+76)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = Fn31097(m, a0+64, k+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
t:
	aj = *I(p.Add(a, v(u(k))+4))
	if aj == 0 {
		goto u
	}
	a4 = Fn31424(m, aj)
	a = m.M
	ak = a4
v:
	k = ak
	goto s
e:
	aW = m.G0
	ah = 16
	y = aW - ah
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = f
	Fn31833(m, y+12)
	a = m.M
	m.G0 = y + ah
	goto d
c:
	aU = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = m.G0
	ag = 16
	x = aV - ag
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = f
	Fn31833(m, x+12)
	a = m.M
	m.G0 = x + ag
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(ba)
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
	ac = 8
	ad = c + 16
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aH + q*80
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = aI
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = a8
	aJ = Fn30633(m, l3, c+ac)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = *I(p.Add(a, u(f)))
	o = aL
	H = 0
x:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if o == aM {
		goto e
	}
	if H == q {
		goto y
	}
	af = Fn30633(m, l3, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 8))) = a9
	aO = *I(p.Add(a, u(ad)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af+52)), 0, 4))) = aO
	aP = Fn31097(m, aJ+64, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
y:
	o = o + 80
	H = H + 1
	goto x
h:
	al = base.F64_neg(N)
	goto i
a:
	g = E + 32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if t != V {
		goto z
	}
	ao = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = ao
	ap = 9218868437227405311
	*J(p.Add(a, v(u(g))+8)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = ao
	*J(p.Add(a, v(u(g))+16)) = ap
A:
	goto m
l:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 4, 4)))
	aD = Fn31840(m, l2, aC)
	a = m.M
	l = aD
	goto a
k:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aA = *I(p.Add(a, v(u(e))+20))
	T = az + aA*44
	U = *I(p.Add(a, v(u(e))+24))
	if -1 < U {
		goto B
	}
	l = T + 4
	goto a
j:
	S = *I(p.Add(a, v(u(e))+24))
	if S < 0 {
		l = l0 + O
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = ay + S*24
	goto a
B:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	l = aB + U*24
	goto a
z:
	am = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = an
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = an
	*D(p.Add(a, v(u(g))+32)) = am
	w = t + 24
C:
	if w == V {
		goto A
	}
	Fn30812(m, g, w)
	a = m.M
	w = w + 24
	goto C
n:
	Z = s
	goto o
p:
	F = e
D:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != aG {
		F = G
		goto D
	}
	ab = G
	goto q
w:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aR)
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+4)) = l4
	*I(p.Add(a, u(c))) = l4
	aS = Fn31942(m, f, c+8, c+4, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	goto r
u:
	K = k
E:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K != a5 {
		K = L
		goto E
	}
	ak = L
	goto v
}
func Fn39979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aR, b, aS, G, n, aT, o, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, q, H, K, L, r, s, N, O, P, Q, R, S, T, U i
	var a4, a5, t, V, W, X, Y, a6, Z, a7, aa, ab, a8, ac, a9, ad i
	var ba, ae, af, ag, z, ah, A, bb, bc, l, ai, aj, bd, ak, al, be i
	var bf, am, an, ao, ap, bg, bh, aq, ar, as, at, bi, bj, bk, au, e i
	var av, bl, aw, B, bm, ax, f, ay, bn, az, C, bo, aA, g, aB, bp i
	var aC, E, aD, bq, aE, h, aF, br, aG, F, bs, bt, aH, y, aI, aJ i
	var aK, aL, aM, w, aN, aO, k i
	var bu, bv, aP, aQ, bw, bx, by, bz, bA, bB, bC, bD d
	var c j
	_, _, _ = bf, bh, bj
	x = 0
	aR = m.G0
	b = aR - 144
	m.G0 = b
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	G = 4
	n = aS + G
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = aT + G
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aU != aV {
		q = x
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if aW != aX {
		q = x
		goto b
	}
	aY = *I(p.Add(a, v(u(n))+8))
	aZ = *I(p.Add(a, v(u(o))+8))
	if aY != aZ {
		q = x
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if a0 != a1 {
		q = x
		goto b
	}
	a2 = *I(p.Add(a, v(u(n))+4))
	a3 = *I(p.Add(a, v(u(o))+4))
	q = base.B2i32(a2 == a3)
b:
	H = *I(p.Add(a, v(u(l2))+16))
	K = *I(p.Add(a, v(u(l1))+16))
	if q != 0 {
		goto f
	}
	L = 4
	r = K + L
	s = H + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if N == O {
		goto g
	}
	t = base.B2i32(N < O)
c:
	k = t
a:
	m.G0 = b + 144
	return k
f:
	V = 24
	W = K + V
	X = H + V
	Y = 0
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(bu, bv)), d(50)) == Y {
		Z = Y
		goto h
	}
	a6 = Fn29690(m, W, X)
	a = m.M
	Z = a6
h:
	if Z != 0 {
		goto i
	}
	a7 = *I(p.Add(a, v(u(l1))+16))
	aa = 24
	ab = a7 + aa
	a8 = *I(p.Add(a, v(u(l2))+16))
	ac = a8 + aa
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aP, aQ)), d(50)) == 0 {
		goto j
	}
	a9 = Fn29607(m, ab, ac)
	a = m.M
	ad = a9
k:
	k = ad
	goto a
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if P != Q {
		t = base.B2i32(P < Q)
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if R != S {
		t = base.B2i32(R < S)
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if T != U {
		t = base.B2i32(T < U)
		goto c
	}
	a4 = *I(p.Add(a, v(u(r))+12))
	a5 = *I(p.Add(a, v(u(s))+12))
	t = base.B2i32(a4 < a5)
	goto c
i:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	af = *I(p.Add(a, u(l2)))
	ag = 280
	z = ae + af*ag
	ah = *I(p.Add(a, u(l1)))
	A = ae + ah*ag
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if bb != 2 {
		goto d
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	if bc != 2 {
		goto d
	}
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	l = 10841320
	*I(p.Add(a, v(u(b))+120)) = l
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = l
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = l
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = l
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = l
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = l
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bd = *I(p.Add(a, v(u(l1))+16))
	ak = bd + 4
	al = 0
	be = Fn39986(m, ai, aj, ak, al, b+120)
	a = m.M
	if be == al {
		goto l
	}
	bf = Fn39986(m, ai, aj, ak, 1, b+96)
	a = m.M
l:
	am = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, v(u(l0))+8))
	ao = *I(p.Add(a, v(u(l1))+12))
	ap = 0
	bg = Fn39986(m, am, an, ao, ap, b+72)
	a = m.M
	if bg == ap {
		goto m
	}
	bh = Fn39986(m, am, an, ao, 1, b+48)
	a = m.M
m:
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, v(u(l2))+12))
	at = 0
	bi = Fn39986(m, aq, ar, as, at, b+24)
	a = m.M
	if bi == at {
		goto n
	}
	bj = Fn39986(m, aq, ar, as, 1, b)
	a = m.M
n:
	bk = m.G0
	au = 32
	e = bk - au
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	av = e + 24
	bw = Fn29585(m, b+120, b+96, b+48, av)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = bw
	*J(p.Add(a, v(u(e))+8)) = 0
	bl = Fn29574(m, e+16, e+8, av)
	a = m.M
	bx = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + au
	if base.F64_gt(bx, d(0)) != 0 {
		goto o
	}
	aw = -1
p:
	if bl != 0 {
		goto q
	}
	B = aw
r:
	bm = m.G0
	ax = 32
	f = bm - ax
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	ay = f + 24
	by = Fn29585(m, b+120, b+96, b, ay)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = by
	*J(p.Add(a, v(u(f))+8)) = 0
	bn = Fn29574(m, f+16, f+8, ay)
	a = m.M
	bz = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + ax
	if base.F64_gt(bz, d(0)) != 0 {
		goto s
	}
	az = -1
t:
	if bn != 0 {
		goto u
	}
	C = az
v:
	if B == C {
		goto w
	}
	k = base.B2i32(B < C)
	goto a
j:
	ad = base.F64_lt(aP, aQ)
	goto k
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	y = 3
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 152, 4)))
	aJ = base.B2i32(aH == y) & base.B2i32(aI == y)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 152, 4)))
	aM = base.B2i32(aK != y) | base.B2i32(aL != y)
	if aM != 0 {
		goto e
	}
	if aJ != 0 {
		goto e
	}
	k = 1
	goto a
w:
	bo = m.G0
	aA = 32
	g = bo - aA
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
	aB = g + 24
	bA = Fn29585(m, b+72, b+48, b, aB)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = bA
	*J(p.Add(a, v(u(g))+8)) = 0
	bp = Fn29574(m, g+16, g+8, aB)
	a = m.M
	bB = *D(p.Add(a, v(u(g))+16))
	m.G0 = g + aA
	if base.F64_gt(bB, d(0)) != 0 {
		goto x
	}
	aC = -1
y:
	if bp != 0 {
		goto z
	}
	E = aC
A:
	aD = 24
	bq = m.G0
	aE = 32
	h = bq - aE
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	aF = h + aD
	bC = Fn29585(m, b+aD, b, b+48, aF)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bC
	*J(p.Add(a, v(u(h))+8)) = 0
	br = Fn29574(m, h+16, h+8, aF)
	a = m.M
	bD = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + aE
	if base.F64_gt(bD, d(0)) != 0 {
		goto B
	}
	aG = -1
C:
	if br != 0 {
		goto D
	}
	F = aG
E:
	if E == F {
		goto F
	}
	k = base.B2i32(F < E)
	goto a
o:
	aw = 1
	goto p
q:
	B = 0
	goto r
s:
	az = 1
	goto t
u:
	C = 0
	goto v
F:
	bs = *I(p.Add(a, u(l1)))
	bt = *I(p.Add(a, u(l2)))
	k = base.B2i32(u(bs) < u(bt))
	goto a
x:
	aC = 1
	goto y
z:
	E = 0
	goto A
B:
	aG = 1
	goto C
D:
	F = 0
	goto E
e:
	if aM&aJ != 0 {
		k = 0
		goto a
	}
	w = 1
	aN = base.B2i32(aH == w) & base.B2i32(aI == w)
	aO = base.B2i32(aK != w) | base.B2i32(aL != w)
	if aO != 0 {
		goto G
	}
	if aN == 0 {
		k = w
		goto a
	}
G:
	k = (aO&aN ^ -1) & base.B2i32(u(ah) < u(af))
	goto a
}
func Fn40064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, r, s, t, w, x, y, z, A, B, ah, f, l, ai, n, C i
	var D, E, F, g, G, aj, c, K, L, N, O, P, Q, R, ak, al i
	var S, k, e, d, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, am, ag, o, q, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(r) <= u(b) {
		goto c
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ap
	s = 8
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8))) = aq
	t = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = t
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = ar
	w = 32
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = t
	x = 10841320
	*I(p.Add(a, v(u(b))+16)) = x
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = at
	y = 56
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8))) = au
	*I(p.Add(a, v(u(b))+40)) = x
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = av
	z = 72
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = aw
	A = 80
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 8))) = ax
	B = 88
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+B)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 2))) = h(ah)
	q = b + 96
b:
	*I(p.Add(a, v(u(l0))+4)) = q
	return
d:
	Fn9770(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn40066(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *I(p.Add(a, u(l0)))
	l = b - f
	ai = base.I32_div_s(l, i(96))
	n = ai + 1
	if 44739243 <= u(n) {
		goto e
	}
	C = r - f
	D = base.I32_div_s(C, i(96))
	E = D << 1
	if u(n) < u(E) {
		goto f
	}
	F = n
g:
	if u(D) < 22369621 {
		goto h
	}
	g = 44739242
i:
	if 44739243 <= u(g) {
		goto d
	}
	G = Fn9012(m, g*96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = G + l
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = az
	K = 10841320
	*I(p.Add(a, v(u(c))+16)) = K
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aA
	*I(p.Add(a, v(u(c))+40)) = K
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aB
	L = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = aC
	N = 32
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = aD
	O = 56
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = aE
	P = 72
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = aF
	Q = 80
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8))) = aG
	R = 88
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+R)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 2))) = h(ak)
	al = base.I32_div_s(l, i(-96))
	S = c + al*96
	k = 0
j:
	e = f + k
	if e == b {
		goto k
	}
	d = S + k
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aH
	T = 8
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+T)), 0, 8))) = aI
	U = d + 16
	V = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = V
	W = 24
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8))) = aJ
	X = 32
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 8))) = aK
	Y = d + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = V
	Z = 10841320
	*I(p.Add(a, u(U))) = Z
	aa = 48
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 8))) = aL
	ab = 56
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aM
	*I(p.Add(a, u(Y))) = Z
	ac = 64
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(e+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aN
	ad = 72
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ad)), 0, 8))) = aO
	ae = 80
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ae)), 0, 8))) = aP
	af = 88
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+af)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+af)), 0, 2))) = h(am)
	k = k + 96
	goto j
f:
	F = E
	goto g
h:
	g = F
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = S
	ag = 96
	o = c + ag
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l0))+8)) = G + g*ag
	if f == 0 {
		q = o
		goto b
	}
	Fn9018(m, f, C)
	a = m.M
	q = o
	goto b
}
func Fn41406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, aJ, c, t, ah, aK, aL, aM, aN, w, e, aO, aP, k, ai, O i
	var P, g, f, aQ, aR, aS, aT, aU, aV, aj, aW, aX, ak, aY, aZ, al i
	var am, a0, a1, an, ao, ap, Q, a2, aq, ar, as, a3, a4, a5, a6, a7 i
	var a8, R, at, a9, au, z, ba, bb, bc, S, T, U, bd, n, be, bf i
	var bg, bh, A, av, aw, C, V, W, X, bi, o, bj, bk, bl, bm, E i
	var ax, F, Y, bn, bo, bp, Z, aa, bq, q, br, bs, bt, bu, G, H i
	var ay, az, K, ab, ac, bv, r, bw, bx, by, bz, x, L, ad, ae, y i
	var bA, bB, l, af, bC, bD, bE, bF, aA, bG, aB, bH, bI, aC, aD, aE i
	var aF, s, aG, bJ, aH, aI, bK, h i
	var ag, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW j
	var bX, bY, bZ, b0, b1, b2, b3, b4 d
	N = 0
	aJ = m.G0
	c = aJ - 224
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if t == N {
		h = N
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 96, 1))))
	if aK != 1 {
		goto k
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aM = *I(p.Add(a, v(u(ah))+72))
	if aL == aM {
		goto l
	}
k:
	aN = Fn32994(m, l0)
	a = m.M
	if base.B2i32(aN == 2) == 0 {
		h = N
		goto a
	}
l:
	w = 0
	e = c + 200
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	ai = Fn32994(m, l0)
	a = m.M
	O = base.B2i32(ai == 2)
	P = 0
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ag
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 4)))
	f = *I(p.Add(a, v(u(k))+204))
	aQ = *I(p.Add(a, v(u(k))+180))
	aR = *I(p.Add(a, v(u(k))+184))
	if aQ|aR != 0 {
		goto m
	}
	aS = *I(p.Add(a, u(k)))
	if aS != 2 {
		goto n
	}
	*I(p.Add(a, u(e))) = 2
	aT = i(*B(p.Add(a, v(u(k))+169)))
	if aT != 0 {
		goto o
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aU = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aU
	aV = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aV
	aj = l3 + 64
	aW = Fn29296(m, aO, aj)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aW)
	aX = Fn29296(m, aP, aj)
	a = m.M
	ak = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ak))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ak))
	*B(p.Add(a, v(u(e))+10)) = b(aX)
c:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 225, 1))))
	a3 = Fn32994(m, l0)
	a = m.M
	if base.B2i32(a3 == 2) == 0 {
		h = w
		goto a
	}
	if t == 1 {
		goto p
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if a4 != 1 {
		h = w
		goto a
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if a5&1 == 0 {
		goto h
	}
	h = w
a:
	m.G0 = c + 224
	return h
m:
	ap = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ap))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ap))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == Q))
	a2 = base.B2i32(f == Q)
	*B(p.Add(a, v(u(e))+9)) = b(a2)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == Q {
		goto q
	}
	aq = 1
r:
	if ai == 2 {
		goto s
	}
	ar = 1
t:
	*I(p.Add(a, u(e))) = ar
	goto c
n:
	a0 = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, u(e))) = a0
	a1 = Fn29628(m, g, P)
	a = m.M
	an = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == an))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == an))
	*I(p.Add(a, v(u(e))+4)) = a1
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ao))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ao))
	goto c
o:
	aY = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aY
	aZ = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aZ
	al = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != al))
	am = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != am))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != am))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != al))
	goto c
q:
	aq = 3
	goto r
s:
	ar = aq
	goto t
h:
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bL
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = bM
	base.MemoryCopy(m, c+56, l2+24, i(144))
	a8 = *I(p.Add(a, u(k)))
	if u(a8) < 2 {
		goto u
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(R)
	if as&R != 0 {
		goto v
	}
	at = R
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = at
x:
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = aC
	aD = base.B2i32(t != 1)
	if t != 1 {
		goto y
	}
	aE = aC
z:
	aF = l3 + aE
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(aF+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(aF+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bQ
	s = l3 + aD*56
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(s+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bU
	*I(p.Add(a, v(u(c))+128)) = 2
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 8)))
	*J(p.Add(a, v(u(c))+96)) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 136, 8)))
	*J(p.Add(a, v(u(c))+160)) = bW
	if t != 1 {
		goto A
	}
	aG = c + 211
B:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	aH = 3
	*I(p.Add(a, v(u(c))+72)) = aH
	if bJ&1 != 0 {
		goto C
	}
	aI = 4
D:
	*I(p.Add(a, v(u(c))+56)) = aI
	Fn41410(m, l4, c+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto E
	}
	h = aD&as ^ 1
	goto a
p:
	a6 = i(*B(p.Add(a, v(u(e))+9)))
	if a6 != 1 {
		h = w
		goto a
	}
	a7 = i(*B(p.Add(a, v(u(e))+10)))
	if a7&1 != 0 {
		h = w
		goto a
	}
	goto h
u:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = bO
	a9 = i(*B(p.Add(a, v(u(e))+11)))
	if a9 != 1 {
		goto F
	}
	au = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ba != 0 {
		goto G
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn33200(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
G:
	S = *I(p.Add(a, v(u(l1))+16))
	T = *I(p.Add(a, v(u(l0))+8))
	U = 0
	bd = m.G0
	n = bd - 16
	m.G0 = n
	be = Fn29296(m, T, z)
	a = m.M
	if be != 0 {
		A = U
		goto d
	}
	bf = Fn29296(m, T, S)
	a = m.M
	if bf != 0 {
		A = U
		goto d
	}
	bg = Fn29296(m, z, S)
	a = m.M
	if bg != 0 {
		A = U
		goto d
	}
	bX = Fn30095(m, z, T, au)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bX
	bY = Fn30095(m, z, S, au)
	a = m.M
	*D(p.Add(a, u(n))) = bY
	bh = Fn30049(m, n+8, n)
	a = m.M
	A = bh
d:
	m.G0 = n + 16
	av = 16
	aw = c + av
	C = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	bi = m.G0
	o = bi - av
	m.G0 = o
	bj = Fn29296(m, W, C)
	a = m.M
	if bj != 0 {
		E = X
		goto e
	}
	bk = Fn29296(m, W, V)
	a = m.M
	if bk != 0 {
		E = X
		goto e
	}
	bl = Fn29296(m, C, V)
	a = m.M
	if bl != 0 {
		E = X
		goto e
	}
	bZ = Fn30095(m, C, W, aw)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bZ
	b0 = Fn30095(m, C, V, aw)
	a = m.M
	*D(p.Add(a, u(o))) = b0
	bm = Fn30049(m, o+8, o)
	a = m.M
	E = bm
e:
	m.G0 = o + 16
	ax = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	bn = i(*B(p.Add(a, v(u(l1))+32)))
	if bn != 0 {
		goto H
	}
	bo = *I(p.Add(a, v(u(l1))+12))
	Fn33200(m, l1, bo, l1+16)
	a = m.M
	bp = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bp)
H:
	Z = *I(p.Add(a, v(u(l1))+16))
	aa = 0
	bq = m.G0
	q = bq - 16
	m.G0 = q
	br = Fn29296(m, Z, F)
	a = m.M
	if br != 0 {
		G = aa
		goto f
	}
	bs = Fn29296(m, Z, Y)
	a = m.M
	if bs != 0 {
		G = aa
		goto f
	}
	bt = Fn29296(m, F, Y)
	a = m.M
	if bt != 0 {
		G = aa
		goto f
	}
	b1 = Fn30095(m, F, Z, ax)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b1
	b2 = Fn30095(m, F, Y, ax)
	a = m.M
	*D(p.Add(a, u(q))) = b2
	bu = Fn30049(m, q+8, q)
	a = m.M
	G = bu
f:
	m.G0 = q + 16
	L = E
	ad = G
	ae = A
I:
	y = c + 8
	if ae != 0 {
		goto i
	}
	if L != ad {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 17179869188
b:
	bA = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bA
	bB = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bB
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if u(af+-1) < 2 {
		goto J
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if 1 < u(bC+-1) {
		goto K
	}
J:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+24)) = bD
K:
	bE = base.B2i32(af != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 1))) = b(bE)
	if af != 3 {
		goto L
	}
	*I(p.Add(a, v(u(l))+40)) = 4
L:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	switch bF + -2 {
	case 0:
		goto M
	case 1:
		aA = 4
		goto j
	default:
	}
N:
	bG = *I(p.Add(a, v(u(c))+72))
	aB = 4
	bH = *I(p.Add(a, v(u(c))+136))
	bI = base.B2i32(bG == aB) & base.B2i32(bH == aB)
	*B(p.Add(a, v(u(c))+132)) = b(bI)
	goto x
v:
	at = 4
	goto w
F:
	H = 0
	ay = 16
	az = c + ay
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, v(u(l0))+8))
	bv = m.G0
	r = bv - ay
	m.G0 = r
	bw = Fn29296(m, ac, K)
	a = m.M
	if bw != 0 {
		x = H
		goto g
	}
	bx = Fn29296(m, ac, ab)
	a = m.M
	if bx != 0 {
		x = H
		goto g
	}
	by = Fn29296(m, K, ab)
	a = m.M
	if by != 0 {
		x = H
		goto g
	}
	b3 = Fn30095(m, K, ac, az)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b3
	b4 = Fn30095(m, K, ab, az)
	a = m.M
	*D(p.Add(a, u(r))) = b4
	bz = Fn30049(m, r+8, r)
	a = m.M
	x = bz
g:
	m.G0 = r + 16
	L = x
	ad = H
	ae = x
	goto I
i:
	if ad*L == -1 {
		goto O
	}
	if ae == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 8589934593
	goto b
O:
	if L == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 8589934593
	goto b
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 4294967298
	goto b
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 4294967298
	goto b
j:
	*I(p.Add(a, v(u(l))+104)) = aA
	goto N
M:
	aA = 1
	goto j
y:
	aE = 24
	goto z
A:
	aG = c + 223
	goto B
C:
	aI = aH
	goto D
E:
	return 0
}
func Fn42116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, c, V, al, b, am, W, an, ao, ap, aq, N, o, q, X, Y i
	var Z, y, g, aa, O, ar, z, as, at, au, av, aw, ab, ac, ad, ax i
	var ay, az, r, P, aA, aB, s, Q, aC, ae, aD, t, aE, aF, aG, aH i
	var w, R, aI, aJ, x, S, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, e, aU, T, af, aV, A, B, aW d
	var aX, aY, aZ, h, C, a0, E, F, a1, a2, a3, a4, k, ag, a5, a6 d
	var a7, U, ah, ai, f, a8, G, H, a9, ba, bb, bc, l, bd, K, L d
	var be, bf, bg, bh, n d
	var bi, bj, bk, aj, bl, bm j
	_, _, _ = av, aw, aG
	ak = m.G0
	c = ak - 48
	m.G0 = c
	V = Fn9012(m, 552)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto h
	}
	b = Fn41958(m, V, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10904876
	W = 0
	an = base.AtomicLoad32_8u(m, W, i(18372880))
	if an&1 != 0 {
		goto g
	}
	ao = Fn8947(m, 18372880)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372872, 8))) = 4614256656552045848
	Fn8949(m, 18372880)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
g:
	N = b + 296
	o = W
i:
	if o != 3 {
		goto j
	}
	q = 0
k:
	if q == 3 {
		goto l
	}
	X = q + 1
	if q == 2 {
		goto m
	}
	Y = X
n:
	Z = 72
	y = N + Y*Z
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	g = N + q*Z
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(aM, aN)
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.F64_sub(aO, aP)
	aa = 16
	O = 24
	Fn42117(m, c+32, c+8, g+aa, g+O, y+aa, y+O, c+O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = bi
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 8))) = bj
	aQ = *D(p.Add(a, v(u(g))+32))
	if base.F64_ne(aQ, d(0)) != 0 {
		q = X
		goto k
	}
	z = Fn41819(m, c+32, -25)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 420906795227
	*I(p.Add(a, v(u(c))+12)) = 567432
	*I(p.Add(a, v(u(c))+8)) = 247268
	Fn41820(m, z, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, V, 552)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
h:
	return 0
p:
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	U = base.F64_sub(a6, a7)
	if base.F64_le(base.F64_abs(U), d(3.141592653589793)) != 0 {
		ai = U
		goto q
	}
	ah = base.F64_add(U, d(3.141592653589793))
	ai = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(ah, d(6.283185307179586))), d(-6.283185307179586)), ah), d(-3.141592653589793))
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = ai
	f = *D(p.Add(a, u(t)))
	aH = m.G0
	w = aH - 16
	m.G0 = w
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto r
	}
	if u(R) < 1045430272 {
		l = f
		goto b
	}
	a8 = Fn11985(m, f, d(0), 0)
	a = m.M
	l = a8
b:
	m.G0 = w + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = l
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto s
	}
	if u(S) < 1044816030 {
		n = d(1)
		goto c
	}
	bd = Fn11982(m, f, d(0))
	a = m.M
	n = bd
c:
	m.G0 = x + 16
	*D(p.Add(a, v(u(t))+16)) = n
	o = o + 1
	goto i
a:
	aF = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	aG = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto f
j:
	ae = o * 12
	a5 = Fn41900(m, l1, ae+10905216)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = N + o*72
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = a5
	a6 = Fn41900(m, l1, ae+10905264)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto p
l:
	ab = b + 328
	ac = b + 472
	ad = b + 400
	aR = Fn42118(m, ab, ac, ad)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 8))) = aR
	aS = Fn42118(m, ab, ad, ac)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 8))) = aS
	aj = 0
	*J(p.Add(a, v(u(b))+496)) = aj
	*J(p.Add(a, v(u(b))+32)) = aj
	*I(p.Add(a, u(b))) = 10904876
	aT = *D(p.Add(a, base.MemoryEA(m, 0, 18372872, 8)))
	e = *D(p.Add(a, v(u(b))+528))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8))) = base.F64_sub(aT, e)
	aU = *D(p.Add(a, v(u(b))+328))
	T = base.F64_mul(aU, d(0.5))
	*D(p.Add(a, v(u(b))+416)) = T
	af = *D(p.Add(a, v(u(b))+472))
	az = m.G0
	r = az - 16
	m.G0 = r
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto t
	}
	if u(P) < 1045430272 {
		h = e
		goto d
	}
	aV = Fn11985(m, e, d(0), 0)
	a = m.M
	h = aV
d:
	m.G0 = r + 16
	C = base.F64_mul(af, h)
	*D(p.Add(a, v(u(b))+424)) = C
	*D(p.Add(a, v(u(b))+352)) = C
	*D(p.Add(a, v(u(b))+344)) = base.F64_neg(T)
	*D(p.Add(a, v(u(b))+520)) = base.F64_add(C, C)
	aB = m.G0
	s = aB - 16
	m.G0 = s
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto u
	}
	if u(Q) < 1044816030 {
		k = d(1)
		goto e
	}
	a0 = Fn11982(m, e, d(0))
	a = m.M
	k = a0
e:
	m.G0 = s + 16
	ag = base.F64_sub(base.F64_mul(af, k), T)
	*D(p.Add(a, v(u(b))+512)) = ag
	*D(p.Add(a, v(u(b))+488)) = ag
	m.G0 = c + 48
	return b
m:
	Y = 0
	goto n
o:
	au = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10891920
	av = Fn8971(m, z+8)
	a = m.M
	aw = Fn8959(m, z)
	a = m.M
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
t:
	if !(u(P) < 2146435072) {
		h = base.F64_sub(e, e)
		goto d
	}
	aA = Fn11984(m, e, r)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	B = *D(p.Add(a, u(r)))
	switch aA & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	aW = Fn11985(m, B, A, 1)
	a = m.M
	h = aW
	goto d
x:
	aZ = Fn11982(m, B, A)
	a = m.M
	h = base.F64_neg(aZ)
	goto d
w:
	aY = Fn11985(m, B, A, 1)
	a = m.M
	h = base.F64_neg(aY)
	goto d
v:
	aX = Fn11982(m, B, A)
	a = m.M
	h = aX
	goto d
u:
	if !(u(Q) < 2146435072) {
		k = base.F64_sub(e, e)
		goto e
	}
	aC = Fn11984(m, e, s)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	F = *D(p.Add(a, u(s)))
	switch aC & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	a1 = Fn11982(m, F, E)
	a = m.M
	k = a1
	goto e
A:
	a4 = Fn11985(m, F, E, 1)
	a = m.M
	k = a4
	goto e
z:
	a3 = Fn11982(m, F, E)
	a = m.M
	k = base.F64_neg(a3)
	goto e
y:
	a2 = Fn11985(m, F, E, 1)
	a = m.M
	k = base.F64_neg(a2)
	goto e
r:
	if !(u(R) < 2146435072) {
		l = base.F64_sub(f, f)
		goto b
	}
	aI = Fn11984(m, f, w)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = *D(p.Add(a, u(w)))
	switch aI & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	a9 = Fn11985(m, H, G, 1)
	a = m.M
	l = a9
	goto b
D:
	bc = Fn11982(m, H, G)
	a = m.M
	l = base.F64_neg(bc)
	goto b
C:
	bb = Fn11985(m, H, G, 1)
	a = m.M
	l = base.F64_neg(bb)
	goto b
B:
	ba = Fn11982(m, H, G)
	a = m.M
	l = ba
	goto b
s:
	if !(u(S) < 2146435072) {
		n = base.F64_sub(f, f)
		goto c
	}
	aK = Fn11984(m, f, x)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	L = *D(p.Add(a, u(x)))
	switch aK & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	be = Fn11982(m, L, K)
	a = m.M
	n = be
	goto c
G:
	bh = Fn11985(m, L, K, 1)
	a = m.M
	n = bh
	goto c
F:
	bg = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(bg)
	goto c
E:
	bf = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(bf)
	goto c
}
func Fn45155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, R, S, T, x, V, W, X, Y, h, f, y, z i
	var A, Z, aa, ab, ac, C, ad, ae, d, af, ag, l, D, ah, n, E i
	var c, F, o, ai, aj, ak, G, e, al, q, r, am, an, s, t, ao i
	var ap, aq, ar, as, at, au, H, av, aw, ax, K, ay, az, aA, g, aB i
	var w, aC, L, aD, aE, aF, aG, aH, aI i
	var N, aJ, aK j
	_, _, _, _, _ = aq, at, aw, ay, aB
	O = m.G0
	b = O - 368
	m.G0 = b
	base.MemoryFill(m, b+120, i(0), i(248))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = Q
	Fn45124(m, l1, b+284, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, v(u(b))+32)) = N
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if S != 1 {
		goto h
	}
	Fn45112(m, l0, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	x = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < W {
		h = 1
		goto e
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if X != 1 {
		h = 0
		goto e
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(Y == 0)
e:
	f = V
	y = x
i:
	if f != 0 {
		goto j
	}
	K = 0
k:
	ay = Fn45111(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(b))+44))
	g = *I(p.Add(a, v(u(b))+36))
	aB = base.B2i32(g < 0)
	if g < 0 {
		goto l
	}
	w = g
m:
	if w == 0 {
		goto n
	}
	aC = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto o
	}
	L = b + 40
p:
	Fn26329(m, 0, L, w)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
n:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 284, 4)))
	Fn9058(m, aH)
	a = m.M
	if -1 < g {
		goto q
	}
	aI = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aI)
	a = m.M
q:
	m.G0 = b + 368
	return K
d:
	return 0
a:
	aE = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aF {
		goto r
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aG)
	a = m.M
r:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto d
s:
	aw = Fn9629(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = 1
	goto k
j:
	z = f + 8
	if h != 0 {
		goto t
	}
	A = Fn26320(m, 0, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 36, 4)))
	if C == 0 {
		goto b
	}
	ad = m.T0[C].(func(*base.Module, i, i, i) i)(m, b+72, b+120, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ag, 65536, l, l)
	a = m.M
	if D == l {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
v:
	ah = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ah, 2, n, n)
	a = m.M
	if E == n {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
w:
	c = 31
x:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto x
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	f = av
	y = H
	goto i
t:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ab == 0 {
		goto b
	}
	goto u
f:
	o = 0
	if c == 26 {
		goto y
	}
	if c != 16 {
		e = o
		goto c
	}
y:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 1))))
	if ai != 112 {
		e = o
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[20]))), 0, 1))))
	if aj != 108 {
		e = o
		goto c
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[21]))), 0, 1))))
	if ak == 95 {
		goto z
	}
	G = 0
A:
	e = G
c:
	if e == 0 {
		goto g
	}
	al = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, al, 512, q, q)
	a = m.M
	if r == q {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	am = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = am
g:
	an = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, an, 256, s, s)
	a = m.M
	if t == s {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 17
	*I(p.Add(a, u(t))) = 77975
B:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(b))) = ap
	aq = Fn45122(m, d, 479305, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto C
	}
	goto s
z:
	G = 305676
	goto A
C:
	as = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn9629(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
l:
	w = aA
	goto m
o:
	L = aC
	goto p
}
func Fn46667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, Q, c, A, g, R, T, U, V, C, n, D, W, E, X, Y i
	var e, Z, aa, o, F, ab, q, G, ac, r, K, l, L, s, N, t i
	var ad, w, x, ae, y, z, af, ag, ah, O, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at i
	var f, P, au, av j
	_, _, _, _, _, _ = V, ai, al, ao, aq, as
	d = 0
	Q = m.G0
	c = Q - 704
	m.G0 = c
	*B(p.Add(a, base.MemoryEA32(m, u(c+64), 0, 1))) = b(d)
	f = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+648), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA32(m, u(c+656), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA32(m, u(c), 56, 64))) = f
	*J(p.Add(a, v(u(c))+48)) = 8796093024256
	A = 18399584
	*I(p.Add(a, v(u(c))+44)) = A
	*I(p.Add(a, v(u(c))+40)) = A
	*J(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, base.MemoryEA32(m, u(c), 72, 76))) = d
	*I(p.Add(a, base.MemoryEA32(m, u(c), 96, 100))) = d
	*I(p.Add(a, v(u(c))+68)) = 4192
	*J(p.Add(a, base.MemoryEA32(m, u(c), 640, 648))) = f
	*I(p.Add(a, v(u(c))+632)) = d
	*I(p.Add(a, v(u(c))+104)) = d
	*B(p.Add(a, v(u(c))+102)) = b(d)
	*H(p.Add(a, v(u(c))+100)) = h(d)
	*I(p.Add(a, v(u(c))+88)) = 14814388
	*I(p.Add(a, v(u(c))+92)) = c + 88
	*I(p.Add(a, base.MemoryEA32(m, u(c+672), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA32(m, u(c), 684, 688))) = d
	*J(p.Add(a, v(u(c))+676)) = 1
	*I(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(c))+80)) = c + 84
	*J(p.Add(a, v(u(c))+664)) = f
	*I(p.Add(a, v(u(c))+620)) = d
	*J(p.Add(a, base.MemoryEA32(m, u(c), 692, 700))) = f
	*B(p.Add(a, v(u(c))+108)) = b(d)
	g = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	R = *I(p.Add(a, v(u(l1))+4))
	T = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+688)) = l0
	U = *I(p.Add(a, base.MemoryEA32(m, u(l0), 12, 16)))
	V = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	C = l1
e:
	if g < 0 {
		goto f
	}
	n = g
g:
	D = Fn52155(m, U, C, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 10271696
	if D != 0 {
		goto h
	}
	P = 0
i:
	*J(p.Add(a, v(u(c))+20)) = P | base.I64_extend_i32_u(D)
	E = Fn25018(m, c+32, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928)))
	if E&base.B2i32(Y < 10) != 1 {
		goto j
	}
	e = Fn9626(m, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	o = 0
	F = Fn64572(m, aa, 65536, o, o)
	a = m.M
	if F == o {
		goto k
	}
	*J(p.Add(a, base.MemoryEA32(m, u(F), 0, 8))) = 1
k:
	ab = *I(p.Add(a, u(e)))
	q = 0
	G = Fn64572(m, ab, 2, q, q)
	a = m.M
	if G == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA32(m, u(G), 0, 8))) = 13178
l:
	ac = *I(p.Add(a, u(e)))
	r = 0
	K = Fn64572(m, ac, 128, r, r)
	a = m.M
	if K == r {
		goto m
	}
	*J(p.Add(a, base.MemoryEA32(m, u(K), 0, 8))) = 53
m:
	l = 33
n:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[22]))), 0, 1))))
	if L == 47 {
		goto c
	}
	if L == 92 {
		goto c
	}
	s = -1
	N = l + s
	if N != s {
		l = N
		goto n
	}
	t = s
o:
	ad = *I(p.Add(a, u(e)))
	w = 0
	x = Fn64572(m, ad, 64, w, w)
	a = m.M
	if x == w {
		goto p
	}
	*I(p.Add(a, base.MemoryEA32(m, u(x), 4, 8))) = 32 - t
	*I(p.Add(a, u(x))) = t + 506709
p:
	ae = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, ae, 256, y, y)
	a = m.M
	if z == y {
		goto q
	}
	*I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8))) = 13
	*I(p.Add(a, u(z))) = 21690
q:
	af = *I(p.Add(a, u(l1)))
	ag = i(*S(p.Add(a, v(u(l1))+11)))
	ah = *I(p.Add(a, v(u(c))+632))
	*I(p.Add(a, v(u(c))+8)) = c + 108
	*I(p.Add(a, v(u(c))+4)) = ah
	if ag < 0 {
		goto r
	}
	O = l1
s:
	*I(p.Add(a, u(c))) = O
	ai = Fn9627(m, e, 13178, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto t
	}
	aq = Fn9629(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
j:
	as = Fn25010(m, c+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.G0 = c + 704
	return E
a:
	an = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn25010(m, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
b:
	return 0
d:
	C = T
	goto e
f:
	n = R
	goto g
h:
	P = base.I64_extend_i32_u(n) << 32
	goto i
c:
	t = l
	goto o
r:
	O = af
	goto s
t:
	ak = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn9629(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
}
func Fn46837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, N, e, O, x, P, Q, R, T, U, V, y, W, X, Y i
	var z, Z, o, A, l, B, aa, C, f, D, ab, q, ac, E, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, g, an, h, ao, c, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, F i
	var G, n, aH, aI, H, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, r, s i
	var K, aS, aT, aU, aV, aW, t, w, aX, aY, d, aZ, a0, a1, a2, a3 i
	var a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd j
	_, _, _, _ = ah, aj, aX, a5
	L = m.G0
	b = L - 96
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	e = Fn46828(m, b+48, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	x = Fn48589(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn47144(m, e, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = Fn48589(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	z = m.T0[Y].(func(*base.Module, i) i)(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = e + 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 4)))
	if A == 0 {
		goto e
	}
	l = A
	B = o
j:
	aa = Fn25398(m, l+16, z)
	a = m.M
	C = base.I32_extend8_s(aa)
	if C < 0 {
		goto k
	}
	f = l
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		l = D
		B = f
		goto j
	}
	if f == o {
		goto e
	}
	ab = Fn25398(m, z, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(ab) {
		q = f
		goto m
	}
e:
	q = o
m:
	if q != e+16 {
		goto n
	}
	E = 0
o:
	ad = Fn47146(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		t = 1
		w = l1
		goto d
	}
	af = 0
	ag = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385295, 1))))
	if ag < af {
		goto p
	}
	ah = 0
	ai = *I(p.Add(a, k[23]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = ai
	a7 = *J(p.Add(a, k[24]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a7
q:
	g = Fn11138(m, b+20, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	h = Fn11138(m, b+8, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	c = Fn48592(m, b+32, g, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto s
	}
	aA = *I(p.Add(a, u(h)))
	Fn9058(m, aA)
	a = m.M
s:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aB {
		goto t
	}
	aC = *I(p.Add(a, u(g)))
	Fn9058(m, aC)
	a = m.M
t:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aD {
		goto u
	}
	aE = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, aE)
	a = m.M
u:
	*I(p.Add(a, v(u(b))+20)) = 0
	aF = Fn48002(m, E, c, b+20)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		d = c
		goto c
	}
	F = *I(p.Add(a, v(u(b))+20))
	if aF != 0 {
		r = 1
		s = F
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = G
	n = G
v:
	if n == 0 {
		goto i
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 52, 4)))
	bb = m.T0[aK].(func(*base.Module, i) j)(m, H)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		d = c
		goto c
	}
	*J(p.Add(a, v(u(b))+32)) = bb
	Fn22829(m, l3, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		d = c
		goto c
	}
	aN = *I(p.Add(a, v(u(b))+20))
	aO = Fn47997(m, aN, b+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		d = c
		goto c
	}
	if aO != 0 {
		goto i
	}
	aQ = *I(p.Add(a, v(u(b))+8))
	n = aQ
	goto v
b:
	return 0
a:
	a4 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = Fn46829(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
k:
	f = B
	goto l
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	E = ac
	goto o
c:
	aZ = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+20, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	m.T0[a2].(func(*base.Module, i))(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
d:
	aX = Fn46829(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		d = w
		goto c
	}
	m.G0 = b + 96
	return t
p:
	aj = 0
	ak = *I(p.Add(a, k[24]))
	al = *I(p.Add(a, k[25]))
	Fn16351(m, b+32, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto q
f:
	aw = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ax {
		goto x
	}
	ay = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, ay)
	a = m.M
x:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
g:
	at = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < au {
		goto y
	}
	av = *I(p.Add(a, u(g)))
	Fn9058(m, av)
	a = m.M
y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto f
r:
	aq = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto z
	}
	as = *I(p.Add(a, u(h)))
	Fn9058(m, as)
	a = m.M
z:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto g
h:
	K = 0
	*I(p.Add(a, v(u(b))+20)) = K
	if s == K {
		goto A
	}
	aS = Fn47998(m, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		d = c
		goto c
	}
	Fn9018(m, aS, 12)
	a = m.M
A:
	if c == 0 {
		t = r
		w = c
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	m.T0[aV].(func(*base.Module, i))(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	t = r
	w = c
	goto d
i:
	aR = *I(p.Add(a, v(u(b))+20))
	r = base.B2i32(n != 0)
	s = aR
	goto h
	goto b
}
func Fn46841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, R, c, g, t, S, o, q, w, T, x, h, U, V, y, W i
	var X, Y, f, k, r, z, Z, A, aa, C, ab, ac, D, ad, ae, af i
	var E, F, G, ag, H, s, K, ah, l, L, ai, aj, N, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, n, O, P, ay, az i
	var Q, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, d i
	var aS, aT, aU, aV, aW j
	e = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4))) = e
	g = *I(p.Add(a, base.MemoryEA32(m, u(l0), 132, 136)))
	t = *I(p.Add(a, base.MemoryEA32(m, u(g), 1764, 1768)))
	S = *I(p.Add(a, base.MemoryEA32(m, 0, 14841516, 14841520)))
	*I(p.Add(a, v(u(g))+1764)) = S
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = e
	o = 1
	q = *I(p.Add(a, v(u(l0))+52))
	if q == 0 {
		f = e
		k = o
		goto c
	}
	w = Fn46846(m, q+64, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w == q+68 {
		f = e
		k = o
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA32(m, u(w), 56, 60)))
	if x == 0 {
		f = e
		k = o
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = h
	U = *I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA32(m, u(U+-48), 0, 4)))
	y = h + V
	W = *I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA32(m, u(W), 12, 16)))
	aS = m.T0[X].(func(*base.Module, i) j)(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = h
	k = base.B2i32(aS == -1)
c:
	r = *I(p.Add(a, v(u(l0))+92))
	if r == 0 {
		goto d
	}
	z = Fn46846(m, r+64, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z == r+68 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA32(m, u(z), 56, 60)))
	if A != 0 {
		goto g
	}
d:
	aa = 0
	*B(p.Add(a, v(u(c))+27)) = b(aa)
h:
	if f == 0 {
		goto i
	}
	F = f
j:
	G = 0
	*B(p.Add(a, base.MemoryEA32(m, u(l3), 0, 1))) = b(G)
	*I(p.Add(a, u(l2))) = F
	ag = 1
	*B(p.Add(a, base.MemoryEA32(m, u(l4), 0, 1))) = b(ag)
	d = G
b:
	*I(p.Add(a, v(u(g))+1764)) = t
	m.G0 = c + 32
	return d
e:
	aQ = *I(p.Add(a, v(u(c))+20))
	aR = *I(p.Add(a, base.MemoryEA32(m, u(aQ), 0, 4)))
	*I(p.Add(a, u(l2))) = aR
	d = n
	goto b
a:
	aP = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(g), 1764, 1768))) = t
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	return 0
i:
	H = 0
	*B(p.Add(a, base.MemoryEA32(m, u(l4), 0, 1))) = b(H)
	s = *I(p.Add(a, v(u(l0))+12))
	if s == H {
		goto k
	}
	K = Fn46846(m, s+64, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K != s+68 {
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+20)) = 0
m:
	as = 0
	*B(p.Add(a, base.MemoryEA32(m, u(l3), 0, 1))) = b(as)
	at = Fn47833(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+132))
	aw = Fn47817(m, at, av, l1, c+20)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		d = 1
		goto b
	}
	n = 0
	O = *I(p.Add(a, v(u(c))+20))
	if O == n {
		d = n
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA32(m, u(O), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(ay+-48), 0, 4)))
	Q = P + az
	aA = *I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA32(m, u(aA), 12, 16)))
	aV = m.T0[aB].(func(*base.Module, i) j)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aV
	*I(p.Add(a, u(c))) = 11027292
	Fn46847(m, l0, c, c+28, c+27)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(c))+28))
	if aE != 0 {
		goto n
	}
	aF = i(*B(p.Add(a, v(u(c))+27)))
	if aF&1 == 0 {
		goto o
	}
n:
	aG = Fn47833(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(c))+20))
	Fn47506(m, aG, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = n
	goto b
g:
	C = *I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(ab+-48), 0, 4)))
	D = C + ac
	ad = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA32(m, u(ad), 12, 16)))
	aT = m.T0[ae].(func(*base.Module, i) j)(m, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = k & base.B2i32(aT != -1)
	*B(p.Add(a, v(u(c))+27)) = b(E)
	if E != 0 {
		F = 0
		goto j
	}
	goto h
l:
	l = *I(p.Add(a, base.MemoryEA32(m, u(K), 56, 60)))
	*I(p.Add(a, v(u(c))+20)) = l
	if l == 0 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA32(m, u(L), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA32(m, u(ai+-48), 0, 4)))
	N = L + aj
	ak = *I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA32(m, u(ak), 12, 16)))
	aU = m.T0[al].(func(*base.Module, i) j)(m, N)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aU
	*I(p.Add(a, u(c))) = 11027292
	Fn46847(m, l0, c, c+28, c+27)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(c))+28))
	if ao != 0 {
		goto f
	}
	ap = i(*B(p.Add(a, v(u(c))+27)))
	if ap&1 != 0 {
		goto f
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA32(m, u(l3), 0, 1))) = b(aq)
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l2))) = ar
f:
	d = 0
	goto b
o:
	aK = *I(p.Add(a, v(u(c))+20))
	Fn46848(m, l0+12, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA32(m, u(l0), 184, 188)))
	aN = *I(p.Add(a, v(u(c))+20))
	Fn46848(m, aM+4, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn46958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, l, n, z, A, B, o, C, D, q, E, F, f, G, H i
	var r, K, L, N, O, P, Q, s, d, t, R, T, g, U, w, h i
	var V, W, X, e, Y, Z, aa, x, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, c, an, ao, ap, aq i
	var ar, as, at, au j
	_, _, _, _, _ = P, ah, aj, an, ap
	y = m.G0
	b = y - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+100)) = l
	*I(p.Add(a, v(u(b))+52)) = l0
	base.MemoryFill(m, b+56, i(0), i(40))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(l0))+184)) = b + 52
	*I(p.Add(a, v(u(b))+48)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if B < 0 {
		goto g
	}
	o = l1
h:
	C = Fn46334(m, l, o, 2, b+104)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	q = 1
	if C != 0 {
		c = q
		goto a
	}
	E = Fn46840(m, l0, l1, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		c = q
		goto a
	}
	f = *I(p.Add(a, v(u(b))+48))
	if f != 0 {
		goto i
	}
	c = 0
a:
	an = Fn46843(m, b+52)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn46335(m, b+100)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.G0 = b + 112
	return c
e:
	*I(p.Add(a, v(u(d))+1764)) = t
	*I(p.Add(a, v(u(b))+8)) = 11027476
	al = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < al {
		c = g
		goto a
	}
	am = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, am)
	a = m.M
	c = g
	goto a
d:
	ag = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn46843(m, b+52)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn46335(m, b+100)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
b:
	return 0
g:
	o = A
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, v(u(b))+8)) = 11027476
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-48)), 0, 4)))
	r = f + H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	ar = m.T0[L].(func(*base.Module, i) j)(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	*J(p.Add(a, v(u(b))+24)) = ar
	*J(p.Add(a, v(u(b))+12)) = 8589934593
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	P = Fn12400(m, b+32, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	if O != 0 {
		goto j
	}
	s = 16044116
k:
	*I(p.Add(a, v(u(b))+44)) = s
	d = *I(p.Add(a, v(u(l0))+132))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	R = 0
	*I(p.Add(a, v(u(b))+4)) = R
	T = *I(p.Add(a, k[26]))
	*I(p.Add(a, v(u(d))+1764)) = T
	g = Fn46841(m, l0, b+8, b+4, b+3, b+2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if g != 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(b))+4))
	if w == 0 {
		goto l
	}
	h = Fn8999(m, w, 10282704, 10282752, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if h != 0 {
		goto m
	}
l:
	*I(p.Add(a, u(l3))) = 0
	goto e
f:
	ad = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11027476
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ae {
		goto n
	}
	af = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, af)
	a = m.M
n:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto d
j:
	s = 16043996
	goto k
c:
	ac = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = t
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto f
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 412, 4)))
	e = m.T0[X].(func(*base.Module, i) i)(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*I(p.Add(a, u(l3))) = e
	if e != 0 {
		goto o
	}
	x = 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = x
	Fn46851(m, l0, b+108)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto e
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	x = e + aa
	goto p
}
func Fn47852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ad, b, ae, af, D, ag, E, ah, ai, aj, ak, s, F, G, H i
	var h, al, e, K, L, N, O, am, an, ao, ap, aq, ar, as, at, P i
	var au, av, c, aw, ax, ay, az, aA, Q, aB, t, aC, aD, R, aE, aF i
	var T, aG, w, V, l, W, aH, X, f, Y, aI, Z, aJ, aK, aL, n i
	var g, aM, aN, aO, aP, o, aa, aQ, aR, aS, x, aT, aU, aV, ab, aW i
	var aX, ac, aY, aZ, a0, y, a1, a2, a3, d, z, a4, a5, q i
	var r, A, a6, a7, a8, a9 j
	_, _, _, _, _, _, _ = ae, ai, al, ar, at, aZ, a4
	C = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	ae = Fn47844(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ag = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ag&15 != 0 {
		goto k
	}
	E = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ah == E {
		goto l
	}
k:
	ai = Fn9547(m, D, 0)
	a = m.M
l:
	ak = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388412, 4)))
	if s == ak {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	al = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(a6) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 124, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ao
c:
	at = Fn9550(m, 18388452)
	a = m.M
	P = 0
	au = *I(p.Add(a, u(l4)))
	if au != 0 {
		q = P
		goto f
	}
	av = *I(p.Add(a, k[27]))
	if av < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	Fn51702(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = Fn47146(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		z = 1
		goto g
	}
	Q = Fn48549(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	t = Q + 312
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 312, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+-60)), 0, 4)))
	R = t + aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	T = m.T0[aF].(func(*base.Module, i) i)(m, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	w = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if V == 0 {
		goto h
	}
	l = V
	W = w
t:
	aH = Fn25398(m, l+16, T)
	a = m.M
	X = base.I32_extend8_s(aH)
	if X < 0 {
		goto u
	}
	f = l
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(X)>>29)&4)), 0, 4)))
	if Y != 0 {
		l = Y
		W = f
		goto t
	}
	if f == w {
		goto h
	}
	aI = Fn25398(m, T, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aI) {
		Z = f
		goto w
	}
h:
	Z = w
w:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aK = Fn47999(m, aJ, l1, b+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aK != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 56, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	if aO != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	aa = Fn8999(m, o, 10282852, 10282704, -1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = aa
	if aa != 0 {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	x = m.T0[aS].(func(*base.Module, i) i)(m, o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aV < 0 {
		goto x
	}
	ab = x
y:
	*I(p.Add(a, u(b))) = ab
	Fn52178(m, 3506, 0, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	m.T0[a2].(func(*base.Module, i))(m, y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aj < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	aq = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn12971(m, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
b:
	aY = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = Fn46829(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
u:
	f = W
	goto v
d:
	aX = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ac == 0 {
		goto z
	}
	Fn9018(m, ac, 4)
	a = m.M
z:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto b
x:
	ab = aU
	goto y
}
func Fn47877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ad, b, ae, af, D, ag, E, ah, ai, aj, ak, s, F, G, H i
	var h, al, e, K, L, N, O, am, an, ao, ap, aq, ar, as, at, P i
	var au, av, c, aw, ax, ay, az, aA, aB, Q, aC, t, aD, aE, R, aF i
	var aG, T, aH, w, V, l, W, aI, X, f, Y, aJ, Z, aK, aL, aM i
	var n, g, aN, aO, aP, aQ, o, aa, aR, aS, aT, x, aU, aV, aW, ab i
	var aX, aY, ac, aZ, a0, a1, y, a2, a3, a4, d, z, a5, a6, q i
	var r, A, a7, a8, a9, ba j
	_, _, _, _, _, _, _ = ae, ai, al, ar, at, a0, a5
	C = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	ae = Fn47844(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ag = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ag&15 != 0 {
		goto k
	}
	E = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ah == E {
		goto l
	}
k:
	ai = Fn9547(m, D, 0)
	a = m.M
l:
	ak = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388424, 4)))
	if s == ak {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	al = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(a7) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 76, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ao
c:
	at = Fn9550(m, 18388452)
	a = m.M
	P = 0
	au = *I(p.Add(a, u(l4)))
	if au != 0 {
		q = P
		goto f
	}
	av = *I(p.Add(a, k[27]))
	if av < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn48388(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	Fn47144(m, c, ax+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = Fn47146(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		z = 1
		goto g
	}
	Q = Fn48388(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	t = Q + 312
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 312, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+-60)), 0, 4)))
	R = t + aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	T = m.T0[aG].(func(*base.Module, i) i)(m, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	w = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if V == 0 {
		goto h
	}
	l = V
	W = w
t:
	aI = Fn25398(m, l+16, T)
	a = m.M
	X = base.I32_extend8_s(aI)
	if X < 0 {
		goto u
	}
	f = l
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(X)>>29)&4)), 0, 4)))
	if Y != 0 {
		l = Y
		W = f
		goto t
	}
	if f == w {
		goto h
	}
	aJ = Fn25398(m, T, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aJ) {
		Z = f
		goto w
	}
h:
	Z = w
w:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aL = Fn47999(m, aK, l1, b+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aL != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 56, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	if aP != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	aa = Fn8999(m, o, 10282852, 11027088, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = aa
	if aa != 0 {
		d = g
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	x = m.T0[aT].(func(*base.Module, i) i)(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aW < 0 {
		goto x
	}
	ab = x
y:
	*I(p.Add(a, u(b))) = ab
	Fn52178(m, 3506, 0, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	m.T0[a3].(func(*base.Module, i))(m, y)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a5 = Fn46829(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aj < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	aq = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn12971(m, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
b:
	aZ = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = Fn46829(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
u:
	f = W
	goto v
d:
	aY = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ac == 0 {
		goto z
	}
	Fn9018(m, ac, 4)
	a = m.M
z:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto b
x:
	ab = aV
	goto y
}
func Fn47895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ad, b, ae, af, D, ag, E, ah, ai, aj, ak, s, F, G, H i
	var h, al, e, K, L, N, O, am, an, ao, ap, aq, ar, as, at, P i
	var au, av, c, aw, ax, ay, az, Q, aA, t, aB, aC, R, aD, aE, T i
	var aF, w, V, l, W, aG, X, f, Y, aH, Z, aI, aJ, aK, n, g i
	var aL, aM, aN, aO, o, aa, aP, aQ, aR, x, aS, aT, aU, ab, aV, aW i
	var ac, aX, aY, aZ, y, a0, a1, a2, d, z, a3, a4, q i
	var r, A, a5, a6, a7, a8 j
	_, _, _, _, _, _, _ = ae, ai, al, ar, at, aY, a3
	C = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	ae = Fn47844(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ag = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ag&15 != 0 {
		goto k
	}
	E = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ah == E {
		goto l
	}
k:
	ai = Fn9547(m, D, 0)
	a = m.M
l:
	ak = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388436, 4)))
	if s == ak {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto b
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	al = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto b
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(a5) {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 196, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ao
b:
	at = Fn9550(m, 18388452)
	a = m.M
	P = 0
	au = *I(p.Add(a, u(l4)))
	if au != 0 {
		q = P
		goto f
	}
	av = *I(p.Add(a, k[27]))
	if av < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn50490(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = Fn47146(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 0 {
		z = 1
		goto g
	}
	Q = Fn48497(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	t = Q + 312
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 312, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-60)), 0, 4)))
	R = t + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	T = m.T0[aE].(func(*base.Module, i) i)(m, R)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	w = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if V == 0 {
		goto h
	}
	l = V
	W = w
t:
	aG = Fn25398(m, l+16, T)
	a = m.M
	X = base.I32_extend8_s(aG)
	if X < 0 {
		goto u
	}
	f = l
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(X)>>29)&4)), 0, 4)))
	if Y != 0 {
		l = Y
		W = f
		goto t
	}
	if f == w {
		goto h
	}
	aH = Fn25398(m, T, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aH) {
		Z = f
		goto w
	}
h:
	Z = w
w:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aJ = Fn47999(m, aI, l1, b+12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aJ != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	if aN != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	aa = Fn8999(m, o, 10282852, 11026760, -1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = aa
	if aa != 0 {
		d = g
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	x = m.T0[aR].(func(*base.Module, i) i)(m, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aU < 0 {
		goto x
	}
	ab = x
y:
	*I(p.Add(a, u(b))) = ab
	Fn52178(m, 3506, 0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	m.T0[a1].(func(*base.Module, i))(m, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a3 = Fn46829(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aj < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	aq = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn12971(m, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
c:
	aX = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = Fn46829(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
u:
	f = W
	goto v
d:
	aW = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ac == 0 {
		goto z
	}
	Fn9018(m, ac, 4)
	a = m.M
z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto c
x:
	ab = aT
	goto y
}
func Fn47914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ad, b, ae, af, D, ag, E, ah, ai, aj, ak, s, F, G, H i
	var h, al, e, K, L, N, O, am, an, ao, ap, aq, ar, as, at, P i
	var au, av, c, aw, ax, ay, az, Q, aA, t, aB, aC, R, aD, aE, T i
	var aF, w, V, l, W, aG, X, f, Y, aH, Z, aI, aJ, aK, n, g i
	var aL, aM, aN, aO, o, aa, aP, aQ, aR, x, aS, aT, aU, ab, aV, aW i
	var ac, aX, aY, aZ, y, a0, a1, a2, d, z, a3, a4, q i
	var r, A, a5, a6, a7, a8 j
	_, _, _, _, _, _, _ = ae, ai, al, ar, at, aY, a3
	C = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	ae = Fn47844(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ag = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ag&15 != 0 {
		goto k
	}
	E = 0
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ah == E {
		goto l
	}
k:
	ai = Fn9547(m, D, 0)
	a = m.M
l:
	ak = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388448, 4)))
	if s == ak {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto b
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	al = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto b
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(a5) {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 112, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ao
b:
	at = Fn9550(m, 18388452)
	a = m.M
	P = 0
	au = *I(p.Add(a, u(l4)))
	if au != 0 {
		q = P
		goto f
	}
	av = *I(p.Add(a, k[27]))
	if av < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn51562(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = Fn47146(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 0 {
		z = 1
		goto g
	}
	Q = Fn48563(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	t = Q + 312
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 312, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-60)), 0, 4)))
	R = t + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	T = m.T0[aE].(func(*base.Module, i) i)(m, R)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	w = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if V == 0 {
		goto h
	}
	l = V
	W = w
t:
	aG = Fn25398(m, l+16, T)
	a = m.M
	X = base.I32_extend8_s(aG)
	if X < 0 {
		goto u
	}
	f = l
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(X)>>29)&4)), 0, 4)))
	if Y != 0 {
		l = Y
		W = f
		goto t
	}
	if f == w {
		goto h
	}
	aH = Fn25398(m, T, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aH) {
		Z = f
		goto w
	}
h:
	Z = w
w:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aJ = Fn47999(m, aI, l1, b+12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aJ != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	if aN != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	aa = Fn8999(m, o, 10282852, 11023176, -1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = aa
	if aa != 0 {
		d = g
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	x = m.T0[aR].(func(*base.Module, i) i)(m, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aU < 0 {
		goto x
	}
	ab = x
y:
	*I(p.Add(a, u(b))) = ab
	Fn52178(m, 3506, 0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	m.T0[a1].(func(*base.Module, i))(m, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a3 = Fn46829(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aj < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	aq = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn12971(m, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
c:
	aX = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = Fn46829(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
u:
	f = W
	goto v
d:
	aW = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ac == 0 {
		goto z
	}
	Fn9018(m, ac, 4)
	a = m.M
z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto c
x:
	ab = aT
	goto y
}
func Fn48224(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, d, t, b, w, r, x, y, g, z, h, A, B, C, D i
	var E, F, G, H, J, K, L, N, k, O, P, Q, R, T, U, V i
	var e, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, l, ah, n, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, o, au, q, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX j
	_, _ = x, af
	s = m.G0
	c = s - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11039400
	d = Fn48221(m, l0, 11038980)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11039224
	b = d + 4
	Fn48222(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	r = d + 8
	x = Fn12400(m, r, 18389108)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn11138(m, c+20, 749521)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = Fn11138(m, c+8, 1459708)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	Fn48023(m, b, 9, g, h, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < J {
		goto h
	}
	K = *I(p.Add(a, u(h)))
	Fn9058(m, K)
	a = m.M
h:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < L {
		goto i
	}
	N = *I(p.Add(a, u(g)))
	Fn9058(m, N)
	a = m.M
i:
	k = Fn11138(m, c+20, 403930)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn25388(m, d+44, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, u(k)))
	Fn9058(m, ad)
	a = m.M
k:
	*I(p.Add(a, u(d))) = 11038952
	Fn48225(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = Fn12400(m, r, 18389124)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	l = Fn11138(m, c+20, 848031)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	n = Fn11138(m, c+8, 265207)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	Fn48023(m, b, 17, l, n, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto l
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aq {
		goto m
	}
	ar = *I(p.Add(a, u(n)))
	Fn9058(m, ar)
	a = m.M
m:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < as {
		goto n
	}
	at = *I(p.Add(a, u(l)))
	Fn9058(m, at)
	a = m.M
n:
	o = Fn11138(m, c+20, 848111)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	q = Fn11138(m, c+8, 265228)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	Fn48023(m, b, 18, o, q, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto o
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aL {
		goto p
	}
	aM = *I(p.Add(a, u(q)))
	Fn9058(m, aM)
	a = m.M
p:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		goto q
	}
	aO = *I(p.Add(a, u(o)))
	Fn9058(m, aO)
	a = m.M
q:
	m.G0 = c + 32
	return d
c:
	return 0
a:
	U = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11039320
	V = m.G0
	e = V - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11028624
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < W {
		goto r
	}
	X = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, X)
	a = m.M
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = d + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d + 44
	Fn23093(m, e+12)
	a = m.M
	Y = *I(p.Add(a, v(u(b))+32))
	Fn46651(m, d+32, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(b))+20))
	Fn46652(m, d+20, Z)
	a = m.M
	*I(p.Add(a, u(b))) = 11028864
	aa = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aa {
		goto s
	}
	ab = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, ab)
	a = m.M
s:
	m.G0 = e + 16
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto c
d:
	F = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < G {
		goto t
	}
	H = *I(p.Add(a, u(g)))
	Fn9058(m, H)
	a = m.M
t:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
g:
	C = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < D {
		goto u
	}
	E = *I(p.Add(a, u(h)))
	Fn9058(m, E)
	a = m.M
u:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto d
j:
	Q = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < R {
		goto v
	}
	T = *I(p.Add(a, u(k)))
	Fn9058(m, T)
	a = m.M
v:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
b:
	aD = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11039320
	aE = m.G0
	f = aE - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11028624
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < aF {
		goto w
	}
	aG = *I(p.Add(a, v(u(b))+64))
	Fn9058(m, aG)
	a = m.M
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = d + 56
	Fn23093(m, f+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d + 44
	Fn23093(m, f+12)
	a = m.M
	aH = *I(p.Add(a, v(u(b))+32))
	Fn46651(m, d+32, aH)
	a = m.M
	aI = *I(p.Add(a, v(u(b))+20))
	Fn46652(m, d+20, aI)
	a = m.M
	*I(p.Add(a, u(b))) = 11028864
	aJ = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aJ {
		goto x
	}
	aK = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, aK)
	a = m.M
x:
	m.G0 = f + 16
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto c
e:
	an = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ao {
		goto y
	}
	ap = *I(p.Add(a, u(l)))
	Fn9058(m, ap)
	a = m.M
y:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto b
l:
	ak = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < al {
		goto z
	}
	am = *I(p.Add(a, u(n)))
	Fn9058(m, am)
	a = m.M
z:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto e
f:
	aA = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aB {
		goto A
	}
	aC = *I(p.Add(a, u(o)))
	Fn9058(m, aC)
	a = m.M
A:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
o:
	ax = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ay {
		goto B
	}
	az = *I(p.Add(a, u(q)))
	Fn9058(m, az)
	a = m.M
B:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto f
}
func Fn52036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, q, r, f, aZ, g, a0, l, a1, n, a2, a3, a4, a5, a6, a7 i
	var a8, a9, G, H, o, ba, e, j, bb, h, ad, bc, ae, af, s, bd i
	var ag, ah, ai, aj, ak, al, c, d, t, w, am, x, an, J, ao, ap i
	var aq, y, ar, K, as, at, L, z, N, O, au, P, av, aw, ax, ay i
	var Q, A, be, R, S, az, T, aA, aB, aC, U, V, bf, bg, C, aD i
	var aE, W, X, aF, bh, aG, aH, aI, Y, aJ, aK, aL, aM, Z, aa, bi i
	var D, aN, aO, aP, aQ, aR, E, F, ab, aS, aT, aU, bj, aV, aW, ac i
	var aX i
	_, _ = bb, bh
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = 8
	r = 9
	f = base.I32_div_s(aY+q, r)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = base.I32_div_s(aZ+q, r)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = base.I32_div_s(a0+q, r)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = base.I32_div_s(a1+q, r)
	if f <= g {
		goto c
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	G = a3
a:
	if g < f {
		goto d
	}
	H = g
e:
	if n < l {
		goto f
	}
	o = n
g:
	if G < 999999999 {
		e = H
		goto h
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4))) = 0
	e = H + 1
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	bb = base.B2i32(e+o <= j)
	if e+o <= j {
		h = o
		ad = 0
		goto i
	}
	if j < e {
		goto j
	}
	h = j - e
	ad = 1
i:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(bc)
	ae = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l2))) = e * 9
	if af < ae {
		goto k
	}
	s = af
l:
	*I(p.Add(a, v(u(l2))+4)) = s
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if e+o <= j {
		c = f
		d = g
		t = l
		w = n
		goto m
	}
	ag = h * 9
	if ag < s {
		goto n
	}
	ah = s
o:
	*I(p.Add(a, v(u(l2))+4)) = ah
	if e < g {
		goto p
	}
	ai = g
q:
	if e < f {
		goto r
	}
	aj = f
s:
	if h < n {
		goto t
	}
	ak = n
u:
	if h < l {
		goto v
	}
	al = l
w:
	c = aj
	d = ai
	t = al
	w = ak
m:
	if t <= w {
		goto x
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = 2
	an = w << (uint(x) % 32)
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ao = J + c<<(uint(x)%32)
	if d < c {
		goto y
	}
	ap = 0
z:
	L = ao + an
	z = ao + t<<(uint(x)%32)
	N = J + ap<<2
	O = am
	au = am + d<<(uint(x)%32) + an
	P = J
A:
	av = bd + e<<2 + h<<2
	if u(z) <= u(L) {
		R = av
		S = z
		goto B
	}
	aw = av
	ax = z
C:
	ay = -4
	Q = aw + ay
	A = ax + ay
	be = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = be
	if u(L) < u(A) {
		aw = Q
		ax = A
		goto C
	}
	R = Q
	S = A
B:
	if u(S) <= u(N) {
		W = 0
		X = R
		goto D
	}
	az = 0
	T = au + -4
	aA = R
	aB = S
E:
	aC = -4
	U = aA + aC
	V = aB + aC
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	C = bf + az + bg
	aD = base.B2i32(999999999 < C)
	if 999999999 < C {
		goto F
	}
	aE = C
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aE
	if u(N) < u(V) {
		az = aD
		T = T + -4
		aA = U
		aB = V
		goto E
	}
	W = aD
	X = U
D:
	aF = 2
	bh = base.B2i32(d < c)
	if d < c {
		goto H
	}
	aG = O + d<<(uint(aF)%32)
I:
	if c < d {
		goto J
	}
	aH = d
K:
	aI = aG - aH<<2
	if d < c {
		goto L
	}
	Y = O
M:
	if u(aI) <= u(Y) {
		aP = W
		aQ = X
		goto N
	}
	aJ = W
	aK = X
	aL = aI
O:
	aM = -4
	Z = aK + aM
	aa = aL + aM
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	D = bi + aJ
	aN = base.B2i32(999999999 < D)
	if 999999999 < D {
		goto P
	}
	aO = D
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aO
	if u(Y) < u(aa) {
		aJ = aN
		aK = Z
		aL = aa
		goto O
	}
	aP = aN
	aQ = Z
N:
	if aP == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+-4)), 0, 4))) = 1
R:
	return ad
c:
	if !(g <= f) {
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
		G = a5
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	G = a7 + a9
	goto a
d:
	H = f
	goto e
f:
	o = l
	goto g
j:
	aR = j * 9
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(E)
	F = aR - E
	*I(p.Add(a, u(l2))) = F
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if aR == E {
		goto b
	}
	aS = 9
	aT = base.I32_div_s(F, aS)
	aU = F - aT*aS
	if aU == 0 {
		aV = ab
		goto S
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aU<<2+i(k[28]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = bj + -1
	aV = ab + 4
S:
	if u(F+8) < 17 {
		goto b
	}
	aW = aT
	ac = aV
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 999999999
	aX = aW + -1
	if aX != 0 {
		aW = aX
		ac = ac + 4
		goto T
	}
b:
	*I(p.Add(a, v(u(l2))+4)) = E
	return 2
k:
	s = ae
	goto l
n:
	ah = ag
	goto o
p:
	ai = e
	goto q
r:
	aj = e
	goto s
t:
	ak = h
	goto u
v:
	al = h
	goto w
x:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = 2
	ar = t << (uint(y) % 32)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	as = K + d<<(uint(y)%32)
	if c < d {
		goto U
	}
	at = 0
V:
	L = as + ar
	z = as + w<<(uint(y)%32)
	N = K + at<<2
	O = K
	au = aq + c<<(uint(y)%32) + ar
	P = aq
	goto A
y:
	ap = c - d
	goto z
U:
	at = d - c
	goto V
F:
	aE = C + -1000000000
	goto G
H:
	aG = P + c<<(uint(aF)%32)
	goto I
J:
	aH = c
	goto K
L:
	Y = P
	goto M
P:
	aO = D + -1000000000
	goto Q
}
func Fn52982(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, c, q, P, A, Q, R, S, T, C, h, r, D, V, W, l i
	var X, Y, d, Z, e, aa, ab, ac, ad, ae, af, ag, n, ah, E, ai i
	var aj, ak, al, am, F, an, ao, ap, aq, ar, as, G, f, at, au, s i
	var av, t, H, aw, ax, ay, az, w, aA, x, y, aB, z, aC, aD, aE i
	var g, aF, aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, K, aU, aV, aW, aX, L i
	var aY, aZ, a0, a1, a2, a3, a4, a5, N, a6, a7 j
	_, _, _, _ = ar, aP, aR, aW
	O = m.G0
	c = O - 80
	m.G0 = c
	q = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if P != 0 {
		goto f
	}
	A = Fn52977(m, l0, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if A != 0 {
		L = A
		goto g
	}
f:
	R = *I(p.Add(a, u(l0)))
	S = Fn52812(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = S
	C = 0
	h = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	if r == C {
		l = C
		goto c
	}
	D = 0
	if u(r+51200015) < 399999 {
		l = D
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if r == V {
		l = D
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 1))))
	l = base.B2i32(W&128 == 0)
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))) = b(l)
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = i(u(Y)>>8) & 2047
	d = l0 + 24
	Z = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = aY
	aZ = *J(p.Add(a, v(u(e))+280))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = aZ
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 432, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4))) = aa
	ab = *I(p.Add(a, v(u(e))+296))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = ab
	ac = *I(p.Add(a, v(u(e))+324))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4))) = ac
	ad = *I(p.Add(a, v(u(e))+168))
	*I(p.Add(a, v(u(d))+4)) = ad
	a0 = *J(p.Add(a, v(u(e))+132))
	*J(p.Add(a, v(u(d))+28)) = a0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 500, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 4)))
	*I(p.Add(a, v(u(d))+24)) = af
	a1 = *J(p.Add(a, v(u(e))+140))
	*J(p.Add(a, v(u(d))+36)) = a1
	a2 = *J(p.Add(a, v(u(e))+148))
	*J(p.Add(a, v(u(d))+44)) = a2
	a3 = *J(p.Add(a, v(u(e))+156))
	*J(p.Add(a, v(u(d))+52)) = a3
	ag = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = n
	base.MemoryFill(m, c+36, i(0), i(40))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = ah
	*I(p.Add(a, v(u(n))+184)) = c + 32
	*J(p.Add(a, v(u(c))+24)) = 0
	E = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 60, 4)))
	a4 = m.T0[ao].(func(*base.Module, i) j)(m, F+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = i(*B(p.Add(a, v(u(l0))+232)))
	if aq != 1 {
		N = 0
		goto h
	}
	ar = Fn54176(m, n, a4, c+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *J(p.Add(a, v(u(c))+24))
	N = a5
h:
	G = 0
	*I(p.Add(a, v(u(l0))+48)) = G
	*J(p.Add(a, v(u(l0))+216)) = N
	f = *I(p.Add(a, v(u(l0))+16))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 49, 1))))
	if at&1 == G {
		goto i
	}
	au = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+180)) = au | 1
d:
	ax = *I(p.Add(a, v(u(l0))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 344, 4)))
	*I(p.Add(a, v(u(l0))+144)) = az
	w = *I(p.Add(a, v(u(f))+28))
	if w != 0 {
		goto j
	}
	z = 0
e:
	*I(p.Add(a, v(u(l0))+88)) = z
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 1))))
	if aC&16 == 0 {
		K = f
		goto k
	}
	*I(p.Add(a, v(u(c))+20)) = 14811
	*I(p.Add(a, v(u(c))+16)) = 518332
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	a6 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = a6
	Fn52839(m, aD, c+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 62, 1))))
	if aF&16 == 0 {
		goto l
	}
	Fn53913(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 413, 1))) = b(aH)
	aI = *I(p.Add(a, v(u(g))+60))
	*I(p.Add(a, v(u(g))+60)) = aI | 2097152
l:
	aJ = 0
	o = *I(p.Add(a, k[29]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aJ))
	aK = base.AtomicLoad32_8u(m, o, i(28))
	if aK != 1 {
		goto m
	}
	aL = 0
	base.AtomicStore32_8(m, o, i(28), aL)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[30])) = aS + 1
m:
	aT = *I(p.Add(a, u(q)))
	K = aT
k:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 312, 4)))
	if aU != -1 {
		goto n
	}
	aV = 0
	*B(p.Add(a, v(u(l0))+233)) = b(aV)
n:
	aW = Fn46843(m, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	L = 0
g:
	m.G0 = c + 80
	return L
b:
	return 0
a:
	aO = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn46843(m, c+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto b
i:
	s = *I(p.Add(a, v(u(f))+32))
	if s == 0 {
		goto d
	}
	av = Fn9478(m, s)
	a = m.M
	t = av + 1
	H = Fn9055(m, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	base.MemoryCopy(m, H, s, t)
o:
	*I(p.Add(a, v(u(l0))+48)) = H
	goto d
j:
	aA = Fn9478(m, w)
	a = m.M
	x = aA + 1
	y = Fn9055(m, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if x == 0 {
		z = y
		goto e
	}
	base.MemoryCopy(m, y, w, x)
	z = y
	goto e
}
func Fn53324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, aS, c, aT, K, l, n, L, N, O, e, P, aU, Q, aV, R i
	var aW, S, T, U, w, d, V, aX, W, X, Y, Z, aY, aa, x, ab i
	var aZ, a0, a1, y, ac, ad, a2, ae, a3, af, f, a4, o, a5, ag, a6 i
	var a7, a8, a9, ba, bb, bc, ah, ai, aj, ak, bd, z, be, al, g, q i
	var am, an, ao, ap, aq, ar, bf, bg, bh, A, as, at, au, av, C, aw i
	var ax, r, ay, az, aA, aB, D, s, aC, aD, aE, bi, aF, E, aG, aH i
	var aI, aJ, F, aK, aL, t, aM, aN, aO, aP, aQ, bj, bk, bl, bm, G i
	var bn, bo j
	_, _, _, _ = a6, a8, bb, bl
	aR = 0
	aS = m.G0
	c = aS - 192
	m.G0 = c
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	K = (aR - aT) & l0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 34, 4)))
	L = 24
	N = 65280
	O = 8
	e = n<<(uint(L)%32) | n&N<<(uint(O)%32) | (i(u(n)>>(uint(O)%32))&N | i(u(n)>>(uint(L)%32)))
	P = Fn53374(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 3684
	*I(p.Add(a, v(u(c))+28)) = 509650
	bn = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, v(u(c))+8)) = bn
	Q = P + 128
	Fn58611(m, Q, 0, c+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = Fn53755(m, l2, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 128
	S = 24
	T = 65280
	U = 8
	w = l<<(uint(S)%32) | l&T<<(uint(U)%32) | (i(u(l)>>(uint(U)%32))&T | i(u(l)>>(uint(S)%32)))
	d = c + 184
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+190)), 0, 1))))
	W = i(u(V)>>6) & 15
	if W != 0 {
		goto i
	}
	X = 16384
j:
	Y = X & 130560
	Z = aX<<16&-131072 | Y
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = i(u(V)>>1) & 15
	if aa != 0 {
		goto k
	}
	x = Z & 16645632
	ab = Y
l:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(x)
	aZ = i(u(x) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+190)), 0, 1))) = b(aZ)
	*I(p.Add(a, u(d))) = ab | aY&-131072
	a0 = Fn53310(m, e, w, d, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = *I(p.Add(a, k[31]))
	if u(y) < 32769 {
		goto m
	}
	ac = 4194304
n:
	if u(y) < 16385 {
		goto o
	}
	ad = ac
p:
	a2 = base.I32_div_u_s(ad, y)
	ae = base.I32_rem_u_s(w, a2)
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0+i(u(ae)>>2))), 24, 1))))
	af = 1
	if i(u(a3)>>(uint(ae<<(uint(af)%32)&6)%32))&af != 0 {
		goto q
	}
	f = Fn53297(m, l0, e, d, l2, c+180)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
	o = Fn52838(m, c+28, 3, 12249)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	ag = o + 4
	a6 = Fn9639(m, ag, 1518568, 26)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+24)) = w
	*I(p.Add(a, v(u(c))+20)) = e
	a8 = Fn59032(m, ag, c+20)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	bl = Fn59015(m, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
s:
	G = 1
c:
	m.G0 = c + 192
	return G
a:
	return 0
q:
	Fn58989(m, 383215, 509650, 3694)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = i(512) << (uint(W) % 32)
	goto j
k:
	x = Z | 131072
	ab = i(512) << (uint(aa) % 32) & 130048
	goto l
m:
	ac = 2097152
	goto n
o:
	ad = 1048576
	goto p
r:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 2))))
	ak = 8
	if (aj<<(uint(ak)%32)|i(u(aj)>>(uint(ak)%32)))&65535 == 3 {
		goto t
	}
	Fn53495(m, ah, ai, 3, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
t:
	z = Fn53325(m, f, e, d, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if z == 0 {
		goto u
	}
	al = 0
	g = *I(p.Add(a, k[31]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u((al-g)&z)), 4, 4)))
	am = 24
	an = 65280
	ao = 8
	if u(g) < 32769 {
		goto v
	}
	ap = 4194304
w:
	if u(g) < 16385 {
		goto x
	}
	aq = ap
y:
	ar = base.I32_div_u_s(aq, g)
	bf = base.I32_div_u_s((g+-1)&z+-150, i(u(ar<<1+7)>>3)+24)
	Fn53326(m, f, e, d, q<<(uint(am)%32)|q&an<<(uint(ao)%32)|(i(u(q)>>(uint(ao)%32))&an|i(u(q)>>(uint(am)%32)))+bf*ar, l1, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	G = al
	goto c
b:
	ba = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn59015(m, o)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
u:
	bh = 0
	A = *I(p.Add(a, k[31]))
	if u(A) < 32769 {
		goto z
	}
	as = 4194304
A:
	if u(A) < 16385 {
		goto B
	}
	at = as
C:
	au = base.I32_div_u_s(at, A)
	if u(au) < 2 {
		goto d
	}
	av = i(u(au) >> 1)
	C = bh
D:
	aw = -1
	ax = av + (C ^ aw)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+64+ax<<2)), 0, 4)))
	ay = 24
	az = 65280
	aA = 8
	if r<<(uint(ay)%32)|r&az<<(uint(aA)%32)|(i(u(r)>>(uint(aA)%32))&az|i(u(r)>>(uint(ay)%32))) != aw {
		goto E
	}
	aB = C + 1
	if u(av) <= u(aB) {
		goto d
	}
	C = aB
	goto D
v:
	ap = 2097152
	goto w
x:
	aq = 1048576
	goto y
e:
	Fn53304(m, e, d, f, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto s
f:
	if D == -1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+D<<2)), 64, 4)))
	*I(p.Add(a, v(u(c))+28)) = e
	aC = 24
	aD = 65280
	aE = 8
	*I(p.Add(a, v(u(c))+32)) = s<<(uint(aC)%32) | s&aD<<(uint(aE)%32) | (i(u(s)>>(uint(aE)%32))&aD | i(u(s)>>(uint(aC)%32)))
	Fn53321(m, f, c+28, d, l1, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aF = 0
	E = *I(p.Add(a, k[31]))
	if u(E) < 32769 {
		goto F
	}
	aG = 4194304
G:
	if u(E) < 16385 {
		goto H
	}
	aH = aG
I:
	aI = base.I32_div_u_s(aH, E)
	if u(aI) < 2 {
		goto g
	}
	aJ = i(u(aI) >> 1)
	F = aF
J:
	aK = -1
	aL = aJ + (F ^ aK)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+64+aL<<2)), 0, 4)))
	aM = 24
	aN = 65280
	aO = 8
	if t<<(uint(aM)%32)|t&aN<<(uint(aO)%32)|(i(u(t)>>(uint(aO)%32))&aN|i(u(t)>>(uint(aM)%32))) != aK {
		goto K
	}
	aP = F + 1
	if u(aJ) <= u(aP) {
		goto g
	}
	F = aP
	goto J
d:
	D = -1
	goto f
z:
	as = 2097152
	goto A
B:
	at = 1048576
	goto C
E:
	D = ax
	goto f
h:
	if aQ != -1 {
		G = aF
		goto c
	}
	goto e
g:
	aQ = -1
	goto h
F:
	aG = 2097152
	goto G
H:
	aH = 1048576
	goto I
K:
	aQ = aL
	goto h
}
func Fn56350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, w, f, Z, x, y, c, aa, ab, ac, z, A, B, C, ad i
	var q, D, E, F, g, G, ae, h, k, H, J, K, r, l, af, ag i
	var ah, L, N, n, d, O, P, e, Q, R, S, ai, aj, ak, s, al i
	var T, U, t, am, V, an, o, ao, ap, aq, ar, as, at, au, W, av i
	var aw, X, ax, ay, az i
	var aA, aB, aC, aD j
	_, _, _, _, _ = aa, af, ai, aq, at
	Y = m.G0
	b = Y - 32
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	Z = base.I32_div_s(w-f, i(176))
	if u(Z) < u(l1) {
		goto c
	}
	if l1 == 0 {
		A = f
		goto d
	}
	x = l1 * 176
	y = x
	c = f
e:
	base.MemoryFill(m, c, i(0), i(176))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 10
	aa = Fn15420(m, c+36)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	z = y + -176
	if z != 0 {
		y = z
		c = c + 176
		goto e
	}
	A = f + x
d:
	*I(p.Add(a, v(u(l0))+4)) = A
g:
	m.G0 = b + 32
	return
c:
	B = *I(p.Add(a, u(l0)))
	C = f - B
	ad = base.I32_div_s(C, i(176))
	q = ad + l1
	if 24403224 <= u(q) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	D = base.I32_div_s(w-B, i(176))
	E = D << 1
	if u(q) < u(E) {
		goto i
	}
	F = q
j:
	if u(D) < 12201611 {
		goto k
	}
	g = 24403223
l:
	if g == 0 {
		h = 0
		goto m
	}
	if 24403224 <= u(g) {
		goto n
	}
	G = Fn9055(m, g*176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	h = G
m:
	*I(p.Add(a, v(u(b))+12)) = h
	k = h + C
	*I(p.Add(a, v(u(b))+20)) = k
	H = 176
	*I(p.Add(a, v(u(b))+24)) = h + g*H
	*I(p.Add(a, v(u(b))+16)) = k
	J = l1 * H
	K = k + J
	r = 0
p:
	l = k + r
	base.MemoryFill(m, l, i(0), i(176))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 10
	af = Fn15420(m, l+36)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto q
	}
	L = r + 176
	if J != L {
		r = L
		goto p
	}
	*I(p.Add(a, v(u(b))+20)) = K
	N = *I(p.Add(a, v(u(b))+16))
	n = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, u(l0)))
	O = base.I32_div_s(n-d, i(-176))
	P = N + O*176
	if n == d {
		o = d
		goto r
	}
	e = 0
s:
	Q = d + e
	R = P + e
	base.MemoryCopy(m, R, Q, i(36))
	S = 36
	ai = Fn43912(m, R+S, Q+S)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto t
	}
	U = e + 176
	if d+U != n {
		e = U
		goto s
	}
	t = d
u:
	Fn56321(m, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	V = t + 176
	if V != n {
		t = V
		goto u
	}
	an = *I(p.Add(a, u(l0)))
	o = an
r:
	*I(p.Add(a, u(l0))) = P
	*I(p.Add(a, v(u(l0))+4)) = K
	ao = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(l0))+8)) = ap
	*I(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, v(u(b))+20)) = o
	*I(p.Add(a, v(u(b))+12)) = o
	*I(p.Add(a, v(u(b))+24)) = ao
	aq = Fn56357(m, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto g
f:
	ac = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
a:
	return
h:
	Fn56358(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	X = Fn9036(m, 4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 9706648
	Fn9040(m, X, 9706704, 3542)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = Fn9036(m, 4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 9706628
	Fn9040(m, W, 9706744, 3542)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = E
	goto j
k:
	g = F
	goto l
b:
	as = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn56357(m, b+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
q:
	ah = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
t:
	ak = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto v
	}
	s = e
w:
	Fn56321(m, O*176+N+-176+s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	T = s + -176
	if T != 0 {
		s = T
		goto w
	}
v:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
}
func Fn56391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, c, an, ao, G, s, ap, J, aq, ar, t, K, L, N, w, O i
	var as, P, at, au, av, x, Q, g, R, T, U, V, aw, e, W, j i
	var ax, f, l, n, o, q, r, ay, az, aA, aB, aC, X, Y, y, d i
	var aD, Z, z, aa, aE, aF, A, ab, C, D, aG, ac, E, ad, aH, F i
	var ae, af, aI, aJ, ag, aK, ah, aL, ai, aj, aM, aN, ak, aO, aP, aQ i
	var al i
	_ = az
	am = m.G0
	c = am - 32
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	ao = *I(p.Add(a, v(u(l0))+52))
	G = ao << 1
	s = 2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	J = l2 + 8
	aq = *I(p.Add(a, v(u(l2))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(J+aq<<(uint(s)%32))), 0, 4)))
	t = ap&1073741823 + ar&268435455
	K = i(u(G+5)>>(uint(s)%32)) - i(u(G+3)>>(uint(s)%32)) + t
	if u(an) < u(K) {
		al = 1000
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+28))
	N = *I(p.Add(a, v(u(l0))+48))
	if N != 0 {
		goto d
	}
	w = 0
e:
	O = 8
	as = w<<(uint(O)%32) | i(u(w&65280)>>(uint(O)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 2))) = h(as)
	P = *I(p.Add(a, v(u(l0))+48))
	at = *I(p.Add(a, v(u(l2))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(J+at<<2)), 0, 4)))
	av = *I(p.Add(a, v(u(l2))+8))
	x = av & 1073741823
	Q = au&268435455 + x
	if Q == 0 {
		goto f
	}
	base.MemoryCopy(m, P, l1-x, Q)
f:
	g = *I(p.Add(a, v(u(l0))+32))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 2))))
	T = 8
	U = R<<(uint(T)%32) | i(u(R)>>(uint(T)%32))
	V = U & 65535
	aw = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	W = aw - e
	j = W & g
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 42, 1))))
	if -1 < ax {
		f = V
		goto b
	}
	if U&65535 != 0 {
		goto g
	}
	f = 0
b:
	if u(f) < u(e) {
		goto h
	}
	l = *I(p.Add(a, v(u(j))+34))
	n = *I(p.Add(a, v(u(j))+4))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = n<<(uint(o)%32) | n&q<<(uint(r)%32) | (i(u(n)>>(uint(r)%32))&q | i(u(n)>>(uint(o)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g
	*I(p.Add(a, v(u(c))+4)) = (e + -1) & g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l<<(uint(o)%32) | l&q<<(uint(r)%32) | (i(u(l)>>(uint(r)%32))&q | i(u(l)>>(uint(o)%32)))
	ay = *I(p.Add(a, k[32]))
	az = Fn9386(m, ay, 1557723, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return al
d:
	w = N + t - L
	goto e
g:
	f = (e + -1) & (g + V)
	goto b
h:
	if f != 0 {
		goto j
	}
	X = 0
k:
	Y = -1
	y = X & (e + Y)
	d = P + x
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(W&d)), 42, 1))))
	if Y < aD {
		z = y
		goto l
	}
	if y != 0 {
		goto m
	}
	Z = 0
n:
	z = Z
l:
	aa = 8
	aE = z<<(uint(aa)%32) | i(u(z&65280)>>(uint(aa)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))) = h(aE)
	aF = 0
	A = *I(p.Add(a, k[31]))
	ab = -1
	C = (A + ab) & d
	D = *I(p.Add(a, v(u(l0))+32))
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u((aF-A)&D)), 42, 1))))
	if ab < aG {
		E = C
		goto o
	}
	if C != 0 {
		goto p
	}
	ac = 0
q:
	E = ac
o:
	ad = 8
	aH = E<<(uint(ad)%32) | i(u(E&65280)>>(uint(ad)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(D+-2)), 0, 2))) = h(aH)
	F = i(*B(p.Add(a, v(u(l0))+44)))
	if F != 0 {
		goto r
	}
	ae = -6
s:
	af = d + ae
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	aJ = aI & 240
	*B(p.Add(a, u(af))) = b(aJ)
	if F != 0 {
		goto t
	}
	ag = -5
u:
	aK = *I(p.Add(a, v(u(l0))+52))
	ah = aK<<3 + 16
	aL = i(u(ah) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+ag)), 0, 1))) = b(aL)
	if F != 0 {
		goto v
	}
	ai = -4
w:
	aj = d + ai
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	aN = aM&7 | ah
	*B(p.Add(a, u(aj))) = b(aN)
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(ak)
	*I(p.Add(a, v(u(l0))+32)) = d
	aO = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = aO - K
	aP = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = aP + t
	aQ = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = aQ + ak
	al = 10
	goto a
c:
	return 0
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = j + f
	goto k
m:
	Z = y - (e+65535)&d
	goto n
p:
	ac = C - (A+65535)&D
	goto q
r:
	ae = -5
	goto s
t:
	ag = -4
	goto u
v:
	ai = -3
	goto w
}
func Fn56745(m *base.Module, l0 int32) {
	a := m.M
	var f, ad, c, x, y, ae, af, z, ag, A, C, ah, ai, aj, d, q i
	var g, D, E, ak, al, am, F, G, an, ao, ap, K, aq, r, ar, as i
	var at, l, au, L, av, N, aw, ax, O, ay, az, aA, P, Q, R, S i
	var aB, aC, n, T, W, X, Y, aD, s, Z, aE, aF, aG, aH, o, aa i
	var ab, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var k, e, aR, aS, aT, aU, aV, w, ac, aW, aX, aY j
	_, _, _, _, _, _, _, _, _, _, _, _ = ae, ah, ak, an, ay, aN, aP, aR, aS, aT, aU, aV
	f = 0
	k = 0
	ad = m.G0
	c = ad - 1168
	m.G0 = c
	x = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	y = c + 28
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = k
	*I(p.Add(a, v(u(c))+12)) = y
	ae = 20
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	z = 1
	ag = af + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(ag))
	A = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	C = c + 572
	*I(p.Add(a, u(A))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = k
	*I(p.Add(a, v(u(c))+556)) = C
	ah = 564
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	aj = ai + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(aj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	d = c + 8
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	D = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	E = c + 572
	*I(p.Add(a, v(u(d))+548)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(D))) = E
	ak = 556
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	am = al + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(am))
	*J(p.Add(a, u(d))) = e
	F = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	G = c + 28
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, u(F))) = G
	an = 12
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ap = ao + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ap))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	K = *I(p.Add(a, v(u(c))+1108))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 1100, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(K<<2+r)), 14862256, 1))))
	if ar != 1 {
		goto f
	}
	*I(p.Add(a, v(u(c))+1108)) = r
f:
	if r != 2 {
		goto c
	}
	if K != 2 {
		goto c
	}
	as = i(*B(p.Add(a, v(u(c))+1098)))
	if as != 1 {
		goto g
	}
	at = *I(p.Add(a, v(u(c))+1100))
	l = at<<6&8128 + 18416584
	au = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch au + -1 {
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
	aR = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	L = 0
	*I(p.Add(a, v(u(c))+1100)) = L
	*B(p.Add(a, v(u(c))+1098)) = b(L)
g:
	*I(p.Add(a, v(u(c))+1108)) = 2
c:
	Fn56743(m, l0, c+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	O = i(u(ax)>>1) & 15
	if O != 0 {
		goto l
	}
	w = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	R = base.I32_wrap_i64(j(v(w) >> 32))
	S = base.I32_wrap_i64(w)
	ac = w & -72057594037927936
m:
	aW = j(*U(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4))))
n:
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 184, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	T = 24
	W = 65280
	X = 8
	Y = n<<(uint(T)%32) | n&W<<(uint(X)%32) | (i(u(n)>>(uint(X)%32))&W | i(u(n)>>(uint(T)%32)))
	if Y == -1 {
		goto o
	}
	aD = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1144, 8))) = base.I64_extend_i32_u(Y)<<32 | aW
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = base.I64_extend_i32_u(R)&16777215<<32 | ac | base.I64_extend_i32_u(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 527
	*I(p.Add(a, v(u(c))+1160)) = 339401
	aX = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = aX
	s = 0
	Z = Fn53750(m, c+1144, c+1152, 2, s, s, c, c+8, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 184, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aa = 24
	ab = 65280
	t = 8
	Fn57541(m, aG+12, o<<(uint(aa)%32)|o&ab<<(uint(t)%32)|(i(u(o)>>(uint(t)%32))&ab|i(u(o)>>(uint(aa)%32))), 4, c+t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn54452(m, aD, Z, -1, c+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn56744(m, l0, c+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
d:
	aP = Fn53157(m, c+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto e
	}
	m.G0 = c + 1168
	return
a:
	aM = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = Fn53157(m, c+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
e:
	return
k:
	aV = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	aU = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aT = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	aS = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
l:
	ay = 0
	az = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	P = (az | aA<<16) & 131071
	if P != 0 {
		goto p
	}
	Q = 147456
q:
	R = Q
	S = i(512) << (uint(O) % 32) & 130048
	ac = 0
	goto m
p:
	Q = P | 131072
	goto q
o:
	Fn57561(m, c+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn57447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, d, x, e, f, y, z, A, C, D, E, F, G, H, K i
	var g, h, L, N, O, P, Q, R, T, k, V, W, X, Y, l, Z i
	var n, aa, ab, ac, o, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au i
	var q, av, aw, r, ax, s, ay, t, az, aA, aB j
	w = m.G0
	c = w - 96
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	if u(x) < u(d) {
		goto c
	}
	e = base.B2i32(d == 0)
	switch l2 {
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
	case 6:
		goto j
	default:
	}
a:
	m.G0 = c + 96
	return 0
k:
	as = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < as {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+80))
	au = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, at, au&2147483647)
	a = m.M
	goto a
c:
	Fn58989(m, 297956, 506742, 86)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(e)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+d*40)), 36, 4)))
	*I(p.Add(a, v(u(c))+80)) = an
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18416224, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(c))+72)) = aB
	m.T0[ap].(func(*base.Module, i, i))(m, l1, c+72)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(e)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+d*40)), 32, 1))))
	*I(p.Add(a, v(u(c))+80)) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18416220, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, v(u(c))+64)) = aA
	m.T0[ak].(func(*base.Module, i, i))(m, l1, c+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
h:
	o = c + 88
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(e)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(ad+d*40)), 24, 8)))
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18416228, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = t
	*J(p.Add(a, v(u(c))+48)) = t
	m.T0[af].(func(*base.Module, i, i))(m, l1, c+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
g:
	l = c + 88
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(e)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = 40
	s = *J(p.Add(a, base.MemoryEA(m, v(u(Z+d*n)), 16, 8)))
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18416228, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = s
	*J(p.Add(a, v(u(c))+32)) = s
	m.T0[ab].(func(*base.Module, i, i))(m, l1, c+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
f:
	k = c + 88
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(V+d*40)), 8, 8)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18416228, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = r
	*J(p.Add(a, v(u(c))+16)) = r
	m.T0[X].(func(*base.Module, i, i))(m, l1, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
e:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+d*40)), 0, 4)))
	Fn57275(m, c+80, D+1632, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if K < 0 {
		goto l
	}
	g = c + 80
m:
	if d != 0 {
		goto n
	}
	h = 0
o:
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18416232, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, l1, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto p
	}
	goto k
d:
	f = c + 88
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(e)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(y+d*40)), 0, 4))))
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18416228, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = q
	*J(p.Add(a, u(c))) = q
	m.T0[A].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return 0
p:
	P = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < Q {
		goto q
	}
	R = *I(p.Add(a, v(u(c))+80))
	T = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, R, T&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto b
l:
	g = H
	goto m
n:
	h = g
	goto o
}
func Fn58049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, S, c, s, t, T, W, w, X, x, y, Y, Z, aa, ab, d i
	var o, g, z, A, ac, ad, ae, C, D, af, ag, ah, q, ai, E, aj i
	var ak, al, n, am, F, an, r, k, ao, ap, G, aq, ar, K, as, L i
	var N, at, au, av, O, aw, ax, ay, P, Q, az, aA, aB, aC, aD, aE i
	var l, R, e, aF, aG, aH, aI, aJ, aK, aL j
	_, _, _, _, _, _, _, _, _, _, _ = T, Y, ac, af, aB, aD, aF, aG, aH, aI, aJ
	f = 0
	S = m.G0
	c = S - 1312
	m.G0 = c
	s = c + 184
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = f
	t = c + 196
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = f
	*J(p.Add(a, v(u(c))+708)) = l
	*I(p.Add(a, v(u(c))+180)) = t
	T = 188
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4)))))
	w = 1
	X = W + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4))), u(X))
	x = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = f
	y = c + 740
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = f
	*J(p.Add(a, v(u(c))+1252)) = l
	*I(p.Add(a, v(u(c))+724)) = y
	Y = 732
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4)))))
	aa = Z + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4))), u(aa))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = f
	*B(p.Add(a, v(u(c))+1266)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4))) = f
	base.MemoryFill(m, c+16, i(0), i(63))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = R
	*J(p.Add(a, v(u(c))+80)) = R
	ab = 1
	*B(p.Add(a, v(u(c))+96)) = b(ab)
	base.MemoryFill(m, c+112, i(0), i(56))
	d = c + 176
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	z = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	A = c + 740
	*I(p.Add(a, v(u(d))+548)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = g
	*I(p.Add(a, u(z))) = A
	ac = 556
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ae = ad + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ae))
	*J(p.Add(a, u(d))) = e
	C = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = g
	D = c + 196
	*I(p.Add(a, v(u(d))+4)) = D
	*I(p.Add(a, u(C))) = D
	af = 12
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ah = ag + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ah))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 49, 1))))
	if ai&1 == 0 {
		r = q
		goto c
	}
	E = *I(p.Add(a, v(u(c))+1276))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 14862258, 1))))
	if aj != 1 {
		goto g
	}
	*I(p.Add(a, v(u(c))+1276)) = 2
g:
	if E != 2 {
		r = q
		goto c
	}
	ak = i(*B(p.Add(a, v(u(c))+1266)))
	if ak != 1 {
		goto h
	}
	al = *I(p.Add(a, v(u(c))+1268))
	n = al<<6&8128 + 18416584
	am = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch am + -1 {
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
	aF = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	F = 0
	*I(p.Add(a, v(u(c))+1268)) = F
	*B(p.Add(a, v(u(c))+1266)) = b(F)
h:
	*I(p.Add(a, v(u(c))+1276)) = 2
	an = *I(p.Add(a, v(u(l5))+20))
	r = an
c:
	k = 0
	*I(p.Add(a, v(u(c))+156)) = k
	*B(p.Add(a, v(u(c))+108)) = b(k)
	*J(p.Add(a, v(u(c))+100)) = 141733920768
	*I(p.Add(a, v(u(c))+112)) = k
	*J(p.Add(a, v(u(c))+164)) = 0
	*I(p.Add(a, v(u(c))+92)) = k
	*I(p.Add(a, v(u(c))+148)) = 4
	*I(p.Add(a, v(u(c))+124)) = k
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 49, 1))))
	if ao&128 == k {
		goto m
	}
	Fn54359(m, l5, 0, l1, 4, c+16, 506572, 2351, c+176, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(c))+152)) = 0
	*I(p.Add(a, v(u(c))+144)) = 3
	*I(p.Add(a, v(u(c))+12)) = 2354
	*I(p.Add(a, v(u(c))+8)) = 506572
	ar = *I(p.Add(a, v(u(c))+24))
	aK = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aK
	K = Fn59087(m, ar, l5, l3, -1, c, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = 0
	N = Fn56649(m, l0, c+16, L, K, l2, c+176, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if N != 10 {
		goto e
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 46, 1))))
	if au&192 == 0 {
		goto e
	}
	av = *I(p.Add(a, v(u(c))+24))
	O = 0
	Fn58153(m, av, l1, O, l5, K, 1, O)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	Fn57561(m, c+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, ay)
	a = m.M
	P = 0
	*I(p.Add(a, v(u(c))+156)) = P
	Q = *I(p.Add(a, v(u(c))+92))
	if Q == P {
		goto n
	}
	Fn54401(m, Q, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
n:
	aD = Fn53157(m, c+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	m.G0 = c + 1312
	return N
a:
	aA = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn53157(m, c+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
f:
	return 0
l:
	aJ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	aI = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	aH = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aG = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
m:
	G = 0
	Fn54348(m, l5, G, l1, 4, 33, c+16, G, 506572, 2351, c+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn58609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var q u
	a := m.M
	var ay, c, E, r, e, az, F, s, aA, aB, aC, G, aD, aE, K, L i
	var aF, aG, N, aH, O, aI, P, aJ, t, aK, aL, Q, R, aM, aN, S i
	var aO, T, aP, V, aQ, aR, aS, W, X, aT, aU, Y, aV, Z, aW, aa i
	var aX, aY, aZ, ab, ac, ad, w, ae, x, d, af, a0, a1, ag, f, y i
	var a2, a3, ah, ai, aj, ak, a4, a5, al, am, a6, an, a7, a8, a9, ba i
	var bb, ao, z, g, bc, ap, bd, aq, be, bf, bg, bh, bi, bj, ar, bk i
	var bl, as, l, A, bm, bn, bo, bp, bq, br, bs i
	var n, bt, bu, at, C, au, bv, av, aw, bw, bx, by, bz, ax, D, o j
	var bA, bB j
	_, _, _, _, _, _ = az, a1, bg, bk, bl, bp
	ay = m.G0
	c = ay - 32
	m.G0 = c
	E = m.G1
	r = E + 528
	n = 0
h:
	e = 0
i:
	az = base.AtomicFence(m)
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870652, 4)))
	if u(F) <= u(e) {
		x = F
		d = e
		goto c
	}
	s = e
j:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if aA < 1 {
		goto k
	}
	aB = *I(p.Add(a, k[33]))
	x = aB
	d = s
c:
	if u(d) < u(x) {
		goto d
	}
	af = Fn9143(m)
	a = m.M
	if af != 0 {
		goto l
	}
d:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a1 = base.AtomicFence(m)
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if ag < 1 {
		goto m
	}
	f = ag
n:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(f), base.Ui32(f+-1)))
	if y == f {
		goto o
	}
	if 0 < y {
		f = y
		goto n
	}
m:
	a2 = *I(p.Add(a, k[33]))
	if u(d) < u(a2) {
		e = d
		goto i
	}
	a3 = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if ah == a3 {
		goto e
	}
	D = n + 1
	o = *J(p.Add(a, u(l2)))
	ai = 0
	aj = base.B2i32(ah == 1)
p:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if aj&1 != 0 {
		ao = ak
		goto q
	}
	a4 = m.G1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4+504)), 0, 1))))
	if a5 != 0 {
		goto f
	}
	al = m.G1
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al+504)), 0, 1))) = b(am)
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+512)), 0, 1))))
	if a6&am != 0 {
		goto f
	}
	an = m.G1
	a7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(an+512)), 0, 1))) = b(a7)
	a8 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an+508)), 0, 4))) = a8
f:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(E+508)), 0, 4)))
	ba = *I(p.Add(a, k[34]))
	bb = base.I32_rem_u_s(a9, ba)
	ao = ak + bb<<2
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*J(p.Add(a, v(u(c))+8)) = o
	g = Fn58592(m, z, l0, 4, c+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ap = ai + 1
	bd = *I(p.Add(a, k[34]))
	if u(bd) <= u(ap) {
		goto r
	}
	aq = 0
	if g == aq {
		ai = ap
		aj = aq
		goto p
	}
	*I(p.Add(a, v(u(c))+20)) = g
s:
	bj = 0
	ar = 1
	bk = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(4), 1)), 255, base.Ui32(bj), base.Ui32(ar)))
	bl = base.AtomicFence(m)
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if as < ar {
		goto t
	}
	l = as
u:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(l), base.Ui32(l+-1)))
	if A == l {
		goto v
	}
	if !(A <= 0) {
		l = A
		goto u
	}
t:
	Fn58598(m, z, c+20)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = D
	goto h
b:
	m.G0 = c + 32
	return
e:
	Fn58989(m, 206055, 500973, 69)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*I(p.Add(a, v(u(c))+20)) = g
	if g != 0 {
		goto s
	}
	goto e
o:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(ax)
	bA = j(v(ax) >> 32)
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 50, 2))) = h(bA)
	be = m.G1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+376)), 0, 4)))
	bg = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(bf)))
	if n == 0 {
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = bh + base.I32_wrap_i64(n)
	goto b
w:
	x = ae
	d = w
	goto c
k:
	aC = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	if G == aC {
		goto g
	}
	aD = m.G1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+536)), 0, 1))))
	if aE != 0 {
		goto x
	}
	K = m.G1
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K+536)), 0, 1))) = b(L)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+512)), 0, 1))))
	if aF&L == 0 {
		goto y
	}
	aG = m.G1
	P = aG + 508
z:
	aJ = m.G1
	Fn53267(m)
	a = m.M
	bt = j(*U(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ+528)), 0, 8))) = bt
x:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	at = 0
	t = 14870720
	C = at
	au = at
A:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(bu)>>(uint(C)%64)))&255<<6)), 0, 8)))
	av = bv ^ au
	aw = C + 8
	if aw != 64 {
		t = t + 8
		C = aw
		au = av
		goto A
	}
	aK = m.G1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+536)), 0, 1))))
	if aL != 0 {
		goto B
	}
	Q = m.G1
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+536)), 0, 1))) = b(R)
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+512)), 0, 1))))
	if aM&R == 0 {
		goto C
	}
	aN = m.G1
	V = aN + 508
D:
	aQ = m.G1
	Fn53267(m)
	a = m.M
	bw = j(*U(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ+528)), 0, 8))) = bw
B:
	*J(p.Add(a, u(r))) = av
	aR = m.G1
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+536)), 0, 1))))
	if aS != 0 {
		goto E
	}
	W = m.G1
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(W+536)), 0, 1))) = b(X)
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+512)), 0, 1))))
	if aT&X == 0 {
		goto F
	}
	aU = m.G1
	aa = aU + 508
G:
	aX = m.G1
	Fn53267(m)
	a = m.M
	bx = j(*U(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX+528)), 0, 8))) = bx
E:
	aY = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	by = *J(p.Add(a, u(r)))
	bz = base.I64_rem_u_s(by, base.I64_extend_i32_u(G))
	ab = aZ * base.I32_wrap_i64(bz)
	if ab == aY {
		goto g
	}
	ac = ab
H:
	ad = ac + -1
	if ad != 0 {
		ac = ad
		goto H
	}
g:
	w = s + 1
	ae = *I(p.Add(a, k[33]))
	if u(w) < u(ae) {
		s = w
		goto j
	}
	goto w
y:
	N = m.G1
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N+512)), 0, 1))) = b(aH)
	O = N + 508
	aI = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aI
	P = O
	goto z
C:
	S = m.G1
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S+512)), 0, 1))) = b(aO)
	T = S + 508
	aP = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aP
	V = T
	goto D
F:
	Y = m.G1
	aV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+512)), 0, 1))) = b(aV)
	Z = Y + 508
	aW = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aW
	aa = Z
	goto G
l:
	a0 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a0+28)), 0, 4))) = af
	goto d
a:
	return
v:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(o)
	bB = j(v(o) >> 32)
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 50, 2))) = h(bB)
	bm = m.G1
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm+376)), 0, 4)))
	bo = 20
	bp = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(bn)))
	Fn58593(m, z, c+bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = br + base.I32_wrap_i64(D)
	goto b
}
func Fn60341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	_ = c
	b = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(b)
	*I(p.Add(a, u(l0))) = 11515044
	c = Fn60342(m, l0, l1, 0, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return l0
}
func Fn60342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, e, y, d, l, z, W, b, X, g, f, Y, A, Z, aa, ab i
	var t, n, ac, B, o, ad, C, ae, D, af, ag, E, ah, ai, k, aj i
	var w, F, ak, G, x, al, am, J, an, ao, K, ap, aq, ar, as, at i
	var L, N, O, P, au, av, aw, q, r, ax, Q, R, S, ay, s, az i
	var aA, T, aB, aC, c i
	var aD j
	_, _, _ = al, as, aB
	V = m.G0
	e = V - 64
	m.G0 = e
	if l1 == 0 {
		c = l0
		goto a
	}
	if l3 == 0 {
		c = l0
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if y&17 != 0 {
		c = l0
		goto a
	}
	d = l1 + l2<<1
	if -1 < l3 {
		b = l3
		goto j
	}
	l = 0
k:
	z = l + 2
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 2))))
	if W != 0 {
		l = z
		goto k
	}
	if z == 2 {
		c = l0
		goto a
	}
	b = l >> 1
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = base.I32_extend16_s(y)
	if g < 0 {
		goto l
	}
	f = g >> 5
m:
	if g&8 != 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g&2 != 0 {
		goto n
	}
	A = Y
o:
	if A-f < b {
		goto d
	}
	if g&4 == 0 {
		t = g
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z+-4, i(0), 4)))))
	if aa != 1 {
		goto d
	}
	ab = i(*H(p.Add(a, v(u(l0))+4)))
	t = ab
p:
	n = f + b
	if 4 < b {
		q = t
		r = n
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if t&2 != 0 {
		goto q
	}
	B = ac
r:
	o = B + f<<1
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(ad)
	if b < 2 {
		goto e
	}
	C = 2
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+C)), 0, 2))) = h(ae)
	if b == C {
		goto e
	}
	D = 4
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+D)), 0, 2))) = h(af)
	if b != D {
		goto e
	}
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+6)), 0, 2))) = h(ag)
e:
	E = i(*H(p.Add(a, v(u(l0))+4)))
	if 1023 < n {
		goto s
	}
	ah = E&31 | n<<5
	*H(p.Add(a, v(u(l0))+4)) = h(ah)
	c = l0
a:
	m.G0 = e + 64
	return c
l:
	f = X
	goto m
g:
	aB = Fn60353(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	c = T
	goto a
f:
	if b < 1 {
		s = q
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if q&2 != 0 {
		goto t
	}
	Q = ax
u:
	R = Q + f<<1
	if d == R {
		s = q
		goto h
	}
	S = b << 1
	if S == 0 {
		goto v
	}
	base.MemoryCopy(m, R, d, S)
v:
	ay = i(*H(p.Add(a, v(u(l0))+4)))
	s = ay
h:
	if 1023 < r {
		goto w
	}
	az = s&31 | r<<5
	*H(p.Add(a, v(u(l0))+4)) = h(az)
	c = l0
	goto a
d:
	k = f + b
	if base.B2i32(b < 0) == base.B2i32(k < f) {
		goto x
	}
	Fn60339(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	c = l0
	goto a
n:
	A = 29
	goto o
q:
	B = l0 + 6
	goto r
s:
	*I(p.Add(a, v(u(l0))+8)) = n
	ai = E | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(ai)
	c = l0
	goto a
x:
	w = i(*H(p.Add(a, v(u(l0))+4)))
	if w&25 != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if w&4 == 0 {
		G = 1
		goto y
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F+-4, i(0), 4)))))
	G = base.B2i32(ak == 1)
y:
	if G == 0 {
		goto c
	}
	if w&2 != 0 {
		goto z
	}
	x = F
A:
	if u(d+b<<1) <= u(x) {
		goto c
	}
	if u(x+f<<1) <= u(d) {
		goto c
	}
	al = Fn60341(m, e, d, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	if J&1 == 0 {
		goto B
	}
	Fn60339(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto i
	}
	T = l0
	goto g
b:
	return 0
c:
	L = 2147483637
	N = k>>2 + 128
	if L-k < N {
		goto C
	}
	O = N + k
D:
	P = 0
	au = Fn60343(m, l0, k, O, 1, P, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		c = l0
		goto a
	}
	aw = i(*H(p.Add(a, v(u(l0))+4)))
	q = aw
	r = k
	goto f
z:
	x = l0 + 6
	goto A
i:
	ar = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	as = Fn60353(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
B:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if J&2 != 0 {
		goto E
	}
	K = ao
F:
	ap = Fn60342(m, l0, K, 0, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto i
	}
	T = ap
	goto g
E:
	K = e + 6
	goto F
C:
	O = L
	goto D
t:
	Q = l0 + 6
	goto u
w:
	*I(p.Add(a, v(u(l0))+8)) = r
	aA = s | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(aA)
	c = l0
	goto a
}
func Fn60786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, s, W, t, w, X, Y, x, Z, aa, ab, ac, ad, ae, af i
	var bm, e, ag, bn, bo, y, ah, z, A, ai, aj, B, ak, al, am, an i
	var ao, ap, aq, bp, f, ar, l, as, C, bq, br, at, h, k, au, bs i
	var av, aw, ax, n, ay, bt, az, bu, aA, bv, D, c, o, aB, aC, E i
	var F, aD, aE, G, aF, aG, aH, aI, aJ, aK, aL, bw, d, aM, bx, aN i
	var aO, H, K, aP, aQ, L, aR, aS, aT, aU, aV, aW, aX, by, aY, N i
	var aZ, bz, bA, O, a0, a1, bB, P, a2, Q, a3, bC, bD, R, a4 i
	var a5, S, a6, a7, T, a8, bE, bF, a9, ba, bb, q, bc, bd, be, bf j
	var bG, r, bg, bh, bH, bI, bi, bj, V, bk, bl, bJ, bK, bL j
	b = l1 + 20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 124, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if t+-1 < 1 {
		ae = s
		af = W
		goto f
	}
	w = s
	X = W
	Y = t
	x = t*12 + b + -4
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aa = base.I32_div_u_s(w, Z)
	ab = w - aa*Z
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(X+aa<<2)), 0, 4)))
	ad = Y + -1
	if 1 < u(ad) {
		w = ab
		X = ac
		Y = ad
		x = x + -12
		goto g
	}
	ae = ab
	af = ac
f:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	e = af + bm*ae
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 128, 4)))
	a5 = base.I64_extend_i32_u(ag << (uint(base.B2i32(ag == s+1)) % 32))
	S = a5 + -1
	a6 = Fn60792(m, l1, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	a7 = S & a6
	T = j(v(a5)>>1) + -1
	bo = *I(p.Add(a, v(u(g))+124))
	if v(a7) < v(base.I64_extend_i32_u(bo+1)) {
		goto h
	}
	a8 = T & a6
i:
	y = base.I32_wrap_i64(a8)
	ah = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+64))
	if z+-1 < 1 {
		ap = y
		aq = ah
		goto j
	}
	A = y
	ai = ah
	aj = z
	B = z*12 + b + -4
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	al = base.I32_div_u_s(A, ak)
	am = A - al*ak
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ai+al<<2)), 0, 4)))
	ao = aj + -1
	if 1 < u(ao) {
		A = am
		ai = an
		aj = ao
		B = B + -12
		goto k
	}
	ap = am
	aq = an
j:
	bp = *I(p.Add(a, v(u(b))+72))
	f = aq + bp*ap
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ar == l3 {
		goto l
	}
	l = f
	as = ar
	C = 0
m:
	if l4 == 0 {
		h = C
		goto n
	}
	bq = Fn60794(m, l1, l2, as)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq != 0 {
		goto o
	}
	at = l
p:
	h = at
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k == 0 {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if au == l3 {
		goto r
	}
	l = k
	as = au
	C = h
	goto m
a:
	if c == e {
		goto d
	}
	a9 = j(*U(p.Add(a, v(u(g))+128)))
	ba = -1
	bb = a9 + ba
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))))
	bc = bb & q
	bd = j(v(a9)>>1) + ba
	o = *I(p.Add(a, v(u(g))+124))
	be = base.I64_extend_i32_u(o)
	if v(bc) < v(be) {
		goto s
	}
	bf = bd & q
t:
	aB = base.I32_wrap_i64(bf)
	aC = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+64))
	if E+-1 < 1 {
		aK = aB
		aL = aC
		goto u
	}
	F = aB
	aD = aC
	aE = E
	G = E*12 + b + -4
v:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aG = base.I32_div_u_s(F, aF)
	aH = F - aG*aF
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aD+aG<<2)), 0, 4)))
	aJ = aE + -1
	if 1 < u(aJ) {
		F = aH
		aD = aI
		aE = aJ
		G = G + -12
		goto v
	}
	aK = aH
	aL = aI
u:
	bw = *I(p.Add(a, v(u(b))+72))
	d = aL + bw*aK
	if d != c {
		goto w
	}
	bG = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bG
	aM = 8
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(e+aM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 4))) = bx
	return 0
e:
	bv = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l))) = bv
	D = base.B2i32(l4 != 0)
	c = k
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	az = 0
	if h == az {
		aA = az
		goto y
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aA = bu
y:
	*I(p.Add(a, v(u(l0))+4)) = aA
	goto e
l:
	if l4 == 0 {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
z:
	aw = 0
	ax = base.B2i32(l4 != aw)
	n = *I(p.Add(a, u(f)))
	if n == aw {
		goto A
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(f))) = bE
	ay = 8
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n+ay)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ay)), 0, 4))) = bt
	D = ax
	c = n
	goto a
c:
	return 0
h:
	a8 = a7
	goto i
r:
	if l4 != 0 {
		goto x
	}
	goto e
q:
	bs = m.G1
	av = 126
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+496)), 0, 4))) = av
	return av
o:
	at = C
	goto p
A:
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	*J(p.Add(a, v(u(l1))+104)) = bF + -1
	D = ax
	c = f
	goto a
d:
	return 0
w:
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	bg = bb & r
	if v(bg) < v(be) {
		goto B
	}
	bh = bd & r
C:
	aN = base.I32_wrap_i64(bh)
	aO = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+64))
	if H+-1 < 1 {
		aW = aN
		aX = aO
		goto D
	}
	K = aN
	aP = aO
	aQ = H
	L = H*12 + b + -4
E:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aS = base.I32_div_u_s(K, aR)
	aT = K - aS*aR
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aP+aS<<2)), 0, 4)))
	aV = aQ + -1
	if 1 < u(aV) {
		K = aT
		aP = aU
		aQ = aV
		L = L + -12
		goto E
	}
	aW = aT
	aX = aU
D:
	by = *I(p.Add(a, v(u(b))+72))
	aY = aX + by*aW
	if d == aY {
		goto F
	}
	bH = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bH
	N = 8
	aZ = d + N
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 4))) = bz
	bI = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(d))) = bI
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 4)))
	*I(p.Add(a, u(aZ))) = bA
	O = aY
G:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if a0 != d {
		O = a0
		goto G
	}
	*I(p.Add(a, u(O))) = c
	return 0
s:
	bf = bc
	goto t
F:
	bi = S & q
	bj = base.I64_extend_i32_u(o + 1)
	if v(bi) < v(bj) {
		goto H
	}
	V = T & q
I:
	bk = S & r
	if v(bk) < v(bj) {
		goto J
	}
	bl = T & r
K:
	if V != bl {
		goto L
	}
	if o == base.I32_wrap_i64(V) {
		goto M
	}
	bJ = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bJ
	a1 = 8
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e+a1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+a1)), 0, 4))) = bB
	P = d
N:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if a2 != e {
		P = a2
		goto N
	}
	*I(p.Add(a, u(P))) = c
	return 0
B:
	bh = bg
	goto C
b:
	bL = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bL
	a3 = 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e+a3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+a3)), 0, 4))) = bC
	bD = *I(p.Add(a, u(d)))
	R = c
O:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if a4 != Q {
		R = a4
		goto O
	}
	*I(p.Add(a, u(R))) = bD
	*I(p.Add(a, u(d))) = c
	goto d
L:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	*J(p.Add(a, v(u(l1))+104)) = bK + -1
	Q = 0
	goto b
H:
	V = bi
	goto I
J:
	bl = bk
	goto K
M:
	if D^1|base.B2i32(o != y) != 0 {
		Q = d
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	Q = d
	goto b
}
func Fn61640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a6, b, a7, a8, a9, ba, ap, aq, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, c, au, A, bk, bl, B, bm, bn, bo, bp, bq, br, av, d, aw i
	var C, bs, bt, D, bu, bv, bw, bx, by, bz, ax, e, ay, E, bA, bB i
	var F, bC, bD, bE, bF, bG, bH, az, f, aA, G, bI, bJ, H, bK, bL i
	var bM, bN, bO, bP, aB, g, aC, J, bQ, bR, K, bS, bT, bU, bV, bW i
	var bX, aD, L, ar, as, aE, bY, aF, aG, at, h, bZ, N, b0, b1, O i
	var b2, b3, b4, b5, b6, b7, aH, b8, P, j, Q, b9, ca, R, cb, cc i
	var cd, ce, cf, cg, aI, l, aJ, S, ch, ci, T, cj, ck, cl, cm, cn i
	var co, aK, n, aL, V, cp, cq, W, cr, cs, ct, cu, cv, cw, aM, o i
	var aN, X, cx, cy, Y, cz, cA, cB, cC, cD, cE, aO, q, aP, Z, cF i
	var cG, aa, cH, cI, cJ, cK, cL, cM, aQ, r, aR, ab, cN, cO, ac, cP i
	var cQ, cR, cS, cT, cU, aS, s, aT, ad, cV, cW, ae, cX, cY, cZ, c0 i
	var c1, c2, aU, t, af, aV, ag, c3, c4, c5, c6, c7, c8, c9, da, aW i
	var w, aX, ah, aY, ai, db, dc, dd, de, df, dg, dh, di, aZ, x, aj i
	var a0, ak, dj, dk, dl, dm, dn, do, dp, dq, a1, y, a2, al, a3, am i
	var dr, ds, dt, du, dv, dw, dx, dy, a4, z, an, a5, ao, dz, dA, dB i
	var dC, dD, dE, dF, dG i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bk, bl, bm, bn, bp, bs, bt, bu, bv, bx, bA, bB, bC, bD, bF, bI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJ, bK, bL, bN, bQ, bR, bS, bT, bV, b0, b1, b2, b3, b5, b9, ca
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb, cc, ce, ch, ci, cj, ck, cm, cp, cq, cr, cs, cu, cx, cy, cz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cA, cC, cF, cG, cH, cI, cK, cN, cO, cP, cQ, cS, cV, cW, cX, cY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c0, c3, c4, c5, c6, c8, db, dc, dd, de, dg, dj, dk, dl, dm, do
	_, _, _, _, _, _, _, _, _, _ = dr, ds, dt, du, dw, dz, dA, dB, dC, dE
	a6 = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	a9 = *I(p.Add(a, k[35]))
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 18695444, 4)))
	ap = *I(p.Add(a, k[36]))
	aq = *I(p.Add(a, k[37]))
	bb = *I(p.Add(a, k[38]))
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	be = *I(p.Add(a, k[39]))
	bf = *I(p.Add(a, k[40]))
	bg = *I(p.Add(a, k[41]))
	bh = *I(p.Add(a, k[42]))
	bi = *I(p.Add(a, k[43]))
	bj = *I(p.Add(a, k[44]))
	c = 18652800
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if au == a6 {
	} else {
		Fn9058(m, au)
		a = m.M
		A = 1
		base.AtomicStore32_8(m, c, i(192), A)
		bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(A)))
		bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(A)))
		B = 3904 * b
		bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(B)))
		bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(B)))
		bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(A)))
		if bo != 0 {
		} else {
			bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(B)))
		if u(B) <= u(bq) {
		} else {
			br = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(br))
		}
	}
	av = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(av))
	d = 18653056
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if aw == av {
	} else {
		Fn9058(m, aw)
		a = m.M
		C = 1
		base.AtomicStore32_8(m, d, i(192), C)
		bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(C)))
		bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(C)))
		D = 32 * (bj * b)
		bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(D)))
		bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(D)))
		bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(C)))
		if bw != 0 {
		} else {
			bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(D)))
		if u(D) <= u(by) {
		} else {
			bz = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(bz))
		}
	}
	ax = 0
	*I(p.Add(a, v(u(l1))+80)) = ax
	e = 18653312
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if ay == ax {
	} else {
		Fn9058(m, ay)
		a = m.M
		E = 1
		base.AtomicStore32_8(m, e, i(192), E)
		bA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(200), 4))), base.Ui32(E)))
		bB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(212), 4))), base.Ui32(E)))
		F = 32 * (bi * b)
		bC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(208), 4))), base.Ui32(F)))
		bD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(220), 4))), base.Ui32(F)))
		bE = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(E)))
		if bE != 0 {
		} else {
			bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(i(1))))
		}
		bG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), base.Ui32(F)))
		if u(F) <= u(bG) {
		} else {
			bH = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(bH))
		}
	}
	az = 0
	*I(p.Add(a, v(u(l1))+84)) = az
	f = 18653568
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if aA == az {
	} else {
		Fn9058(m, aA)
		a = m.M
		G = 1
		base.AtomicStore32_8(m, f, i(192), G)
		bI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(G)))
		bJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(G)))
		H = 216 * (bh * b)
		bK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(H)))
		bL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(H)))
		bM = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(G)))
		if bM != 0 {
		} else {
			bN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
		}
		bO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(H)))
		if u(H) <= u(bO) {
		} else {
			bP = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(bP))
		}
	}
	aB = 0
	*I(p.Add(a, v(u(l1))+88)) = aB
	g = 18653824
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if aC == aB {
	} else {
		Fn9058(m, aC)
		a = m.M
		J = 1
		base.AtomicStore32_8(m, g, i(192), J)
		bQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(200), 4))), base.Ui32(J)))
		bR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(212), 4))), base.Ui32(J)))
		K = 88 * (bg * b)
		bS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(208), 4))), base.Ui32(K)))
		bT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(220), 4))), base.Ui32(K)))
		bU = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(J)))
		if bU != 0 {
		} else {
			bV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(i(1))))
		}
		bW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), base.Ui32(K)))
		if u(K) <= u(bW) {
		} else {
			bX = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), u(bX))
		}
	}
	aD = 0
	*I(p.Add(a, v(u(l1))+92)) = aD
	if be != 0 {
		L = bf * b
	} else {
		L = aD
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if ar == 0 {
		P = ar
	} else {
		if L == 0 {
			P = ar
		} else {
			as = 0
			aE = L
			for {
				bY = *I(p.Add(a, v(u(l1))+96))
				aF = bY + as
				aG = aF + 4
				at = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
				if at == 0 {
				} else {
					h = 18654080
					bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
					if at == 0 {
					} else {
						Fn9058(m, at)
						a = m.M
						N = 1
						base.AtomicStore32_8(m, h, i(192), N)
						b0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(N)))
						b1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(N)))
						O = 32 * bZ
						b2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(O)))
						b3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(O)))
						b4 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(N)))
						if b4 != 0 {
						} else {
							b5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
						}
						b6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(O)))
						if u(O) <= u(b6) {
						} else {
							b7 = 0
							atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(b7))
						}
					}
					*I(p.Add(a, u(aG))) = 0
				}
				aH = aE + -1
				if aH != 0 {
					as = as + 8
					aE = aH
					continue
				}
				break
				break
			}
			b8 = *I(p.Add(a, v(u(l1))+96))
			P = b8
		}
	}
	j = 18654080
	if P == 0 {
	} else {
		Fn9058(m, P)
		a = m.M
		Q = 1
		base.AtomicStore32_8(m, j, i(192), Q)
		b9 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(200), 4))), base.Ui32(Q)))
		ca = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(212), 4))), base.Ui32(Q)))
		R = 8 * L
		cb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(208), 4))), base.Ui32(R)))
		cc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(220), 4))), base.Ui32(R)))
		cd = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(Q)))
		if cd != 0 {
		} else {
			ce = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(216), 4))), base.Ui32(i(1))))
		}
		cf = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), base.Ui32(R)))
		if u(R) <= u(cf) {
		} else {
			cg = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(224), 4))), u(cg))
		}
	}
	aI = 0
	*I(p.Add(a, v(u(l1))+96)) = aI
	l = 18654336
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if aJ == aI {
	} else {
		Fn9058(m, aJ)
		a = m.M
		S = 1
		base.AtomicStore32_8(m, l, i(192), S)
		ch = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(200), 4))), base.Ui32(S)))
		ci = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(212), 4))), base.Ui32(S)))
		T = 36 * (bd * b)
		cj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(208), 4))), base.Ui32(T)))
		ck = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(220), 4))), base.Ui32(T)))
		cl = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(216), 4))), base.Ui32(S)))
		if cl != 0 {
		} else {
			cm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(216), 4))), base.Ui32(i(1))))
		}
		cn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(224), 4))), base.Ui32(T)))
		if u(T) <= u(cn) {
		} else {
			co = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(224), 4))), u(co))
		}
	}
	aK = 0
	*I(p.Add(a, v(u(l1))+100)) = aK
	n = 18654592
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if aL == aK {
	} else {
		Fn9058(m, aL)
		a = m.M
		V = 1
		base.AtomicStore32_8(m, n, i(192), V)
		cp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(200), 4))), base.Ui32(V)))
		cq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(212), 4))), base.Ui32(V)))
		W = 136 * (bc * b)
		cr = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(208), 4))), base.Ui32(W)))
		cs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(220), 4))), base.Ui32(W)))
		ct = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(216), 4))), base.Ui32(V)))
		if ct != 0 {
		} else {
			cu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(216), 4))), base.Ui32(i(1))))
		}
		cv = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(224), 4))), base.Ui32(W)))
		if u(W) <= u(cv) {
		} else {
			cw = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(224), 4))), u(cw))
		}
	}
	aM = 0
	*I(p.Add(a, v(u(l1))+104)) = aM
	o = 18654848
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aN == aM {
	} else {
		Fn9058(m, aN)
		a = m.M
		X = 1
		base.AtomicStore32_8(m, o, i(192), X)
		cx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(200), 4))), base.Ui32(X)))
		cy = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(212), 4))), base.Ui32(X)))
		Y = 96 * (bb * b)
		cz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(208), 4))), base.Ui32(Y)))
		cA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(220), 4))), base.Ui32(Y)))
		cB = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(216), 4))), base.Ui32(X)))
		if cB != 0 {
		} else {
			cC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(216), 4))), base.Ui32(i(1))))
		}
		cD = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(224), 4))), base.Ui32(Y)))
		if u(Y) <= u(cD) {
		} else {
			cE = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(224), 4))), u(cE))
		}
	}
	aO = 0
	*I(p.Add(a, v(u(l1))+108)) = aO
	q = 18655104
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if aP == aO {
	} else {
		Fn9058(m, aP)
		a = m.M
		Z = 1
		base.AtomicStore32_8(m, q, i(192), Z)
		cF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(200), 4))), base.Ui32(Z)))
		cG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(212), 4))), base.Ui32(Z)))
		aa = 1456 * (aq * b)
		cH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(208), 4))), base.Ui32(aa)))
		cI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(220), 4))), base.Ui32(aa)))
		cJ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(216), 4))), base.Ui32(Z)))
		if cJ != 0 {
		} else {
			cK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(216), 4))), base.Ui32(i(1))))
		}
		cL = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(224), 4))), base.Ui32(aa)))
		if u(aa) <= u(cL) {
		} else {
			cM = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(224), 4))), u(cM))
		}
	}
	aQ = 0
	*I(p.Add(a, v(u(l1))+112)) = aQ
	r = 18655872
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	if aR == aQ {
	} else {
		Fn9058(m, aR)
		a = m.M
		ab = 1
		base.AtomicStore32_8(m, r, i(192), ab)
		cN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(200), 4))), base.Ui32(ab)))
		cO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(212), 4))), base.Ui32(ab)))
		ac = 1456 * (ap * b)
		cP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(208), 4))), base.Ui32(ac)))
		cQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(220), 4))), base.Ui32(ac)))
		cR = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(216), 4))), base.Ui32(ab)))
		if cR != 0 {
		} else {
			cS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(216), 4))), base.Ui32(i(1))))
		}
		cT = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(224), 4))), base.Ui32(ac)))
		if u(ac) <= u(cT) {
		} else {
			cU = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(224), 4))), u(cU))
		}
	}
	aS = 0
	*I(p.Add(a, v(u(l1))+116)) = aS
	s = 18656640
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	if aT == aS {
	} else {
		Fn9058(m, aT)
		a = m.M
		ad = 1
		base.AtomicStore32_8(m, s, i(192), ad)
		cV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(200), 4))), base.Ui32(ad)))
		cW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(212), 4))), base.Ui32(ad)))
		ae = 400 * (ba * b)
		cX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(208), 4))), base.Ui32(ae)))
		cY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(220), 4))), base.Ui32(ae)))
		cZ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(216), 4))), base.Ui32(ad)))
		if cZ != 0 {
		} else {
			c0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(216), 4))), base.Ui32(i(1))))
		}
		c1 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(224), 4))), base.Ui32(ae)))
		if u(ae) <= u(c1) {
		} else {
			c2 = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(224), 4))), u(c2))
		}
	}
	aU = 0
	*I(p.Add(a, v(u(l1))+120)) = aU
	t = 18656896
	af = a9 * b
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	if aV == aU {
	} else {
		Fn9058(m, aV)
		a = m.M
		ag = 1
		base.AtomicStore32_8(m, t, i(192), ag)
		c3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(200), 4))), base.Ui32(ag)))
		c4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(212), 4))), base.Ui32(ag)))
		c5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(208), 4))), base.Ui32(af)))
		c6 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(220), 4))), base.Ui32(af)))
		c7 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, t, i(216), 4))), base.Ui32(ag)))
		if c7 != 0 {
		} else {
			c8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(216), 4))), base.Ui32(i(1))))
		}
		c9 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, t, i(224), 4))), base.Ui32(af)))
		if u(af) <= u(c9) {
		} else {
			da = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(224), 4))), u(da))
		}
	}
	aW = 0
	*I(p.Add(a, v(u(l1))+124)) = aW
	w = 18656384
	aX = a8 * b
	ah = aX * ap
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if aY == aW {
	} else {
		Fn9058(m, aY)
		a = m.M
		ai = 1
		base.AtomicStore32_8(m, w, i(192), ai)
		db = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(200), 4))), base.Ui32(ai)))
		dc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(212), 4))), base.Ui32(ai)))
		dd = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(208), 4))), base.Ui32(ah)))
		de = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(220), 4))), base.Ui32(ah)))
		df = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, w, i(216), 4))), base.Ui32(ai)))
		if df != 0 {
		} else {
			dg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(216), 4))), base.Ui32(i(1))))
		}
		dh = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, w, i(224), 4))), base.Ui32(ah)))
		if u(ah) <= u(dh) {
		} else {
			di = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(224), 4))), u(di))
		}
	}
	aZ = 0
	*I(p.Add(a, v(u(l1))+128)) = aZ
	x = 18655616
	aj = aX * aq
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if a0 == aZ {
	} else {
		Fn9058(m, a0)
		a = m.M
		ak = 1
		base.AtomicStore32_8(m, x, i(192), ak)
		dj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(200), 4))), base.Ui32(ak)))
		dk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(212), 4))), base.Ui32(ak)))
		dl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(208), 4))), base.Ui32(aj)))
		dm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(220), 4))), base.Ui32(aj)))
		dn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, x, i(216), 4))), base.Ui32(ak)))
		if dn != 0 {
		} else {
			do = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(216), 4))), base.Ui32(i(1))))
		}
		dp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, x, i(224), 4))), base.Ui32(aj)))
		if u(aj) <= u(dp) {
		} else {
			dq = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(224), 4))), u(dq))
		}
	}
	a1 = 0
	*I(p.Add(a, v(u(l1))+132)) = a1
	y = 18656128
	a2 = a7 * b
	al = a2 * ap
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if a3 == a1 {
	} else {
		Fn9058(m, a3)
		a = m.M
		am = 1
		base.AtomicStore32_8(m, y, i(192), am)
		dr = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(200), 4))), base.Ui32(am)))
		ds = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(212), 4))), base.Ui32(am)))
		dt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(208), 4))), base.Ui32(al)))
		du = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(220), 4))), base.Ui32(al)))
		dv = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, y, i(216), 4))), base.Ui32(am)))
		if dv != 0 {
		} else {
			dw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(216), 4))), base.Ui32(i(1))))
		}
		dx = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, y, i(224), 4))), base.Ui32(al)))
		if u(al) <= u(dx) {
		} else {
			dy = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(224), 4))), u(dy))
		}
	}
	a4 = 0
	*I(p.Add(a, v(u(l1))+136)) = a4
	z = 18655360
	an = a2 * aq
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	if a5 == a4 {
	} else {
		Fn9058(m, a5)
		a = m.M
		ao = 1
		base.AtomicStore32_8(m, z, i(192), ao)
		dz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(200), 4))), base.Ui32(ao)))
		dA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(212), 4))), base.Ui32(ao)))
		dB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(208), 4))), base.Ui32(an)))
		dC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(220), 4))), base.Ui32(an)))
		dD = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, z, i(216), 4))), base.Ui32(ao)))
		if dD != 0 {
		} else {
			dE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(216), 4))), base.Ui32(i(1))))
		}
		dF = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, z, i(224), 4))), base.Ui32(an)))
		if u(an) <= u(dF) {
		} else {
			dG = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(224), 4))), u(dG))
		}
	}
	*I(p.Add(a, v(u(l1))+140)) = 0
	return
}
func Fn62078(m *base.Module) {
	a := m.M
	var C, D, E, F, c, G, w, g, x, H, h, y, o, z, q, A i
	var K i
	var f, n, r, e, l, s, L j
	var t d
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18527928, 4))) = D
	E = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))) = b(E)
	Fn61644(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return
	}
	c = -136
	for {
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[45]))), 0, 8))) = f
		G = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[46]))), 0, 1))) = b(G)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[48]))), 0, 8))) = f
		n = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[49]))), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[50]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[51]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[52]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[53]))), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[54]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[55]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[58]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[59]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[60]))), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[61]))), 0, 8))) = f
		w = c + 136
		if u(w) < 8704 {
			c = w
			continue
		}
		break
		break
	}
	g = -32
	for {
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[62]))), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[63]))), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[64]))), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[65]))), 0, 8))) = -1
		x = g + 32
		if u(x) < 288 {
			g = x
			continue
		}
		break
		break
	}
	H = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699208, 8))) = e
	*J(p.Add(a, k[66])) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699224, 8))) = e
	l = -1
	*J(p.Add(a, k[67])) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699272, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699280, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699296, 8))) = e
	*J(p.Add(a, k[68])) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699304, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699312, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699328, 8))) = e
	*J(p.Add(a, k[69])) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699336, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699344, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699352, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699360, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699368, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699376, 8))) = e
	*B(p.Add(a, k[70])) = b(H)
	*J(p.Add(a, base.MemoryEA(m, 0, 18699392, 8))) = e
	*J(p.Add(a, k[71])) = l
	h = -32
	for {
		s = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[72]))), 0, 8))) = s
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[73]))), 0, 8))) = s
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[74]))), 0, 8))) = s
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[75]))), 0, 8))) = -1
		y = h + 32
		if u(y) < 288 {
			h = y
			continue
		}
		break
		break
	}
	*J(p.Add(a, k[76])) = 0
	o = 8
	t = d(1e+07)
	for {
		*J(p.Add(a, base.MemoryEA(m, v(u(o+i(k[76]))), 0, 8))) = base.I64_trunc_sat_f64_u(t)
		z = o + 8
		if z != 3600 {
			o = z
			t = base.F64_mul(t, d(1.0471285480508996))
			continue
		}
		break
		break
	}
	*J(p.Add(a, k[77])) = -1
	q = -3600
	for {
		L = 0
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, q+18699064, i(0), 8))), v(L))
		A = q + 8
		if A != 0 {
			q = A
			continue
		}
		break
		break
	}
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+544)), 0, 4))) = 0
	return
}
func Fn62858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, k, l, n, d, g, K, L, N, o, O, q, r, s i
	var P, Q, t, R, w, x, S, T, y, V, z, W, A, X, c i
	var C, h, D, E, e, F, Y, f, Z, aa, ab, ac, ad, ae, af, ag j
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av j
	G = m.G0
	b = G - 224
	m.G0 = b
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if H&2 != 0 {
		c = 134
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	l = l0 + 24
	n = l1 + 440
	if l == n {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	if 254 < u(d+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, l, n, d)
b:
	g = l2 + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if K != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = g
c:
	x = 128
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = S
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	*I(p.Add(a, u(b))) = 11545148
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	base.MemoryFill(m, b+32, i(0), i(192))
	T = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = T
	y = 1
	Fn62234(m, l1, y, y, 0, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	z = 134
	if k&3 != 2 {
		c = z
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if k != W {
		c = z
		goto a
	}
	A = l0 + 296
	h = *J(p.Add(a, v(u(b))+8))
	if h == 0 {
		goto h
	}
	X = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = h
	D = *J(p.Add(a, v(u(b))+24))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	if v(E) < v(D) {
		goto i
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8))) = e * E
	*J(p.Add(a, v(u(l0))+312)) = e * D
	F = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+304)) = e * F
	Y = base.I64_div_u_s(F, h)
	*J(p.Add(a, v(u(l0))+320)) = e * Y
j:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = ag
	ah = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l0))+360)) = ah * 1000000
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 8))) = as * 1000
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8))) = av
	c = 0
a:
	m.G0 = b + 224
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = 0
	goto b
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	N = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if o != 0 {
		goto k
	}
	q = 0
l:
	r = *I(p.Add(a, v(u(l2))+156))
	if u(q+-1) < u(L) {
		goto m
	}
	s = g
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = s
	if r == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l2))+164))
	Q = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	if t != 0 {
		goto o
	}
	w = 0
p:
	if u(w+-1) < u(P) {
		x = 136
		goto f
	}
	goto c
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = O
	goto l
m:
	s = r
	goto n
o:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = R
	goto p
g:
	return 0
h:
	base.MemoryFill(m, A, i(0), i(224))
	c = 0
	goto a
i:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+320)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+312)), 0, 8))) = f
	goto j
}
func Fn62902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, k, l, n, d, g, K, L, N, o, O, q, r, s i
	var P, Q, t, R, w, x, S, T, y, V, z, W, A, X, c i
	var C, h, D, E, e, F, Y, f, Z, aa, ab, ac, ad, ae, af, ag j
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av j
	G = m.G0
	b = G - 224
	m.G0 = b
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if H&2 != 0 {
		c = 134
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	l = l0 + 24
	n = l1 + 440
	if l == n {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if 95 < u(d+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, l, n, d)
b:
	g = l2 + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if K != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = g
c:
	x = 128
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = S
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	*I(p.Add(a, u(b))) = 11545148
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	base.MemoryFill(m, b+32, i(0), i(192))
	T = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = T
	y = 1
	Fn62235(m, l1, y, y, 0, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	z = 134
	if k&3 != 2 {
		c = z
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if k != W {
		c = z
		goto a
	}
	A = l0 + 136
	h = *J(p.Add(a, v(u(b))+8))
	if h == 0 {
		goto h
	}
	X = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = h
	D = *J(p.Add(a, v(u(b))+24))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	if v(E) < v(D) {
		goto i
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = e * E
	*J(p.Add(a, v(u(l0))+152)) = e * D
	F = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+144)) = e * F
	Y = base.I64_div_u_s(F, h)
	*J(p.Add(a, v(u(l0))+160)) = e * Y
j:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8))) = ag
	ah = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l0))+200)) = ah * 1000000
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8))) = as * 1000
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8))) = av
	c = 0
a:
	m.G0 = b + 224
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = 0
	goto b
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	N = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if o != 0 {
		goto k
	}
	q = 0
l:
	r = *I(p.Add(a, v(u(l2))+156))
	if u(q+-1) < u(L) {
		goto m
	}
	s = g
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = s
	if r == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l2))+164))
	Q = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	if t != 0 {
		goto o
	}
	w = 0
p:
	if u(w+-1) < u(P) {
		x = 136
		goto f
	}
	goto c
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = O
	goto l
m:
	s = r
	goto n
o:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = R
	goto p
g:
	return 0
h:
	base.MemoryFill(m, A, i(0), i(224))
	c = 0
	goto a
i:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = f
	goto j
}
func Fn63885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, N, c, y, q, z, A, d, e, f, O, P, C, Q, R, S i
	var T, V, W, X, l, Y, n, Z, g, h, F, D, r, s, t, E i
	var aa, ab, ac, G, ad, ae, af, ag, ah, ai, aj, ak, al, o, am, an i
	var ao, ap, aq, ar i
	var as, at, au, av, aw, ax, K, w, ay, az, aA, aB, aC, aD, L, x j
	var aE j
	_, _, _ = R, T, W
	k = 0
	N = m.G0
	c = N - 528
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 1))) = b(k)
	*I(p.Add(a, v(u(c))+520)) = k
	y = 16044356
	*I(p.Add(a, v(u(c))+516)) = y
	q = 1
	*I(p.Add(a, v(u(c))+512)) = q
	z = 1499037
	*I(p.Add(a, v(u(c))+508)) = z
	*B(p.Add(a, v(u(c))+504)) = b(k)
	*I(p.Add(a, v(u(c))+500)) = k
	*I(p.Add(a, v(u(c))+496)) = y
	*I(p.Add(a, v(u(c))+492)) = q
	*I(p.Add(a, v(u(c))+488)) = z
	*B(p.Add(a, v(u(c))+484)) = b(k)
	*I(p.Add(a, v(u(c))+480)) = k
	*I(p.Add(a, v(u(c))+476)) = y
	*I(p.Add(a, v(u(c))+472)) = q
	*I(p.Add(a, v(u(c))+468)) = z
	A = l3
	d = q
	e = q
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if f == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 2))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+i(u(C)>>3))), 0, 1))))
	if i(u(Q)>>(uint(C&7)%32))&1 == 0 {
		g = d
		h = e
		goto a
	}
	switch C {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	default:
		g = d
		h = e
	}
a:
	A = A + 4
	d = g
	e = h
	goto i
b:
	am = i(*B(p.Add(a, v(u(c))+484)))
	if am != 1 {
		goto p
	}
	an = *I(p.Add(a, v(u(c))+468))
	Fn9058(m, an)
	a = m.M
p:
	ao = i(*B(p.Add(a, v(u(c))+504)))
	if ao != 1 {
		goto q
	}
	ap = *I(p.Add(a, v(u(c))+488))
	Fn9058(m, ap)
	a = m.M
q:
	aq = i(*B(p.Add(a, v(u(c))+524)))
	if aq != 1 {
		goto r
	}
	ar = *I(p.Add(a, v(u(c))+508))
	Fn9058(m, ar)
	a = m.M
r:
	m.G0 = c + 528
	return o
c:
	af = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 1))))
	if ag != 1 {
		goto s
	}
	ah = *I(p.Add(a, v(u(c))+468))
	Fn9058(m, ah)
	a = m.M
s:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 1))))
	if ai != 1 {
		goto t
	}
	aj = *I(p.Add(a, v(u(c))+488))
	Fn9058(m, aj)
	a = m.M
t:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 1))))
	if ak != 1 {
		goto u
	}
	al = *I(p.Add(a, v(u(c))+508))
	Fn9058(m, al)
	a = m.M
u:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
j:
	F = 151
	if u(d+-3) < 4294967294 {
		o = F
		goto b
	}
	if u(e+-3) < 4294967294 {
		o = F
		goto b
	}
	D = 131
	r = *I(p.Add(a, v(u(c))+512))
	if r == 0 {
		o = D
		goto b
	}
	s = *I(p.Add(a, v(u(c))+492))
	if s == 0 {
		o = D
		goto b
	}
	t = *I(p.Add(a, v(u(c))+472))
	if t == 0 {
		o = D
		goto b
	}
	E = 0
	*B(p.Add(a, v(u(c))+368)) = b(E)
	*B(p.Add(a, v(u(c))+108)) = b(E)
	*B(p.Add(a, v(u(c))+8)) = b(E)
	if 96 < u(r) {
		goto v
	}
	*I(p.Add(a, v(u(c))+464)) = r
	if r == 0 {
		goto f
	}
	aa = *I(p.Add(a, v(u(c))+508))
	base.MemoryCopy(m, c+368, aa, r)
f:
	if 255 < u(s) {
		goto w
	}
	*I(p.Add(a, v(u(c))+364)) = s
	if s == 0 {
		goto g
	}
	ab = *I(p.Add(a, v(u(c))+488))
	base.MemoryCopy(m, c+108, ab, s)
g:
	if 96 < u(t) {
		goto x
	}
	*I(p.Add(a, v(u(c))+104)) = t
	if t == 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(c))+468))
	base.MemoryCopy(m, c+8, ac, t)
h:
	G = 1
	ad = Fn62104(m, c+368, c+108, c+8, base.B2i32(d == G), base.B2i32(e == G))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	o = ad
	goto b
o:
	n = *I(p.Add(a, v(u(f))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	switch Z + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		L = 0
	case 7:
		goto C
	}
D:
	x = L
d:
	g = d
	h = base.I32_wrap_i64(x)
	goto a
n:
	l = *I(p.Add(a, v(u(f))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	switch Y + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
		K = 0
	case 7:
		goto I
	}
J:
	w = K
e:
	g = base.I32_wrap_i64(w)
	h = e
	goto a
m:
	W = Fn10917(m, f, 0, c+468)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	g = d
	h = e
	goto a
l:
	T = Fn10917(m, f, 0, c+508)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	g = d
	h = e
	goto a
k:
	R = Fn10917(m, f, 0, c+488)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	g = d
	h = e
	goto a
I:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	K = ax
	goto J
H:
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	w = aw
	goto e
G:
	au = j(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	w = au | av<<16
	goto e
F:
	at = j(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	w = at
	goto e
E:
	as = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	w = as
	goto e
C:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	L = aD
	goto D
B:
	aC = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	x = aC
	goto d
A:
	aA = j(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	x = aA | aB<<16
	goto d
z:
	az = j(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	x = az
	goto d
y:
	ay = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	x = ay
	goto d
v:
	*I(p.Add(a, v(u(c))+464)) = 0
	goto f
w:
	*I(p.Add(a, v(u(c))+364)) = 0
	goto g
x:
	*I(p.Add(a, v(u(c))+104)) = 0
	goto h
}
func Fn66245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, d, Z, aZ, a0, aa, ab, a1, a2, a3, a4, c, ac, k, ad, ae i
	var af, ag, a5, x, e, ah, l, y, ai, o, z, aj, ak, A, C, al i
	var a6, a7, n, am, an, a8, ao, a9, D, ap, aq, ba, ar, bb, as, bc i
	var at, E, au, bd, av, be, F, aw, bf, ax, q, r, bg, bh, bi, bj i
	var f, g, ay, G, az, bk, bl, bm, bn, aA, aB, bo, bp, H, K, bq i
	var L, aC, br, aD, aE, s, N, O, P, Q, R, aF, aG, bs, S, aH i
	var bt, t, T, aI, aJ, aK, w, U, bu, aL, aM, aN, aO, aP, bv, aQ i
	var h, V, aR, bw, aS, bx, aT, aU, W, by, aV, aW, bz, X, bA, bB i
	var bC, Y i
	var aX j
	aY = m.G0
	d = aY - 96
	m.G0 = d
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if Z&1 == 0 {
		goto h
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	aa = a0
i:
	if aa == 0 {
		goto j
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = ab
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, l0, d+92, d+88)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		Y = ab
		goto e
	}
	c = d + 4
	aX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = -4294967296
	ac = i(*B(p.Add(a, u(l1))))
	if ac&1 == 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k == 0 {
		goto f
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ad
	if ad != 0 {
		goto k
	}
	ae = 0
	q = ae
	r = ae
b:
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(c))) = q
	bg = *I(p.Add(a, v(u(c))+12))
	if bg != 0 {
		goto l
	}
	bh = *I(p.Add(a, v(u(d))+88))
	X = bh
g:
	bA = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 12, 4)))
	m.T0[bB].(func(*base.Module, i, i))(m, l0, X)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
j:
	Y = 1
e:
	m.G0 = d + 96
	return Y
h:
	aa = i(u(base.I32_extend8_s(Z)) >> 1)
	goto i
a:
	return 0
l:
	bi = *I(p.Add(a, u(c)))
	bj = *I(p.Add(a, v(u(c))+4))
	f = bj
	g = bi
c:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	G = *I(p.Add(a, v(u(d))+88))
	if u(f) <= u(G) {
		goto m
	}
	if G == 0 {
		goto n
	}
	base.MemoryCopy(m, ay, g, G)
n:
	az = *I(p.Add(a, v(u(d))+88))
	bk = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i, i) i)(m, l0, d+92, d+88)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		f = f - az
		g = g + az
		goto c
	}
	Y = 0
	goto e
f:
	F = 1
	aw = i(u(base.I32_extend8_s(ac)) >> (uint(F) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aw
	bf = i(*B(p.Add(a, u(l1))))
	if bf&F != 0 {
		goto o
	}
	ax = l1 + F
p:
	q = ax
	r = aw
	goto b
k:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))))
	if af != 2 {
		x = af
		e = k
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 1))))
	x = a5
	e = ag
q:
	ah = x & 255
	if ah != 3 {
		goto r
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l)), 24, 1))) = b(y)
	ai = l << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 36, 4))) = e
	if l == 0 {
		al = y
		goto s
	}
	o = l + 23
	z = ai + 32
	aj = y
	ak = e
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ak+aj<<2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = A
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 10, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(C)
	if 1 < u(o+-23) {
		o = o + -1
		z = z + -4
		aj = C
		ak = A
		goto t
	}
	al = C
s:
	a6 = *I(p.Add(a, u(e)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(a7+al<<2)), 12, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = a6 - am
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))))
	if an != 1 {
		D = n
		ap = an
		aq = 0
		goto u
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 1))))
	D = ao
	ap = a9
	aq = a8
u:
	if u(ap&255) < 6 {
		goto v
	}
	ar = D + 9
w:
	q = ar + aq
	r = am
	goto b
r:
	*I(p.Add(a, v(u(c))+8)) = e
	if ah != 1 {
		at = x
		E = e
		au = 0
		goto x
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 1))))
	at = bc
	E = as
	au = bb
x:
	if u(at&255) < 6 {
		goto y
	}
	av = E + 9
z:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = av + au
	r = be
	goto b
v:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	ar = ba
	goto w
y:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	av = bd
	goto z
o:
	ax = 0
	goto p
A:
	X = H
	goto g
m:
	if f == 0 {
		goto B
	}
	base.MemoryCopy(m, ay, g, f)
B:
	aA = *I(p.Add(a, v(u(c))+12))
	aB = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+12)) = aA - aB
	bo = *I(p.Add(a, v(u(d))+92))
	*I(p.Add(a, v(u(d))+92)) = bo + f
	bp = *I(p.Add(a, v(u(d))+88))
	H = bp - f
	*I(p.Add(a, v(u(d))+88)) = H
	if aA == aB {
		X = H
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if K < 0 {
		goto d
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d+40+K<<2)), 0, 4)))
	if bq == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(c))+16))
	if L == 0 {
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 11, 1))))
	aD = i(*B(p.Add(a, v(u(c))+24)))
	if br+-1 != aD {
		goto C
	}
	aE = 0
	s = aE
	N = 40
	O = 24
	P = 36
D:
	if K == s {
		aQ = L
		h = aE
		goto E
	}
	Q = 4
	R = 1
	aF = d + Q
	aG = s + R
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF+s+25)), 0, 1))))
	S = bs + R
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF+N)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 11, 1))))
	if S == bt {
		s = aG
		N = N + Q
		O = O + R
		P = P + Q
		goto D
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d+4+aG+24)), 0, 1))) = b(S)
	t = O
	T = P
	aI = aH
	aJ = S
F:
	aK = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ<<2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK+T)), 0, 4))) = w
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 10, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aK+t)), 0, 1))) = b(U)
	if 1 < t+-23 {
		t = t + -1
		T = T + -4
		aI = w
		aJ = U
		goto F
	}
	bu = *I(p.Add(a, v(u(c))+16))
	aN = w
	aO = bu
	aP = U
G:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aN+aP<<2)), 12, 4)))
	aQ = aO
	h = bv
E:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = aQ - V
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))))
	if aR != 1 {
		aT = 0
		aU = aR
		W = h
		goto H
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 1))))
	aT = bw
	aU = bx
	W = aS
H:
	if u(aU&255) < 6 {
		goto I
	}
	aV = W + 9
J:
	*I(p.Add(a, v(u(c))+4)) = V
	aW = aV + aT
	*I(p.Add(a, u(c))) = aW
	bz = *I(p.Add(a, v(u(c))+12))
	if bz != 0 {
		f = V
		g = aW
		goto c
	}
	goto A
C:
	aM = aD + 1
	*B(p.Add(a, v(u(c))+24)) = b(aM)
	aN = aC
	aO = L
	aP = aM & 255
	goto G
d:
	*J(p.Add(a, u(c))) = 0
	aL = 0
	f = aL
	g = aL
	goto c
I:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aV = by
	goto J
}
