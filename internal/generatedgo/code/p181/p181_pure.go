package p181

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p180"
	"sync/atomic"
	p "unsafe"
)

func Fn158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aC, aD, aE, ac, F, aF, aG, aH, S, aI, aJ, y, ad, T, h i
	var U, aK, aL, aM, z, aN, A, aO, ae, af, aP, aQ, ag, r, s, V i
	var aR, aS, aT, C, aU, aV, aW, W, aX, aY, aZ, D, a0, t, k, X i
	var d, ah, a1, a2, ai, a3, a4, G, H, w, K, b, a5, aj, Y, a6 i
	var a7, a8, c, a9, ba, bb, ak, L, N, O, bc, bd, be, al, am, an i
	var ao, ap, aq, P, bf, bg, bh, ar, as, at, au, av, aw, ax, bi, bj i
	var ay, l, bk, Z, x, bl, az, bm, bn, bo, n, o, q, bp, bq, br i
	var bs, bt, aa, bu, bv, bw, Q, e, f, g, ab, bx, by, bz, R, aA i
	var bA i
	var aB j
	_, _ = aP, aV
	E = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 18, 1))))
	if aD&3 != 0 {
		t = E
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	if base.B2i32(aB&4194304 == 0) == 0 {
		goto s
	}
	k = l1
	X = E
	d = l2
l:
	ah = *I(p.Add(a, v(u(l0))+12))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 40, 1))))
	if a2&8 != 0 {
		goto m
	}
	ai = *I(p.Add(a, u(ah)))
	if ai < 772 {
		goto m
	}
	if ai != 65536 {
		goto t
	}
m:
	Fn562(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn331(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
t:
	G = 0
	H = G
	w = G
	K = G
	b = G
u:
	if k != 0 {
		goto v
	}
	aj = -1
w:
	if aj <= w {
		aA = b
		goto n
	}
	Y = 0
	if k == Y {
		c = Y
		goto d
	}
	if w < 0 {
		c = Y
		goto d
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if a6 <= w {
		c = 0
		goto d
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+w<<2)), 0, 4)))
	c = a8
d:
	a9 = *I(p.Add(a, v(u(l0))+12))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 116, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	ak = c + bb&8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 36, 4)))
	N = *I(p.Add(a, v(u(l0))+36))
	O = *I(p.Add(a, v(u(ak))+32))
	if N == O {
		ap = 0
		goto o
	}
	bc = *I(p.Add(a, v(u(l0))+12))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 116, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 40, 1))))
	if be&8 != 0 {
		goto x
	}
	if N < O {
		goto y
	}
	al = 1
z:
	aq = al
A:
	if aq < 0 {
		e = H
		f = K
		g = b
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+36))
	if P == L {
		av = 0
		goto p
	}
	bf = *I(p.Add(a, v(u(l0))+12))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 116, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 40, 1))))
	if bh&8 != 0 {
		goto B
	}
	if P < L {
		goto C
	}
	ar = 1
D:
	aw = ar
E:
	if 0 < aw {
		e = H
		f = K
		g = b
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+12))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 116, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 40, 1))))
	if bj&8 != 0 {
		goto q
	}
	ay = *I(p.Add(a, u(ax)))
	if ay < 772 {
		goto q
	}
	if ay != 65536 {
		n = H
		o = K
		goto e
	}
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bk = *I(p.Add(a, v(u(l0))+736))
	Z = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	bl = *I(p.Add(a, v(u(l0))+740))
	az = base.B2i32(l&bk == Z) | base.B2i32(x&bl == Z)
	if l&4 == Z {
		goto F
	}
	if az != 0 {
		e = l
		f = x
		g = b
		goto b
	}
	bm = *I(p.Add(a, v(u(c))+12))
	bn = Fn515(m, l0, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		n = l
		o = x
		goto e
	}
	e = l
	f = x
	g = b
b:
	H = e
	w = w + 1
	K = f
	b = g
	goto u
c:
	k = l2
	X = t
	d = l1
	goto l
s:
	if aB&2097152 == 0 {
		t = E
		goto c
	}
	if l1 != 0 {
		goto G
	}
	ac = -1
H:
	if ac < 1 {
		t = E
		goto c
	}
	F = 0
	if l1 == F {
		S = F
		goto r
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if aF <= F {
		S = 0
		goto r
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+0)), 0, 4)))
	S = aH
r:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	if aI != 524288 {
		t = F
		goto c
	}
	if l2 != 0 {
		goto I
	}
	y = -1
J:
	ad = 0
	if ad < y {
		goto K
	}
	T = ad
L:
	h = 0
M:
	if T == h {
		t = 0
		goto c
	}
	U = 0
	if l2 == U {
		z = U
		goto f
	}
	if h < 0 {
		z = U
		goto f
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aK <= h {
		z = 0
		goto f
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+h<<2)), 0, 4)))
	z = aM
f:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	if aN == 524288 {
		goto N
	}
	h = h + 1
	goto M
G:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = aE
	goto H
I:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = aJ
	goto J
K:
	T = y
	goto L
N:
	A = Fn4781(m, 0, y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if A == 0 {
		t = 0
		goto c
	}
	ae = h
	af = z
O:
	aP = Fn4792(m, A, af)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ag = ae
P:
	r = ag + 1
	if r < y {
		goto Q
	}
	s = 0
R:
	if T != s {
		goto S
	}
	k = A
	X = A
	d = l1
	goto l
a:
	return 0
Q:
	W = 0
	if l2 == W {
		D = W
		goto g
	}
	if r < 0 {
		D = W
		goto g
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aX <= r {
		D = 0
		goto g
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+r<<2)), 0, 4)))
	D = aZ
g:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if a0 == 524288 {
		ae = r
		af = D
		goto O
	}
	ag = r
	goto P
S:
	V = 0
	if l2 == V {
		C = V
		goto h
	}
	if s < 0 {
		C = V
		goto h
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aR <= s {
		C = 0
		goto h
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+s<<2)), 0, 4)))
	C = aT
h:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if aU == 524288 {
		goto T
	}
	aV = Fn4792(m, A, C)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
T:
	s = s + 1
	goto R
n:
	Fn4778(m, X)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	return aA
U:
	ab = 0
	if d == ab {
		R = ab
		goto i
	}
	if q < 0 {
		R = ab
		goto i
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bx <= q {
		R = 0
		goto i
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by+q<<2)), 0, 4)))
	R = bz
i:
	aA = R
	goto n
v:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aj = a5
	goto w
j:
	goto U
o:
	aq = ap
	goto A
x:
	if N == 256 {
		goto V
	}
	am = N
W:
	if O == 256 {
		goto X
	}
	an = O
Y:
	if an < am {
		goto Z
	}
	ao = 1
aa:
	ap = ao
	goto o
y:
	al = -1
	goto z
V:
	am = 65280
	goto W
X:
	an = 65280
	goto Y
Z:
	ao = -1
	goto aa
p:
	aw = av
	goto E
B:
	if P == 256 {
		goto ab
	}
	as = P
ac:
	if L == 256 {
		goto ad
	}
	at = L
ae:
	if at < as {
		goto af
	}
	au = 1
ag:
	av = au
	goto p
C:
	ar = -1
	goto D
ab:
	as = 65280
	goto ac
ad:
	at = 65280
	goto ae
af:
	au = -1
	goto ag
e:
	q = Fn4789(m, d, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if q < 0 {
		e = n
		f = o
		g = b
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	br = Fn218(m, l0, 65538, bq, 0, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		e = n
		f = o
		g = b
		goto b
	}
	if n&4 == 0 {
		goto j
	}
	if o&8 == 0 {
		goto j
	}
	bt = i(*B(p.Add(a, v(u(l0))+912)))
	if bt == 0 {
		goto j
	}
	if b != 0 {
		e = n
		f = o
		g = b
		goto b
	}
	aa = 0
	if d == aa {
		Q = aa
		goto k
	}
	if q < 0 {
		Q = aa
		goto k
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bu <= q {
		Q = 0
		goto k
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+q<<2)), 0, 4)))
	Q = bw
k:
	e = n
	f = o
	g = Q
	goto b
F:
	if az != 0 {
		e = l
		f = x
		g = b
		goto b
	}
	n = l
	o = x
	goto e
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var F, b, w, G, r, H, e, K, L, s, N, O, x, P, Q, y i
	var R, S, T, U, t, V, o, f, z, W, A, g, c, X, d, Y i
	var h, Z, k, aa, B, l, ab, q, ac, C, ad, ae, af, ag, D, ah i
	var n i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, E, as, at j
	F = m.G0
	b = F - 176
	m.G0 = b
	w = Fn2934(m, l0, 905979, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 2
	r = Fn2817(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = Fn2926(m, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2939(m, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	if e == s {
		n = s
		goto b
	}
	if u(l5) < 250 {
		goto d
	}
	if l10 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 530835, 59, 38432)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 20, 367, x, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Fn2927(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = s
b:
	m.G0 = b + 176
	return n
a:
	return 0
d:
	y = Fn2821(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < y {
		goto f
	}
	Fn2927(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l10 == 0 {
		n = 0
		goto b
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 530835, 68, 38432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 20, 786691, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = t
	goto b
f:
	o = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(o))+8)) = b + 28
	*I(p.Add(a, v(u(o))+4)) = 1
	*I(p.Add(a, u(o))) = 429435
	f = b + 8
	z = 0
	if r == z {
		A = z
		goto g
	}
	W = Fn9478(m, r)
	a = m.M
	A = W
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = A
	*I(p.Add(a, v(u(f))+8)) = r
	*I(p.Add(a, v(u(f))+4)) = 4
	*I(p.Add(a, u(f))) = 66308
	g = b + 8
	c = b + 24
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = X
	d = b + 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = ai
	aj = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = y
	*I(p.Add(a, v(u(g))+8)) = l3
	*I(p.Add(a, v(u(g))+4)) = 5
	*I(p.Add(a, u(g))) = 9372680
	Y = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = Y
	ak = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ak
	al = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = al
	h = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = 6
	*I(p.Add(a, v(u(h))+8)) = 9372684
	*I(p.Add(a, v(u(h))+4)) = 5
	*I(p.Add(a, u(h))) = 34574
	Z = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = Z
	am = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = am
	an = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 8))) = an
	k = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = -1
	*I(p.Add(a, v(u(k))+12)) = l5
	*I(p.Add(a, v(u(k))+8)) = l4
	*I(p.Add(a, v(u(k))+4)) = 5
	*I(p.Add(a, u(k))) = 311702
	aa = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 4))) = aa
	ao = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = ao
	ap = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = ap
	B = b + 132
	if l6 == 0 {
		q = B
		goto h
	}
	l = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = -1
	*I(p.Add(a, v(u(l))+12)) = l7
	*I(p.Add(a, v(u(l))+8)) = l6
	*I(p.Add(a, v(u(l))+4)) = 5
	*I(p.Add(a, u(l))) = 538467
	ab = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 4))) = ab
	aq = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 8))) = aq
	ar = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ar
	q = b + 152
h:
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = E
	ac = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4))) = ac
	as = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = as
	at = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = at
	C = Fn2931(m, e, l8, l9, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2927(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l10 == 0 {
		goto c
	}
	if 0 < C {
		goto c
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 530835, 94, 38432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 20, 786691, D, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	n = base.B2i32(0 < C)
	goto b
}
func Fn956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, c, X, Y, q, Z, r, s, b, aa, t, ab, w, e, x, ac i
	var ad, y, ae, af, f, ag, ah, ai, z, A, aj, ak, al, am, an, C i
	var ao, D, E, ap, aq, ar, as, at, F, au, av, aw, ax, ay, G, az i
	var aA, aB, aC, aD, H, J, aE, aF, aG, aH, aI, K, aJ, aK, L, g i
	var aL, N, aM, aN, h, j, aO, k, l, O, P, Q, R, S, T, n i
	var o, aP, aQ, aR, U, aS, aT, aU, aV, aW, aX, aY, V, d i
	W = m.G0
	c = W - 16
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4)))
	if X != 257 {
		goto i
	}
	Y = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = Y
j:
	d = 1
b:
	m.G0 = c + 16
	return d
c:
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = V
	d = V
	goto b
i:
	q = *I(p.Add(a, v(u(l0))+32))
	Z = *I(p.Add(a, v(u(l0))+596))
	r = *I(p.Add(a, v(u(l0))+176))
	s = r
	b = Z - r
k:
	if b == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(l0))+172))
	t = *I(p.Add(a, v(u(l0))+168))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = 16384
	if u(b) < u(w) {
		goto m
	}
	e = w
n:
	x = e + s + 4
	ac = Fn1493(m, t, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	y = aa - ab
	if u(y) <= u(x) {
		goto p
	}
o:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 531317, 1703, 30764)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 524295, f, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = f
	goto b
l:
	ap = *I(p.Add(a, v(u(l0))+168))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if ar != 20 {
		goto q
	}
	as = Fn944(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
q:
	F = l0 + 2312
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 1))))
	if ax&8 != 0 {
		G = 0
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 100, 4)))
	G = base.B2i32(ay == 2)
r:
	if G == 0 {
		goto s
	}
	az = *I(p.Add(a, v(u(l0))+168))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	aB = *I(p.Add(a, v(u(l0))+176))
	aC = Fn138(m, l0, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if H == 0 {
		goto d
	}
	J = 0
	aE = *I(p.Add(a, v(u(l0))+168))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aG = *I(p.Add(a, v(u(l0))+176))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[H].(func(*base.Module, i, i, i, i, i, i, i))(m, J, 2, J, aF, aG, q, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	aY = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aY
	goto j
p:
	ah = *I(p.Add(a, v(u(l0))+168))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	z = ai + y
	*I(p.Add(a, v(u(l0))+172)) = z
	A = 0
	aj = *I(p.Add(a, v(u(l0))+176))
	ak = *I(p.Add(a, v(u(l0))+12))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 72, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, A, z+aj, e, A, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 < am {
		goto t
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = C
	*I(p.Add(a, v(u(l0))+52)) = 3
	d = C
	goto b
m:
	e = b
	goto n
a:
	return 0
t:
	ao = *I(p.Add(a, v(u(l0))+176))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	E = ao + D
	*I(p.Add(a, v(u(l0))+176)) = E
	s = E
	b = b - D
	goto k
s:
	K = *I(p.Add(a, v(u(l0))+12))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 1))))
	if aK&8 != 0 {
		goto e
	}
	L = *I(p.Add(a, u(K)))
	if L < 772 {
		goto e
	}
	if L == 65536 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+600))
	if g == 4 {
		goto f
	}
	if g != 24 {
		N = g
		goto g
	}
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if U == 0 {
		goto d
	}
	aS = *I(p.Add(a, v(u(l0))+36))
	aT = *I(p.Add(a, v(u(l0))+168))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	aV = *I(p.Add(a, v(u(l0))+176))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[U].(func(*base.Module, i, i, i, i, i, i, i))(m, 0, aS, 22, aU, aV+4, q, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
g:
	if N == 2 {
		goto u
	}
	aM = *I(p.Add(a, v(u(l0))+176))
	aN = *I(p.Add(a, v(u(l0))+168))
	n = aM
	o = aN
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aQ = Fn138(m, l0, aP, n+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto c
	}
	goto f
e:
	aL = *I(p.Add(a, v(u(l0))+600))
	N = aL
	goto g
u:
	h = *I(p.Add(a, v(u(l0))+168))
	j = *I(p.Add(a, v(u(l0))+176))
	if u(j) < 38 {
		n = j
		o = h
		goto h
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = 9374768
	l = aO + 6
	O = 32
v:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if P != Q {
		goto w
	}
	R = 1
	S = O + -1
	if S != 0 {
		k = k + R
		l = l + R
		O = S
		goto v
	}
	T = 0
x:
	if T == 0 {
		goto f
	}
	n = j
	o = h
	goto h
w:
	T = P - Q
	goto x
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, z, c, k, d, o, A, C, D, n, E, F, q, G, H i
	var I, l, r, K, L, e, f, s, N, O, P, t, y, w, Q, R i
	var g, h, x, S, T, U i
	var af, V, ag, ah, ai, W, aj, ak, al, am, an, ao, ap, X, aq, ar j
	var as, at, au, av, aw, Y, ax, ay, az, aA, Z, aB, aC, aD, aa, aE j
	var aF, aG, aH, aI, aJ, aK, ab, aL, aM, aN, aO, ac, aP, aQ, aR, ad j
	var aS, aT, aU j
	ae = m.G0
	b = ae - 192
	m.G0 = b
	z = 64
	c = b + z
	k = l0 + z
	d = 0
	for {
		if d == 64 {
			break
		}
		af = *J(p.Add(a, base.MemoryEA(m, v(u(k+d)), 0, 8)))
		if d == 32 {
			V = 144115188075855868
		} else {
			V = 144115188075855870
		}
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = af + V - ag
		d = d + 8
		continue
		break
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	W = j(v(ai) >> 56)
	*J(p.Add(a, v(u(c))+32)) = ah + W
	o = 0
	for {
		if o == -56 {
			break
		}
		A = c + o
		C = A + 56
		aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(A+55)), 0, 1))))
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		*J(p.Add(a, u(C))) = aj + ak&72057594037927935
		o = o + -8
		continue
		break
	}
	al = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(c))) = al&72057594037927935 + W
	D = 64
	Fn2196(m, b+128, l1+D, b+D)
	a = m.M
	n = 0
	for {
		if n == 64 {
			break
		}
		E = 64
		F = l0 + n
		am = *J(p.Add(a, base.MemoryEA(m, v(u(F+E)), 0, 8)))
		an = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+E+n)), 0, 8))) = am + an
		n = n + 8
		continue
		break
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	X = j(v(ap) >> 56)
	*J(p.Add(a, v(u(b))+96)) = ao + X
	q = 0
	for {
		if q == -56 {
			break
		}
		G = b + 64 + q
		H = G + 56
		aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(G+55)), 0, 1))))
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
		*J(p.Add(a, u(H))) = aq + ar&72057594037927935
		q = q + -8
		continue
		break
	}
	as = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+64)) = as&72057594037927935 + X
	Fn2196(m, k, l1, b+64)
	a = m.M
	I = l0 + 192
	Fn2196(m, l0, l1+128, I)
	a = m.M
	l = 0
	for {
		if l == 64 {
			break
		}
		at = *J(p.Add(a, base.MemoryEA(m, v(u(l0+l+64)), 0, 8)))
		au = *J(p.Add(a, base.MemoryEA(m, v(u(b+128+l)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = at + au
		l = l + 8
		continue
		break
	}
	av = *J(p.Add(a, v(u(b))+32))
	aw = *J(p.Add(a, v(u(b))+56))
	Y = j(v(aw) >> 56)
	*J(p.Add(a, v(u(b))+32)) = av + Y
	r = 0
	for {
		if r == -56 {
			break
		}
		K = b + r
		L = K + 56
		ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(K+55)), 0, 1))))
		ay = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
		*J(p.Add(a, u(L))) = ax + ay&72057594037927935
		r = r + -8
		continue
		break
	}
	az = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = az&72057594037927935 + Y
	e = b + 64
	f = 0
	for {
		if f == 64 {
			break
		}
		aA = *J(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 8)))
		if f == 32 {
			Z = 144115188075855868
		} else {
			Z = 144115188075855870
		}
		aB = *J(p.Add(a, base.MemoryEA(m, v(u(b+128+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8))) = aA + Z - aB
		f = f + 8
		continue
		break
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	aa = j(v(aD) >> 56)
	*J(p.Add(a, v(u(e))+32)) = aC + aa
	s = 0
	for {
		if s == -56 {
			break
		}
		N = e + s
		O = N + 56
		aE = j(*B(p.Add(a, base.MemoryEA(m, v(u(N+55)), 0, 1))))
		aF = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
		*J(p.Add(a, u(O))) = aE + aF&72057594037927935
		s = s + -8
		continue
		break
	}
	aG = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(e))) = aG&72057594037927935 + aa
	P = l0 + 128
	t = 0
	for {
		if t == 64 {
			break
		}
		y = l0 + t
		aH = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(y+128)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(y+64)), 0, 8))) = aH + aI
		t = t + 8
		continue
		break
	}
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	ab = j(v(aK) >> 56)
	*J(p.Add(a, v(u(l0))+96)) = aJ + ab
	w = 0
	for {
		if w == -56 {
			break
		}
		Q = l0 + w
		R = Q + 120
		aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(Q+119)), 0, 1))))
		aM = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
		*J(p.Add(a, u(R))) = aL + aM&72057594037927935
		w = w + -8
		continue
		break
	}
	aN = *J(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, v(u(l0))+64)) = aN&72057594037927935 + ab
	g = b + 128
	h = 0
	for {
		if h == 64 {
			break
		}
		aO = *J(p.Add(a, base.MemoryEA(m, v(u(P+h)), 0, 8)))
		if h == 32 {
			ac = 144115188075855868
		} else {
			ac = 144115188075855870
		}
		aP = *J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 8))) = aO + ac - aP
		h = h + 8
		continue
		break
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	ad = j(v(aR) >> 56)
	*J(p.Add(a, v(u(g))+32)) = aQ + ad
	x = 0
	for {
		if x == -56 {
			break
		}
		S = g + x
		T = S + 56
		aS = j(*B(p.Add(a, base.MemoryEA(m, v(u(S+55)), 0, 1))))
		aT = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
		*J(p.Add(a, u(T))) = aS + aT&72057594037927935
		x = x + -8
		continue
		break
	}
	aU = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(g))) = aU&72057594037927935 + ad
	U = b + 128
	Fn2196(m, P, U, k)
	a = m.M
	Fn2196(m, l0, k, b+64)
	a = m.M
	Fn2196(m, k, U, b)
	a = m.M
	if l2 != 0 {
	} else {
		Fn2196(m, I, b+64, b)
		a = m.M
	}
	m.G0 = b + 192
	return
}
func Fn2263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, h, k, r, N, O, P, s, Q, t, R, S, w, T, f, x i
	var y, l, U, V, n, W, c, z, A, C, e, X, Y, Z, o, aa i
	var d, ab, D, E, q, ac, ad, ae, af, ag, ah, ai, aj, ak, al, F i
	var G, j, am, an, H, J, ao, ap, K, aq, ar, g i
	L = m.G0
	h = L - 16
	m.G0 = h
	if l4 == 2 {
		c = l3
		goto e
	}
	if l0 == 0 {
		f = l3
		goto d
	}
	k = h + 12
	if k == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = -1
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if O == -1 {
		goto m
	}
	t = 167
n:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 530096, t, 249121)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 16, 102, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = h + 16
	return g
e:
	if c == 1087 {
		goto o
	}
	if c != 1034 {
		goto p
	}
o:
	if c == 1034 {
		goto q
	}
	z = 2
r:
	C = z
s:
	e = Fn2254(m, l5, C, 1, l6)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 530096, 186, 249121)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 16, 524304, o, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = o
	goto b
d:
	if l1 == 0 {
		goto g
	}
	if f == 0 {
		goto g
	}
	x = 32
	if f == 1034 {
		l = x
		goto h
	}
	if f == 1087 {
		l = x
		goto h
	}
	if f == 1035 {
		goto u
	}
	y = 57
v:
	l = y
h:
	if l2 == l {
		c = f
		goto e
	}
g:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 530096, 179, 249121)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 16, 102, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = n
	goto b
f:
	goto l
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = N
	goto f
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = Fn4149(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l3 != 0 {
		goto w
	}
	f = s
	goto d
a:
	return 0
w:
	if l3 == s {
		f = l3
		goto d
	}
	t = 173
	goto n
u:
	y = 56
	goto v
p:
	if c == 1035 {
		goto x
	}
	A = 3
y:
	C = A
	goto s
q:
	z = 0
	goto r
x:
	A = 1
	goto y
t:
	if l4 != 0 {
		goto z
	}
	if l2 == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e+9, l1, l2)
	g = e
	goto b
z:
	d = Fn2258(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d != 0 {
		goto A
	}
	H = 524304
	J = 196
B:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 530096, J, 249121)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 16, H, K, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
C:
	Fn2255(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = 0
	goto b
A:
	if l4 != 2 {
		goto D
	}
	if c == 0 {
		goto c
	}
	D = 32
	if c == 1034 {
		q = D
		goto i
	}
	if c == 1087 {
		q = D
		goto i
	}
	if c == 1035 {
		goto E
	}
	E = 57
F:
	q = E
i:
	ac = Fn4478(m, l5, d, q, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 1 {
		goto C
	}
	if c != 1034 {
		goto G
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	af = ae & 248
	*B(p.Add(a, u(d))) = b(af)
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	ah = ag&63 | 64
	*B(p.Add(a, v(u(d))+31)) = b(ah)
c:
	am = Fn2260(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		g = e
		goto b
	}
	H = 166
	J = 216
	goto B
D:
	F = 32
	if c == 1034 {
		j = F
		goto j
	}
	if c == 1087 {
		j = F
		goto j
	}
	if c == 1035 {
		goto H
	}
	G = 57
I:
	j = G
j:
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l1, j)
	goto c
E:
	E = 56
	goto F
G:
	if c != 1035 {
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aj = ai & 252
	*B(p.Add(a, u(d))) = b(aj)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	al = ak | 128
	*B(p.Add(a, v(u(d))+55)) = b(al)
	goto c
H:
	G = 56
	goto I
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, G, H, g, K, L, N, y, O, h, P, z, Q, R, k i
	var S, T, U, f, A, l, n, V, o, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, s, t, w, x, ag, ah, C, ai, e, aj, ak, al, q i
	var am, r, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, D i
	var aA, E, c i
	var aB, F j
	d = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4)))
	if G == 0 {
		c = d
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 708, 4)))
	if H < 0 {
		goto h
	}
	g = *I(p.Add(a, v(u(l0))+100))
	if l1 != l2 {
		c = d
		goto b
	}
	if u(l3) < 24 {
		c = d
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+8))
	if K == 0 {
		goto e
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 712, 8)))
	F = aB + 1
	*J(p.Add(a, v(u(g))+712)) = F
	if F != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 523884, 2899, 232507)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 6, 183, y, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = -1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 708, 4))) = -1
	*I(p.Add(a, v(u(g))+252)) = 0
	return e
b:
	return c
h:
	aj = *I(p.Add(a, v(u(b))+252))
	if aj == 0 {
		c = d
		goto b
	}
	if l2 == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	ak = Fn4085(m, b+256, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto d
	}
	c = d
	goto b
e:
	h = -1
	P = *I(p.Add(a, v(u(l0))+8))
	if P != 0 {
		goto k
	}
	z = 24
l:
	Q = Fn2721(m, l0, z, 8, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 1 {
		e = h
		goto c
	}
	k = g + 256
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 708, 4)))
	T = Fn4085(m, k, l0+48, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = h
		goto c
	}
	f = l3 + -24
	A = 8
	l = l1 + A
	n = l2 + A
	V = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 720, 4)))
	if V == 0 {
		goto m
	}
	if o == 0 {
		goto n
	}
	W = Fn4088(m, k, n, l, f, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto f
	}
	e = h
	goto c
a:
	return 0
k:
	z = 19
	goto l
m:
	if o == 0 {
		goto o
	}
	ab = Fn4089(m, k, n, l, f, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto g
	}
	e = h
	goto c
f:
	Fn4091(m, k, l+f, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = l3
	goto c
n:
	Y = Fn4086(m, k, n, l, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = h
		goto c
	}
	goto f
g:
	Fn4091(m, k, l0+48, 16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = l0 + 48
	t = n + f
	w = 16
	x = 0
p:
	if w == 0 {
		goto q
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	C = 1
	s = s + C
	t = t + C
	w = w + -1
	x = ag ^ ah | x
	goto p
o:
	ad = Fn4087(m, k, n, l, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		e = h
		goto c
	}
	goto g
r:
	Fn3737(m, l, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = h
	goto c
q:
	if x&255 != 0 {
		goto r
	}
	e = f
	goto c
i:
	av = *I(p.Add(a, v(u(l0))+8))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(b))+696))
	if aw < 0 {
		c = d
		goto b
	}
	ax = *I(p.Add(a, v(u(b))+696))
	ay = Fn4090(m, b+256, l0+48, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		c = d
		goto b
	}
	D = 0
	*I(p.Add(a, v(u(b))+252)) = D
	return D
d:
	return l3
j:
	q = b + 256
	am = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4)))
	if am == 0 {
		goto t
	}
	if r == 0 {
		goto u
	}
	an = Fn4088(m, q, l2, l1, l3, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto d
	}
	c = d
	goto b
t:
	if r == 0 {
		goto v
	}
	ar = Fn4089(m, q, l2, l1, l3, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto d
	}
	c = d
	goto b
u:
	ap = Fn4086(m, q, l2, l1, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto d
	}
	c = d
	goto b
v:
	at = Fn4087(m, q, l2, l1, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = d
		goto b
	}
	goto d
s:
	Fn4091(m, b+256, l0+48, 16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(b))+252)) = E
	*I(p.Add(a, v(u(b))+696)) = 16
	c = E
	goto b
}
func Fn8796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, A, C, g, D, E, F, G, h, k, ay, K, L, N, O, az i
	var d, aA, aB, aC, aD, aE, aF, aG, aH, P, l, Q, R, S, T, n i
	var o, aI, U, V, W, X, aJ, aK, aL, Y, q, Z, aa, ab, ac, r i
	var s, aM, ad, ae, af, ag, aN, aO, c, aP, ah, ai, aj, ak, al, am i
	var t, w, aQ, aR, an, ao, ap, aq, e, ar, as, at, au, x, y, aS i
	var aT, av, aw, f, aU, aV i
	var z j
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	A = 1
	*I(p.Add(a, v(u(l1))+20)) = ax + A
	C = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	D = g + A
	E = *I(p.Add(a, v(u(l1))+8))
	if u(D) <= u(E) {
		L = C
		N = g
		O = D
		goto e
	}
	F = E << 1
	G = g + 993
	if u(G) < u(F) {
		goto f
	}
	h = G
g:
	*I(p.Add(a, v(u(l1))+8)) = h
	k = Fn9061(m, C, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l1))+4))
	L = k
	N = K
	O = K + 1
e:
	*I(p.Add(a, v(u(l1))+4)) = O
	az = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 1))) = b(az)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	m.T0[aB].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if aD&192 == 64 {
		goto h
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 20, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	aH = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aH + -1
	P = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	Q = l + 1
	R = *I(p.Add(a, v(u(l1))+8))
	if u(Q) <= u(R) {
		V = P
		W = l
		X = Q
		goto i
	}
	S = R << 1
	T = l + 993
	if u(T) < u(S) {
		goto j
	}
	n = T
k:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, P, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l1))+4))
	V = o
	W = U
	X = U + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = X
	aJ = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(V+W)), 0, 1))) = b(aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if aL != 110 {
		goto l
	}
	Y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	Z = q + 1
	aa = *I(p.Add(a, v(u(l1))+8))
	if u(Z) <= u(aa) {
		ae = Y
		af = q
		ag = Z
		goto m
	}
	ab = aa << 1
	ac = q + 993
	if u(ac) < u(ab) {
		goto n
	}
	r = ac
o:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, Y, r)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l1))+4))
	ae = s
	af = ad
	ag = ad + 1
m:
	*I(p.Add(a, v(u(l1))+4)) = ag
	aN = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 1))) = b(aN)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = aO + -1
	if c == 0 {
		goto d
	}
	aP = *I(p.Add(a, v(u(l0))+12))
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, v(u(l1))+4))
	aj = ai + c
	ak = *I(p.Add(a, v(u(l1))+8))
	if u(aj) <= u(ak) {
		an = ah
		ao = ai
		goto p
	}
	al = ak << 1
	am = aj + 992
	if u(am) < u(al) {
		goto q
	}
	t = am
r:
	*I(p.Add(a, v(u(l1))+8)) = t
	w = Fn9061(m, ah, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = w
	if w == 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l1))+4))
	an = w
	ao = aR
p:
	if c == 0 {
		f = c
		goto c
	}
	base.MemoryCopy(m, an+ao, aP+1, c)
	f = c
c:
	aU = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aU + f
d:
	return
b:
	Fn9185(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = F
	goto g
a:
	return
j:
	n = S
	goto k
l:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if v(z) < 4294967296 {
		goto d
	}
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_wrap_i64(j(v(z) >> 32))
	ar = aq + e
	as = *I(p.Add(a, v(u(l1))+8))
	if u(ar) <= u(as) {
		av = ap
		aw = aq
		goto s
	}
	at = as << 1
	au = ar + 992
	if u(au) < u(at) {
		goto t
	}
	x = au
u:
	*I(p.Add(a, v(u(l1))+8)) = x
	y = Fn9061(m, ap, x)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = y
	if y == 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(l1))+4))
	av = y
	aw = aT
s:
	if e == 0 {
		f = e
		goto c
	}
	base.MemoryCopy(m, av+aw, base.I32_wrap_i64(z), e)
	f = e
	goto c
n:
	r = ab
	goto o
q:
	t = al
	goto r
t:
	x = at
	goto u
}
func Fn8807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, f, z, A, C, D, g, j, aj, E, F, G, J, ak, d, al i
	var am, an, ao, ap, aq, ar, K, l, L, N, O, n, o, as, at, P i
	var Q, R, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, aE, S, q i
	var T, U, V, W, r, s, aF, X, Y, Z, aa, aG, ab, aH, ac, t i
	var ad, ae, af, w, x, aI, aJ, ag, ah, ai, aK, aL, aM, aN, aO, c i
	var aP, aQ, aR, aS, aT, aU, aV, aW i
	_, _ = au, aK
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = f + 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(z) <= u(A) {
		F = y
		G = f
		J = z
		goto c
	}
	C = A << 1
	D = f + 993
	if u(D) < u(C) {
		goto d
	}
	g = D
e:
	*I(p.Add(a, v(u(l1))+8)) = g
	j = Fn9061(m, y, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	F = j
	G = E
	J = E + 1
c:
	*I(p.Add(a, v(u(l1))+4)) = J
	ak = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(ak)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	m.T0[am].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if ao&192 == 64 {
		goto f
	}
	ap = *I(p.Add(a, u(d)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	m.T0[aq].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	K = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	L = *I(p.Add(a, v(u(l1))+8))
	if u(l+5) <= u(L) {
		P = K
		Q = l
		goto g
	}
	N = L << 1
	O = l + 997
	if u(O) < u(N) {
		goto h
	}
	n = O
i:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, K, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l1))+4))
	P = o
	Q = at
g:
	R = P + Q
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 1553365, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = av
	aw = i(*B(p.Add(a, base.MemoryEA(m, 0, 1553369, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+4)), 0, 1))) = b(aw)
	ax = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ax + 5
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	m.T0[az].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 2))))
	if aB&192 == 64 {
		goto j
	}
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
j:
	S = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	T = q + 1
	U = *I(p.Add(a, v(u(l1))+8))
	if u(T) <= u(U) {
		Y = S
		Z = q
		aa = T
		goto k
	}
	V = U << 1
	W = q + 993
	if u(W) < u(V) {
		goto l
	}
	r = W
m:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, S, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l1))+4))
	Y = s
	Z = X
	aa = X + 1
k:
	*I(p.Add(a, v(u(l1))+4)) = aa
	aG = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+Z)), 0, 1))) = b(aG)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 1))))
	if u((aH+-81)&255) < 2 {
		c = ab
		goto n
	}
	ac = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, v(u(l1))+4))
	ad = *I(p.Add(a, v(u(l1))+8))
	if u(t+3) <= u(ad) {
		ag = ac
		ah = t
		goto o
	}
	ae = ad << 1
	af = t + 995
	if u(af) < u(ae) {
		goto p
	}
	w = af
q:
	*I(p.Add(a, v(u(l1))+8)) = w
	x = Fn9061(m, ac, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = x
	if x == 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(l1))+4))
	ag = x
	ah = aJ
o:
	ai = ag + ah
	aK = 0
	aL = i(*H(p.Add(a, k[0])))
	*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))) = h(aL)
	aM = i(*B(p.Add(a, k[1])))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+2)), 0, 1))) = b(aM)
	aN = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aN + 3
	aO = *I(p.Add(a, v(u(l0))+16))
	c = aO
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4)))
	m.T0[aQ].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if aS&192 == 64 {
		goto r
	}
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	m.T0[aU].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	return
b:
	Fn9185(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = C
	goto e
a:
	return
h:
	n = N
	goto i
l:
	r = V
	goto m
p:
	w = ae
	goto q
}
func Fn9673(m *base.Module) {
	a := m.M
	var Y, b, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var d, C, D, am, an, h, ao, E, F, ap, e, G, aq, ar, K, l i
	var as, c, at, au, n, L, av, o, N, aw, q, r, ax, s, O, f i
	var P, t, Q, w, ay, x, y, az, z, A, aA, R, S, T, U, V i
	var W, X, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ i
	var aR j
	_, _, _, _, _, _, _, _ = ab, ae, ah, aj, aE, aH, aJ, aO
	Y = m.G0
	b = Y - 48
	m.G0 = b
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704440, 1))))
	if Z != 0 {
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704441, 1))))
	if aa&1 != 0 {
		goto b
	}
	ab = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17818936, 4)))
	ac = *I(p.Add(a, k[2]))
	if g == ac {
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ad != 0 {
		goto g
	}
	ae = Fn52070(m, 17703088, 17708608, 17820240, 207825, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	aj = 0
	*I(p.Add(a, k[3])) = 17703088
	ak = i(*B(p.Add(a, k[4])))
	if ak != 1 {
		goto c
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	C = Fn9120(m, 1, d+8)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	D = 59
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if am != 2 {
		h = D
		goto d
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if an&36 != 0 {
		h = D
		goto d
	}
	E = 1
i:
	m.G0 = d + 32
	if E == 0 {
		goto c
	}
	F = 0
	ap = m.G0
	e = ap - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = F
	G = Fn9148(m, 1, e+12)
	a = m.M
	if G == F {
		goto j
	}
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = G
	K = -1
k:
	m.G0 = e + 16
	l = Fn9358(m, K, 544487)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, k[5])) = l
	if l != 0 {
		goto l
	}
	c = Fn9626(m, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	L = Fn64572(m, au, 65536, n, n)
	a = m.M
	if L == n {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 1
m:
	av = *I(p.Add(a, u(c)))
	o = 0
	N = Fn64572(m, av, 2, o, o)
	a = m.M
	if N == o {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 10942
n:
	aw = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, aw, 512, q, q)
	a = m.M
	if r == q {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 6
	*I(p.Add(a, u(r))) = 224781
o:
	ax = *I(p.Add(a, u(c)))
	s = 0
	O = Fn64572(m, ax, 128, s, s)
	a = m.M
	if O == s {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 7466
p:
	f = 26
q:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 1))))
	if P == 47 {
		goto e
	}
	if P == 92 {
		goto e
	}
	t = -1
	Q = f + t
	if Q != t {
		f = Q
		goto q
	}
	w = t
r:
	ay = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ay, 64, x, x)
	a = m.M
	if y == x {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 25 - w
	*I(p.Add(a, u(y))) = w + 517038
s:
	az = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, az, 256, z, z)
	a = m.M
	if A == z {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 15
	*I(p.Add(a, u(A))) = 342351
t:
	aA = m.G4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	S = *I(p.Add(a, k[7]))
	if S != 0 {
		U = S
		goto u
	}
	T = 17643464
	*I(p.Add(a, k[7])) = T
	U = T
u:
	V = R >> 31
	W = R ^ V - V
	if 79 < u(W) {
		goto v
	}
	X = W
w:
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(X<<1)), 9714976, 2))))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	aD = Fn9264(m, aB+9713392, aC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = aD
	*I(p.Add(a, u(b))) = 57529
	aE = Fn9627(m, c, 10942, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto x
	}
	aO = Fn9629(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn9634(m, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 48
	return
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 17818936, 4))) = 207805
	goto f
g:
	ag = *I(p.Add(a, k[8]))
	ah = Fn52070(m, 17703088, g, ag, 207825, 4)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto h
	}
a:
	return
c:
	aL = Fn16062(m, 17703088, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto f
	}
	Fn9634(m, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+28)), 0, 4))) = h
	E = 0
	goto i
j:
	ar = *I(p.Add(a, v(u(e))+12))
	K = ar
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 17703088
	aJ = Fn9386(m, l, 1561698, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
e:
	w = f
	goto r
x:
	aG = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = Fn9629(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
v:
	X = 0
	goto w
}
func Fn10574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, q, b, r, s, l, t, c, w, x, n, y, d, z, A, o i
	var C, e, D, E, F, G i
	var f, H, I, S, T, U, V, g, K, L, W, X, Y, Z, h, N j
	var O, aa, ab, ac, ad, k, P, Q, ae, af, ag, ah j
	R = m.G0
	q = R - 64
	m.G0 = q
	Fn10573(m, l0, l1, l2, l3)
	a = m.M
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	if b == r {
		goto j
	}
	if b == 0 {
		goto k
	}
	if f < 0 {
		goto a
	}
k:
	H = *J(p.Add(a, u(l3)))
	if r == 0 {
		goto f
	}
	if -1 < H {
		goto f
	}
	if b == 0 {
		goto c
	}
a:
	m.G0 = q + 64
	return
c:
	S = *J(p.Add(a, u(l3)))
	T = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(l3))) = T
	s = 8
	l = l3 + s
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	t = l4 + s
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(l))) = V
	*J(p.Add(a, u(l4))) = S
	*J(p.Add(a, u(t))) = U
	g = *J(p.Add(a, u(l3)))
	c = i(*B(p.Add(a, u(l))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if c == w {
		goto l
	}
	if c == 0 {
		goto m
	}
	if g < 0 {
		goto a
	}
m:
	K = *J(p.Add(a, u(l2)))
	if w == 0 {
		goto g
	}
	if -1 < K {
		goto g
	}
	if c == 0 {
		goto d
	}
	goto a
j:
	I = *J(p.Add(a, u(l3)))
	if b == 0 {
		goto n
	}
	if v(f) < v(I) {
		goto c
	}
	goto a
f:
	if f < H {
		goto c
	}
	goto a
n:
	if I <= f {
		goto a
	}
	goto c
d:
	W = *J(p.Add(a, u(l2)))
	X = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = X
	x = 8
	n = l2 + x
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	y = l3 + x
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(n))) = Z
	*J(p.Add(a, u(l3))) = W
	*J(p.Add(a, u(y))) = Y
	h = *J(p.Add(a, u(l2)))
	d = i(*B(p.Add(a, u(n))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if d == z {
		goto o
	}
	if d == 0 {
		goto p
	}
	if h < 0 {
		goto a
	}
p:
	N = *J(p.Add(a, u(l1)))
	if z == 0 {
		goto h
	}
	if -1 < N {
		goto h
	}
	if d == 0 {
		goto e
	}
	goto a
l:
	L = *J(p.Add(a, u(l2)))
	if c == 0 {
		goto q
	}
	if v(g) < v(L) {
		goto d
	}
	goto a
g:
	if g < K {
		goto d
	}
	goto a
q:
	if L <= g {
		goto a
	}
	goto d
e:
	aa = *J(p.Add(a, u(l1)))
	ab = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = ab
	A = 8
	o = l1 + A
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	C = l2 + A
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(o))) = ad
	*J(p.Add(a, u(l2))) = aa
	*J(p.Add(a, u(C))) = ac
	k = *J(p.Add(a, u(l1)))
	e = i(*B(p.Add(a, u(o))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e == D {
		goto r
	}
	if e == 0 {
		goto s
	}
	if k < 0 {
		goto a
	}
s:
	P = *J(p.Add(a, u(l0)))
	if D == 0 {
		goto i
	}
	if -1 < P {
		goto i
	}
	if e == 0 {
		goto b
	}
	goto a
o:
	O = *J(p.Add(a, u(l1)))
	if d == 0 {
		goto t
	}
	if v(h) < v(O) {
		goto e
	}
	goto a
h:
	if h < N {
		goto e
	}
	goto a
t:
	if O <= h {
		goto a
	}
	goto e
b:
	ae = *J(p.Add(a, u(l0)))
	af = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = af
	E = 8
	F = l0 + E
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	G = l1 + E
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(F))) = ah
	*J(p.Add(a, u(l1))) = ae
	*J(p.Add(a, u(G))) = ag
	goto a
r:
	Q = *J(p.Add(a, u(l0)))
	if e == 0 {
		goto u
	}
	if v(k) < v(Q) {
		goto b
	}
	goto a
i:
	if k < P {
		goto b
	}
	goto a
u:
	if Q <= k {
		goto a
	}
	goto b
	goto b
}
func Fn11636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, w, O, P, n, o, q, x, y, z, Q, R, A i
	var e, S, C, f, T, D, E, F, c, U, V, W, X, Y, G, h i
	var Z, H, aa, ab, ac, ad, ae, af, K, j, ag, ah, ai, aj, ak, L i
	var k, al, am, an, ao, N, ap, d, aq, ar, as, l i
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(g)
	r = 10
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if s == 9 {
		goto f
	}
	t = 12
g:
	if s < 5 {
		goto h
	}
	w = t
i:
	O = Fn12006(m, l0, l1, 0, g, g, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		l = g
		goto c
	}
	n = 1
	o = 8
	q = *I(p.Add(a, v(u(l0))+188))
	if q == o {
		goto j
	}
	x = 15
k:
	if q == 7 {
		goto l
	}
	y = x
m:
	if q < 7 {
		goto n
	}
	z = y
o:
	Q = Fn12006(m, l0, l1, n, 2, n, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		l = n
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	C = 6
	f = *I(p.Add(a, v(u(l0))+188))
	if f == 8 {
		c = C
		goto d
	}
	if f&-4 == 16 {
		c = C
		goto d
	}
	if f != 7 {
		c = 0
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 104, 1))))
	E = 6
	if u(D) < u(E) {
		goto p
	}
	F = E
q:
	c = F
d:
	switch S + -7 {
	case 0, 5:
		goto r
	default:
	case 3:
		goto s
	case 4:
		goto t
	}
	al = 31
	*B(p.Add(a, v(u(l0))+104)) = b(al)
	am = 254
	*B(p.Add(a, v(u(l0))+98)) = b(am)
	an = m.G1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+384)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = N
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 88, 4)))
	d = ap * 29
b:
	*I(p.Add(a, v(u(l0))+80)) = d
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if u(d) < u(aq) {
		l = 0
		goto c
	}
	ar = Fn28750(m, l0+196, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = ar
c:
	return l
f:
	t = r
	goto g
h:
	w = r
	goto i
a:
	return 0
j:
	x = o
	goto k
l:
	y = 246
	goto m
n:
	z = o
	goto o
p:
	F = D
	goto q
t:
	if 19 < u(f) {
		goto e
	}
	if i(1)<<(uint(f)%32)&1040864 == 0 {
		goto e
	}
	ab = *I(p.Add(a, u(e)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 212, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	af = 11
	*B(p.Add(a, v(u(l0))+98)) = b(af)
	K = ad & 255
	if u(K) < u(c) {
		goto u
	}
	j = K
v:
	*B(p.Add(a, v(u(l0))+104)) = b(j)
	d = j + base.B2i32(j != 0) + 10
	goto b
s:
	if f < 5 {
		goto w
	}
	if f != 9 {
		goto x
	}
w:
	Z = 0
	*B(p.Add(a, v(u(l0))+104)) = b(Z)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	H = 10
	*B(p.Add(a, v(u(l0))+98)) = b(H)
	d = H
	goto b
r:
	U = *I(p.Add(a, u(e)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 216, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	Y = 12
	*B(p.Add(a, v(u(l0))+98)) = b(Y)
	G = W & 255
	if u(G) < u(c) {
		goto y
	}
	h = G
z:
	*B(p.Add(a, v(u(l0))+104)) = b(h)
	d = h + base.B2i32(h != 0) + 19
	goto b
y:
	h = c
	goto z
x:
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	aa = 12
	*B(p.Add(a, v(u(l0))+98)) = b(aa)
	d = (c+19)&255 + base.B2i32(c != 0)
	goto b
e:
	ag = *I(p.Add(a, u(e)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 216, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	ak = 12
	*B(p.Add(a, v(u(l0))+98)) = b(ak)
	L = ai & 255
	if u(L) < u(c) {
		goto A
	}
	k = L
B:
	*B(p.Add(a, v(u(l0))+104)) = b(k)
	d = k + base.B2i32(k != 0) + 19
	goto b
u:
	j = c
	goto v
A:
	k = c
	goto B
}
func Fn12155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, W, X, f, Y, Z, aa, ab, ac, ad, t, ae, w, af, ag, ah i
	var ai, aj, ak, al, am, an, x, ao, y, ap, aq, ar, as, at, au, z i
	var av, aw, ax, ay, az, A, aA, aB, aC, aD, C, aE, aF, D, aG, l i
	var aH, aI, E, aJ, n, F, aK, aL, o, aM, aN, aO, g, aP, aQ, h i
	var q, aR, G, H, K, L, aS, N, aT, aU, r, d i
	var aV, O, aW, aX, e, P, Q, R, s, S, T, aY, c, aZ, V j
	k = 1
	W = Fn12006(m, l0, l1, 0, k, k, 246)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		d = k
		goto b
	}
	f = 1
	Y = Fn12006(m, l0, l1, f, 2, f, 8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = f
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	ab = *I(p.Add(a, v(u(l0))+116))
	ac = Fn12049(m, aa, ab, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = f
		goto b
	}
	t = 0
	ae = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 84, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	switch ah {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
		d = t
	case 4:
		goto i
	}
b:
	return d
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = r
	d = t
	goto b
g:
	aT = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aT)
	aU = 5
	*B(p.Add(a, v(u(l0))+98)) = b(aU)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	r = 1
	goto c
i:
	ao = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 188, 4)))
	aW = m.T0[aq].(func(*base.Module, i) j)(m, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aW != 0 {
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1022, 1))))
	if at&2 == 0 {
		goto j
	}
	au = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 196, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
j:
	az = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	aX = m.T0[aB].(func(*base.Module, i) j)(m, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 244, 4)))
	D = m.T0[aF].(func(*base.Module, i) i)(m, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D != 0 {
		goto k
	}
	e = aX
l:
	l = *I(p.Add(a, v(u(l0))+116))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 107, 1))))
	if aI != 1 {
		goto m
	}
	P = 30
	if v(e) < v(P) {
		goto n
	}
	Q = P
o:
	n = l
	c = Q
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 208, 4)))
	o = m.T0[aL].(func(*base.Module, i) i)(m, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l0))+116))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 104, 1))))
	if 0 < c {
		goto p
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	h = 0
	q = o - g + (aP ^ 1)
f:
	*B(p.Add(a, v(u(l0))+104)) = b(h)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	aR = 246
	*B(p.Add(a, v(u(l0))+98)) = b(aR)
	G = 255
	H = q & G
	K = 1
	if u(K) < u(H) {
		goto q
	}
	L = K
r:
	aS = i(*B(p.Add(a, v(u(l0))+107)))
	aZ = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	V = base.I64_extend_i32_u(base.B2i32(h&G != 0)+L+(aS^1)) * aZ
	if base.I32_wrap_i64(j(v(V)>>32)) != 0 {
		goto s
	}
	N = base.I32_wrap_i64(V)
t:
	*I(p.Add(a, v(u(l0))+80)) = N
	r = 4
	goto c
h:
	aj = 0
	*B(p.Add(a, v(u(l0))+104)) = b(aj)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	ak = 8
	*B(p.Add(a, v(u(l0))+98)) = b(ak)
	al = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(an)
	aV = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	O = aV * 21
	if base.I32_wrap_i64(j(v(O)>>32)) != 0 {
		goto u
	}
	x = base.I32_wrap_i64(O)
v:
	*I(p.Add(a, v(u(l0))+80)) = x
	r = 2
	goto c
u:
	x = -1
	goto v
d:
	E = *I(p.Add(a, v(u(l0))+116))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aY = j(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 104, 1))))
	n = E
	c = aY
	goto e
k:
	e = 0
	goto l
m:
	R = -30
	if R < e {
		goto w
	}
	s = R
x:
	S = 30
	if s < S {
		goto y
	}
	T = S
z:
	n = l
	c = T
	goto e
n:
	Q = e
	goto o
w:
	s = e
	goto x
y:
	T = s
	goto z
p:
	if v(base.I64_extend_i32_u(g)&255) <= v(c) {
		h = g
		q = o
		goto f
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	h = base.I32_wrap_i64(c)
	q = base.I32_wrap_i64(c+base.I64_extend_i32_u(o)) - g + (aQ ^ 1)
	goto f
q:
	L = H
	goto r
s:
	N = -1
	goto t
}
func Fn13027(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, C, e, D, E, F, G, H, K, L, N, O, P, k, l i
	var Q, R, d, S, n, T, U, V, W, X, Y, Z, aa, o, ab, q i
	var r, s, f, g, ac, t, ad, w, x, y, z i
	var ae, h, af j
	A = m.G0
	c = A - 128
	m.G0 = c
	C = m.G1
	e = C + 384
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1024, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1022, 1))))
	if F&2 != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 188, 4)))
	ae = m.T0[H].(func(*base.Module, i) j)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if ae != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 19 < u(k) {
		goto e
	}
	if i(1)<<(uint(k)%32)&949376 != 0 {
		goto a
	}
e:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(l)
	*I(p.Add(a, v(u(c))+80)) = l
	*I(p.Add(a, v(u(c))+76)) = 15060140
	h = 0
	*J(p.Add(a, v(u(c))+68)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = h
	*J(p.Add(a, u(c))) = h
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 144, 4)))
	d = m.T0[R].(func(*base.Module, i, i) i)(m, l0, c+68)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if d != 0 {
		goto f
	}
	f = e
	g = 1
d:
	ac = i(*B(p.Add(a, v(u(c))+84)))
	if ac != 1 {
		goto g
	}
	t = 0
	*I(p.Add(a, v(u(c))+80)) = t
	*B(p.Add(a, v(u(c))+84)) = b(t)
	ad = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, ad)
	a = m.M
g:
	if g == 0 {
		z = f
		goto h
	}
a:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	x = 6
	if u(w) < u(x) {
		goto i
	}
	y = x
j:
	z = y
h:
	m.G0 = c + 128
	return z
b:
	return 0
k:
	if W != 0 {
		f = n
		g = 1
		goto d
	}
	q = *I(p.Add(a, v(u(c))+4))
	r = 6
	if u(q) < u(r) {
		goto l
	}
	s = r
m:
	f = s
	g = 0
	goto d
c:
	Z = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))))
	if aa != 1 {
		goto n
	}
	o = 0
	*I(p.Add(a, v(u(c))+80)) = o
	*B(p.Add(a, v(u(c))+84)) = b(o)
	ab = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, ab)
	a = m.M
n:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
f:
	n = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+4))
	W = Fn27275(m, T, U, V, c+88, 5, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Fn27277(m, n, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto k
l:
	s = q
	goto m
i:
	y = w
	goto j
}
func Fn15242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, Z, c, F, r, aa, ab, G, ac, ad, ae, af, H, J, K, f i
	var d, e, L, s, N, t, ag, ah, O, ai, aj, ak, al, w, x, am i
	var P, an, y, ao, h, l, z, Q, R, T, U, ap, A, n, C, aq i
	var ar, g, as, o, at, q, au, V, av, W, aw, ax, X, ay, az, Y i
	var aA, aB, D, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL j
	_ = au
	E = 0
	Z = m.G0
	c = Z - 400
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	r = 1
	aa = Fn15060(m, l0, r, 9968156, E, E, r, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 564, 1))))
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(ad)
	*I(p.Add(a, v(u(c))+24)) = 1
	*I(p.Add(a, v(u(c))+20)) = l0
	ae = Fn15792(m, c+20, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto d
	}
	H = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	if J == H {
		D = H
		goto e
	}
	if ac != 0 {
		goto h
	}
	K = 1499037
i:
	f = J + 12
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		D = 0
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if L != 0 {
		goto j
	}
	s = 9359917
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if N != 0 {
		goto l
	}
	t = 9359917
m:
	if aa == 0 {
		goto n
	}
	ag = *I(p.Add(a, v(u(l0))+v(k[9])))
	ah = Fn9471(m, ag+100, t)
	a = m.M
	if ah != 0 {
		f = d
		goto a
	}
	O = *I(p.Add(a, k[10]))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, O, K, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		f = d
		goto a
	}
n:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if w == 0 {
		f = d
		goto a
	}
	x = w & -1025
	if x != 0 {
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if am != 0 {
		f = d
		goto a
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	P = 1498852
	*I(p.Add(a, v(u(c))+12)) = P
	*I(p.Add(a, v(u(c))+8)) = s
	*I(p.Add(a, v(u(c))+4)) = 1493821
	*I(p.Add(a, u(c))) = t
	an = m.G0
	y = an - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = c
	ao = *I(p.Add(a, v(u(y))+12))
	h = c + 32
	l = P
	z = ao
f:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Q)
	if Q == 0 {
		goto p
	}
	R = 1
	h = h + R
	l = l + R
	goto f
c:
	return 0
g:
	m.G0 = c + 400
	return D
b:
	aG = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aH != 1 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 9969724
	aI = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, aI+776, c+396)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto c
e:
	aC = i(*B(p.Add(a, v(u(c))+28)))
	if aC != 1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 9969724
	aD = *I(p.Add(a, v(u(c))+20))
	Fn15035(m, aD+776, c+396)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto s
	}
	goto g
d:
	D = 1
	goto e
h:
	K = G + 564
	goto i
j:
	s = L
	goto k
l:
	t = N
	goto m
t:
	if w&1024 != 0 {
		goto u
	}
	A = 838778
v:
	if x == 0 {
		goto w
	}
	n = 1
	C = 0
x:
	if 140524607 < u(n) {
		f = d
		goto a
	}
	if n&x == 0 {
		goto y
	}
	aq = *I(p.Add(a, v(u(e))+24))
	ar = *I(p.Add(a, v(u(e))+32))
	g = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	o = as + C*12
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	au = base.B2i32(q < g)
	if q < g {
		goto z
	}
	V = o
A:
	av = *I(p.Add(a, v(u(o))+4))
	if q < g {
		goto B
	}
	W = q
C:
	aw = Fn15240(m, l0, F, c+32, aq, ar, g, g, V, W, A)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto d
	}
y:
	X = 1
	n = n << (uint(X) % 32)
	C = C + X
	goto x
D:
	ap = 0
	*B(p.Add(a, u(h))) = b(ap)
	goto t
p:
	T = z + 4
	*I(p.Add(a, v(u(y))+12)) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if U != 0 {
		l = U
		z = T
		goto f
	}
	goto D
u:
	A = 801962
	goto v
w:
	ay = *I(p.Add(a, v(u(e))+24))
	az = *I(p.Add(a, v(u(e))+32))
	Y = 0
	aA = Fn15240(m, l0, F, c+32, ay, az, Y, Y, 945989, 5, A)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		f = d
		goto a
	}
	goto d
z:
	V = at
	goto A
B:
	W = av
	goto C
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, Y, aM, b, aN, Z, aO, c, aP, aa, aQ, d, aR, e, E, F i
	var G, H, ab, ac, ad, ae, af, f, ag, ah, g, aS, ai, aT, aU, aV i
	var aW, h, aX, aj, aY, k, aZ, ak, a0, l, a1, n, K, L, N, O i
	var al, am, an, ao, ap, o, aq, ar, a2, a3, a4, a5, a6, q, a7, as i
	var a8, r, a9, at, ba, s, bb, t, P, Q, R, T, au, av, aw, ax i
	var ay, w, az, aA, x, bc, aB, bd, be, bf, bg, y, bh, aC, bi, z i
	var bj, aD, bk, A, bl, C, U, V, W, X, aE, aF, aG, aH, aI, D i
	var aJ, aK, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx j
	_, _, _, _, _, _, _, _ = aN, aP, aX, aZ, a7, a9, bh, bj
	aL = m.G0
	Y = aL - 64
	m.G0 = Y
	Fn15309(m, l0, l1, l2, l3)
	a = m.M
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	aN = base.B2i32(b < 0)
	if b < 0 {
		goto f
	}
	Z = l4
g:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	aP = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	aa = l3
i:
	aQ = *I(p.Add(a, v(u(l3))+4))
	if c < 0 {
		goto j
	}
	d = c
k:
	aR = *I(p.Add(a, v(u(l4))+4))
	if b < 0 {
		goto l
	}
	e = b
m:
	if u(d) < u(e) {
		goto n
	}
	E = e
o:
	F = 0
	if E == F {
		f = F
		goto b
	}
	G = Z
	H = aa
	ab = E
p:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ac != ad {
		goto q
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		G = G + ae
		H = H + ae
		ab = af
		goto p
	}
	f = F
b:
	if f != 0 {
		goto r
	}
	ag = base.B2i32(u(e) <= u(d))
s:
	if ag != 1 {
		goto a
	}
	bq = *J(p.Add(a, u(l3)))
	br = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(l3))) = br
	ah = 8
	g = l3 + ah
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = l4 + ah
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(g))) = aT
	*J(p.Add(a, u(l4))) = bq
	*I(p.Add(a, u(ai))) = aS
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(l3))+12)) = aV
	*I(p.Add(a, v(u(l4))+12)) = aU
	aW = *I(p.Add(a, u(l3)))
	h = i(*S(p.Add(a, v(u(l3))+11)))
	aX = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	aj = l3
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aZ = base.B2i32(k < 0)
	if k < 0 {
		goto v
	}
	ak = l2
w:
	a0 = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto x
	}
	l = k
y:
	a1 = *I(p.Add(a, v(u(l3))+4))
	if h < 0 {
		goto z
	}
	n = h
A:
	if u(l) < u(n) {
		goto B
	}
	K = n
C:
	L = 0
	if K == L {
		o = L
		goto c
	}
	N = aj
	O = ak
	al = K
D:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if am != an {
		goto E
	}
	ao = 1
	ap = al + -1
	if ap != 0 {
		N = N + ao
		O = O + ao
		al = ap
		goto D
	}
	o = L
c:
	if o != 0 {
		goto F
	}
	aq = base.B2i32(u(n) <= u(l))
G:
	if aq != 1 {
		goto a
	}
	bs = *J(p.Add(a, u(l2)))
	bt = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = bt
	ar = l2 + 8
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	a3 = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(ar))) = a3
	*J(p.Add(a, u(l3))) = bs
	*I(p.Add(a, u(g))) = a2
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	a5 = *I(p.Add(a, v(u(l3))+12))
	*I(p.Add(a, v(u(l2))+12)) = a5
	*I(p.Add(a, v(u(l3))+12)) = a4
	a6 = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	a7 = base.B2i32(q < 0)
	if q < 0 {
		goto H
	}
	as = l2
I:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	a9 = base.B2i32(r < 0)
	if r < 0 {
		goto J
	}
	at = l1
K:
	ba = *I(p.Add(a, v(u(l1))+4))
	if r < 0 {
		goto L
	}
	s = r
M:
	bb = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto N
	}
	t = q
O:
	if u(s) < u(t) {
		goto P
	}
	P = t
Q:
	Q = 0
	if P == Q {
		w = Q
		goto d
	}
	R = as
	T = at
	au = P
R:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if av != aw {
		goto S
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		R = R + ax
		T = T + ax
		au = ay
		goto R
	}
	w = Q
d:
	if w != 0 {
		goto T
	}
	az = base.B2i32(u(t) <= u(s))
U:
	if az != 1 {
		goto a
	}
	bu = *J(p.Add(a, u(l1)))
	bv = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = bv
	aA = 8
	x = l1 + aA
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aB = l2 + aA
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, u(x))) = bd
	*J(p.Add(a, u(l2))) = bu
	*I(p.Add(a, u(aB))) = bc
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bf = *I(p.Add(a, v(u(l2))+12))
	*I(p.Add(a, v(u(l1))+12)) = bf
	*I(p.Add(a, v(u(l2))+12)) = be
	bg = *I(p.Add(a, u(l1)))
	y = i(*S(p.Add(a, v(u(l1))+11)))
	bh = base.B2i32(y < 0)
	if y < 0 {
		goto V
	}
	aC = l1
W:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	bj = base.B2i32(z < 0)
	if z < 0 {
		goto X
	}
	aD = l0
Y:
	bk = *I(p.Add(a, v(u(l0))+4))
	if z < 0 {
		goto Z
	}
	A = z
aa:
	bl = *I(p.Add(a, v(u(l1))+4))
	if y < 0 {
		goto ab
	}
	C = y
ac:
	if u(A) < u(C) {
		goto ad
	}
	U = C
ae:
	V = 0
	if U == V {
		D = V
		goto e
	}
	W = aC
	X = aD
	aE = U
af:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aF != aG {
		goto ag
	}
	aH = 1
	aI = aE + -1
	if aI != 0 {
		W = W + aH
		X = X + aH
		aE = aI
		goto af
	}
	D = V
e:
	if D != 0 {
		goto ah
	}
	aJ = base.B2i32(u(C) <= u(A))
ai:
	if aJ != 1 {
		goto a
	}
	bw = *J(p.Add(a, u(l0)))
	bx = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = bx
	aK = l0 + 8
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bn = *I(p.Add(a, u(x)))
	*I(p.Add(a, u(aK))) = bn
	*J(p.Add(a, u(l1))) = bw
	*I(p.Add(a, u(x))) = bm
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bp = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = bp
	*I(p.Add(a, v(u(l1))+12)) = bo
a:
	m.G0 = Y + 64
	return
f:
	Z = aM
	goto g
h:
	aa = aO
	goto i
j:
	d = aQ
	goto k
l:
	e = aR
	goto m
n:
	E = d
	goto o
q:
	f = ac - ad
	goto b
r:
	ag = base.B2i32(f < 1)
	goto s
t:
	aj = aW
	goto u
v:
	ak = aY
	goto w
x:
	l = a0
	goto y
z:
	n = a1
	goto A
B:
	K = l
	goto C
E:
	o = am - an
	goto c
F:
	aq = base.B2i32(o < 1)
	goto G
H:
	as = a6
	goto I
J:
	at = a8
	goto K
L:
	s = ba
	goto M
N:
	t = bb
	goto O
P:
	P = s
	goto Q
S:
	w = av - aw
	goto d
T:
	az = base.B2i32(w < 1)
	goto U
V:
	aC = bg
	goto W
X:
	aD = bi
	goto Y
Z:
	A = bk
	goto aa
ab:
	C = bl
	goto ac
ad:
	U = A
	goto ae
ag:
	D = aF - aG
	goto e
ah:
	aJ = base.B2i32(D < 1)
	goto ai
}
func Fn15956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, J, c, K, L, t, N, O, P, Q, R, T, U, d, V, w i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, q, aj, ak i
	var al, am, r, an, ao, x, e, s, h, ap, l, aq, y, ar, z, as i
	var n, at, A, au, av, aw, ax, o, C, ay, D, E, az, aA, F, aB i
	var f, G, aC, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL i
	var aM, aN, aO, aP j
	_ = aq
	H = 0
	J = m.G0
	c = J - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(H)
	*I(p.Add(a, v(u(c))+100)) = 1
	*I(p.Add(a, v(u(c))+96)) = l0
	K = Fn15792(m, c+96, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto f
	}
	t = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 14771401, 1))))
	if N != 0 {
		g = t
		goto b
	}
	if l1 == 0 {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17822308, 4)))
	P = Fn9646(m, c+84, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = Fn15957(m, O, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if R == 0 {
		goto n
	}
	q = 1
h:
	aj = i(*S(p.Add(a, v(u(c))+95)))
	if -1 < aj {
		goto o
	}
	ak = *I(p.Add(a, v(u(c))+84))
	al = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, ak, al&2147483647)
	a = m.M
o:
	if q != 0 {
		g = t
		goto b
	}
i:
	am = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17822312, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ao = *I(p.Add(a, v(u(r))+4))
	if ao < am {
		goto p
	}
	x = r + 8
q:
	e = x
r:
	s = 0
	h = *I(p.Add(a, k[11]))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = *I(p.Add(a, v(u(h))+4))
	aq = base.B2i32(l < s)
	if l < s {
		goto s
	}
	y = h + 8
t:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if l < s {
		goto u
	}
	z = l
v:
	if e == y+z*20 {
		goto w
	}
	as = m.G0
	n = as - 16
	m.G0 = n
	if l2 == 0 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if at == 0 {
		goto c
	}
	A = Fn15750(m, l2, n+12)
	a = m.M
	if A == 0 {
		goto c
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if au != 0 {
		goto c
	}
	av = *I(p.Add(a, v(u(e))+12))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ax = *I(p.Add(a, v(u(e))+8))
	f = base.B2i32(av&aw == ax)
a:
	m.G0 = n + 16
	if f == 0 {
		e = e + 20
		goto r
	}
x:
	g = 0
b:
	aI = i(*B(p.Add(a, v(u(c))+104)))
	if aI != 1 {
		goto y
	}
	*I(p.Add(a, u(c))) = 9969724
	aJ = *I(p.Add(a, v(u(c))+96))
	Fn15035(m, aJ+776, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto z
	}
y:
	m.G0 = c + 112
	return g
f:
	g = 1
	goto b
d:
	aD = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if aE != 1 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 9969724
	aF = *I(p.Add(a, v(u(c))+96))
	Fn15035(m, aF+776, c+108)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto B
	}
A:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
j:
	return 0
w:
	if l2 == 0 {
		goto f
	}
	base.MemoryFill(m, c, i(0), i(84))
	G = 1
	*I(p.Add(a, v(u(c))+32)) = G
	Fn16014(m, l2, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	g = G
	goto b
C:
	if w != 0 {
		goto x
	}
	goto i
D:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ag {
		goto E
	}
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
E:
	if l1 == 0 {
		goto C
	}
	q = base.B2i32(w != 0)
	goto h
g:
	af = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto d
e:
	ab = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if l1 == 0 {
		goto k
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, v(u(c))+84))
	ae = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto g
l:
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17822308, 4)))
	d = Fn9646(m, c, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	w = Fn15957(m, U, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto F
	}
	goto D
m:
	if l2 == 0 {
		goto i
	}
	goto l
n:
	if l2 != 0 {
		goto l
	}
	q = 0
	goto h
F:
	X = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto G
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto e
p:
	x = an
	goto q
s:
	y = ap
	goto t
u:
	z = ar
	goto v
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o == 0 {
		f = 1
		goto a
	}
	if l1 == 0 {
		goto H
	}
	C = 0
	ay = *I(p.Add(a, k[10]))
	D = Fn15753(m, ay, l1, o)
	a = m.M
	E = base.B2i32(D == C)
	if D == C {
		f = E
		goto a
	}
	if l2 == 0 {
		f = E
		goto a
	}
I:
	az = Fn9478(m, l2)
	a = m.M
	aA = Fn9478(m, o)
	a = m.M
	F = 0
	aB = Fn52146(m, l2, az, o, aA, F, 92, 95, 37)
	a = m.M
	f = base.B2i32(aB == F)
	goto a
H:
	if l2 != 0 {
		goto I
	}
	f = 0
	goto a
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, o, P, q, c, Q, r, R, s, e, t, S, T, U i
	var V, W, X, Y, Z, aa, ab, w, ac, ad, f, x, y, z, A, g i
	var h, k, C, ae, af, ag, ah, d, D, E, F, ai, l, G, aj, H i
	var ak, al, K, am i
	var an, ao, n, ap j
	L = m.G0
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if N != 0 {
		q = l0
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = Fn9693(m, 648, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	q = 0
d:
	return q
e:
	c = Fn16665(m, o, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9983360
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 1))) = b(r)
	*I(p.Add(a, v(u(c))+244)) = r
	*J(p.Add(a, v(u(c))+232)) = 0
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211, 1))))
	*B(p.Add(a, v(u(c))+211)) = b(R)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	*I(p.Add(a, v(u(c))+212)) = s
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, v(u(c))+216)) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, v(u(c))+224)) = ao
	base.MemoryFill(m, c+252, i(0), i(304))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 8))) = n
	*J(p.Add(a, v(u(c))+564)) = 2199023256064
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+580)), 0, 1))) = b(e)
	t = 18399584
	*I(p.Add(a, v(u(c))+560)) = t
	*I(p.Add(a, v(u(c))+556)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 8))) = n
	*B(p.Add(a, v(u(c))+592)) = b(e)
	*I(p.Add(a, v(u(c))+584)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = e
	*J(p.Add(a, v(u(c))+620)) = n
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	*I(p.Add(a, v(u(c))+604)) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 4)))
	*I(p.Add(a, v(u(c))+608)) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	*I(p.Add(a, v(u(c))+612)) = U
	V = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+616)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 636, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 4))) = X
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 1))) = b(Y)
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 641, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = l0
	*B(p.Add(a, v(u(c))+642)) = b(e)
	*B(p.Add(a, v(u(c))+641)) = b(Z)
	aa = i(*B(p.Add(a, v(u(l0))+198)))
	*B(p.Add(a, v(u(c))+198)) = b(aa)
	ab = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+240)) = ab
	w = c + 616
	ac = Fn16840(m, w, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac != 0 {
		goto b
	}
	f = 0
f:
	x = *I(p.Add(a, v(u(c))+212))
	if u(f) < u(x) {
		goto g
	}
	if x == 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(c))+624))
	if y == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+620))
	A = y << 6
	g = A + -64
	h = z
h:
	k = h + 64
	if g != 0 {
		goto i
	}
	C = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = C
	if u(k) < u(z+A) {
		g = g + -64
		h = k
		goto h
	}
b:
	return c
a:
	return 0
c:
	ag = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = L
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	if ah == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+624)) = 0
k:
	d = c + 552
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if D == 0 {
		goto l
	}
	E = 0
	*I(p.Add(a, u(d))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = E
	F = 18399584
	*I(p.Add(a, v(u(d))+8)) = F
	*I(p.Add(a, v(u(d))+4)) = F
	ai = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = ai
	l = D
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, l)
	a = m.M
	if G != 0 {
		l = G
		goto m
	}
l:
	aj = i(*B(p.Add(a, v(u(c))+248)))
	if aj != 1 {
		goto n
	}
	H = 0
	*I(p.Add(a, v(u(c))+244)) = H
	*B(p.Add(a, v(u(c))+248)) = b(H)
	ak = *I(p.Add(a, v(u(c))+232))
	Fn9058(m, ak)
	a = m.M
	*J(p.Add(a, v(u(c))+232)) = 0
n:
	*I(p.Add(a, u(c))) = 9948048
	al = i(*B(p.Add(a, v(u(c))+40)))
	if al != 1 {
		goto o
	}
	K = 0
	*I(p.Add(a, v(u(c))+36)) = K
	*B(p.Add(a, v(u(c))+40)) = b(K)
	am = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, am)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
o:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
g:
	ae = *I(p.Add(a, v(u(l0))+620))
	Fn16841(m, w, ae+f<<6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	f = f + 1
	goto f
i:
	C = k
	goto j
}
func Fn18259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, c, E, o, F, G, H, K, g, L, N, O, P, Q, q i
	var R, S, T, U, V, W, X, r, Y, e, Z, f, aa, s, t, ab i
	var w, ac, ad, ae, af, ag, ah, d, x, y, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, z, av, h, aw, ax, ay, A, az, aA i
	var aB, k, aC, aD, aE, l, aF, C, aG i
	var aH j
	n = 0
	D = m.G0
	c = D - 240
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, o, c+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = Fn9694(m, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g != 752177 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	base.MemoryFill(m, c+44, i(0), i(196))
	q = Fn52009(m, Q, 16, 0, c+44)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 44, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	*I(p.Add(a, v(u(c))+4)) = V
	*I(p.Add(a, u(c))) = 752177
	Fn52178(m, 1253, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	l = 1
e:
	aF = i(*B(p.Add(a, v(u(c))+40)))
	if aF != 1 {
		goto h
	}
	C = 0
	*I(p.Add(a, v(u(c))+36)) = C
	*B(p.Add(a, v(u(c))+40)) = b(C)
	aG = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aG)
	a = m.M
h:
	m.G0 = c + 240
	return l
i:
	if an == 5 {
		goto j
	}
	h = ao
k:
	if ar != 0 {
		A = h
		goto l
	}
	aw = *I(p.Add(a, v(u(d))+44))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 88, 4)))
	ay = base.I32_div_u_s(h, ax)
	A = ay
l:
	az = 31
	*B(p.Add(a, v(u(l0))+104)) = b(az)
	aA = *I(p.Add(a, v(u(l0))+44))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 88, 4)))
	k = aB * A
	*I(p.Add(a, v(u(l0))+80)) = k
	if 65535 < u(k) {
		goto m
	}
	aC = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aC)
f:
	l = 0
	goto e
a:
	at = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if au != 1 {
		goto n
	}
	z = 0
	*I(p.Add(a, v(u(c))+36)) = z
	*B(p.Add(a, v(u(c))+40)) = b(z)
	av = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, av)
	a = m.M
n:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return 0
c:
	Z = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	if aa != 243 {
		d = f
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 4
	s = 0
	*I(p.Add(a, v(u(c))+52)) = s
	*B(p.Add(a, v(u(c))+48)) = b(s)
	*I(p.Add(a, v(u(c))+44)) = 15
	*I(p.Add(a, v(u(c))+56)) = e
	t = 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ab&4096 != 0 {
		goto p
	}
	w = 3
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = w
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 56, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, f, l1, c+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		l = t
		goto e
	}
	ag = *I(p.Add(a, v(u(l0))+116))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	d = ah
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if x == e {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aj = Fn9471(m, y, ai)
	a = m.M
	if aj == 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if ak == 5 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+16)) = g
	Fn52178(m, 1253, 0, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
g:
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = Fn18260(m, g, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	e = r
	goto c
p:
	w = t
	goto q
b:
	*I(p.Add(a, v(u(l0))+48)) = 0
	*I(p.Add(a, v(u(l0))+44)) = e
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = am
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	ao = *I(p.Add(a, v(u(d))+80))
	ap = *I(p.Add(a, u(d)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 84, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
j:
	h = 22
	goto k
m:
	if !(16777215 < u(k)) {
		aD = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aD)
		goto f
	}
	aE = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aE)
	goto f
}
func Fn18284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, Q, R, S, T, U, V, W, X, Y, g, Z, t, w, x i
	var aa, y, ab, ac, ad, ae, af, z, ag, ah, ai, aj, ak, d, e, A i
	var C, f, al, am, D, n, an, ao, E, ap, aq, ar, o, as, at, au i
	var av, aw, ax, ay, h, az, F, G, aA, aB, k, aC, aD, aE, H, aF i
	var aG, K, l, aH, q, L, aI, aJ, aK, r, s i
	var N, O j
	P = m.G0
	c = P - 32
	m.G0 = c
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	if N < 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+164))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 4)))
	S = base.I32_div_u_s(i(-1), R)
	if v(N) <= v(base.I64_extend_i32_u(S)) {
		goto c
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 664, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = V
	*I(p.Add(a, u(c))) = 1428618
	Fn52178(m, 1690, 0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = 1
d:
	m.G0 = c + 32
	return s
c:
	Y = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if Z != 243 {
		d = g
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 4
	t = 0
	*I(p.Add(a, v(u(c))+16)) = t
	*B(p.Add(a, v(u(c))+12)) = b(t)
	*I(p.Add(a, v(u(c))+8)) = 15
	w = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, v(u(c))+20)) = w
	x = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if aa&4096 != 0 {
		goto i
	}
	y = 3
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = y
	ab = *I(p.Add(a, u(g)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 56, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, g, l1, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		s = x
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 92, 4)))
	m.T0[ah].(func(*base.Module, i))(m, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+116))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	d = ak
h:
	e = *I(p.Add(a, v(u(l0))+164))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if A&4096 != 0 {
		goto k
	}
	C = 3
l:
	*I(p.Add(a, v(u(l0))+52)) = C
	*I(p.Add(a, v(u(l0))+44)) = e
	*I(p.Add(a, v(u(l0))+48)) = 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if al != 1 {
		n = f
		goto e
	}
	if A&8192 != 0 {
		n = f
		goto e
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 13, 1))))
	if am&32 != 0 {
		goto m
	}
	D = e
n:
	n = D
e:
	*I(p.Add(a, v(u(l0))+168)) = n
	O = *J(p.Add(a, v(u(l0))+200))
	if O < 0 {
		goto o
	}
	F = e
	G = base.I32_wrap_i64(O)
p:
	aA = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aA)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	k = aB * G
	*I(p.Add(a, v(u(l0))+80)) = k
	if 65535 < u(k) {
		goto q
	}
	aC = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aC)
f:
	H = 1
	aF = i(*B(p.Add(a, v(u(l0))+105)))
	if aF != 0 {
		K = H
		goto r
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	K = base.B2i32(u(aG) < u(k))
r:
	*B(p.Add(a, v(u(l0))+105)) = b(K)
	l = *I(p.Add(a, v(u(l0))+164))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	if 1 < u(aH) {
		r = H
		goto g
	}
	q = *I(p.Add(a, v(u(l0))+168))
	if q != l {
		goto s
	}
	r = 0
g:
	*B(p.Add(a, v(u(l0))+160)) = b(r)
	s = 0
	goto d
a:
	return 0
i:
	y = x
	goto j
k:
	C = 1
	goto l
m:
	D = f
	goto n
o:
	if e != 15060140 {
		goto t
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	h = an
b:
	az = *I(p.Add(a, v(u(l0))+44))
	F = az
	G = h
	goto p
t:
	if f == 15060140 {
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
		ap = base.I32_div_u_s(ao+E+-1, E)
		h = ap
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if ar == 5 {
		goto u
	}
	o = aq
v:
	as = *I(p.Add(a, u(d)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 84, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		h = o
		goto b
	}
	aw = *I(p.Add(a, v(u(d))+44))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 88, 4)))
	ay = base.I32_div_u_s(o, ax)
	h = ay
	goto b
u:
	o = 22
	goto v
q:
	if !(16777215 < u(k)) {
		aD = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aD)
		goto f
	}
	aE = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aE)
	goto f
s:
	L = 15060140
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aJ = *I(p.Add(a, v(u(l))+16))
	aK = Fn9471(m, aI, aJ)
	a = m.M
	r = base.B2i32(l != L) & (base.B2i32(q != L) & base.B2i32(aK != 0))
	goto g
}
func Fn18662(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var ae, b, q, af, z, h, A, c, ag, C, r, k, ah, ai, e, aj i
	var E, l, ak, F, al, G, n, H, am, K, an, L, ao, N, O, P i
	var Q, R, ap, S, aq, T, ar, as, at, au, U, av, aw, ax, V, W i
	var ay, o, az i
	var X, Y, aA, aB j
	var f, aC, s, g, Z, t, aa, ab, ac, ad, aD, w, x, y d
	_, _ = ag, ap
	ae = m.G0
	b = ae - 48
	m.G0 = b
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 1))))
	af = *I(p.Add(a, v(u(l1))+96))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 56, 8)))
	if base.F64_ne(l2, d(-1)) != 0 {
		s = l2
		o = q
		goto a
	}
	if q&1 == 0 {
		s = l2
		o = q
		goto a
	}
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = z
	h = b + 32
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = Y
	A = l1 + 112
	c = z
d:
	ag = base.B2i32(-1 < c)
	C = A
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if k == 0 {
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ai = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	e = c
h:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if -1 < c {
		goto i
	}
	E = aj
j:
	if e != E {
		goto b
	}
	if e < 1 {
		goto b
	}
	l = Fn52206(m, e<<3, 16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if l == 0 {
		C = k
		goto e
	}
	F = 0
	al = *I(p.Add(a, v(u(b))+32))
	if c < F {
		goto k
	}
	G = h
l:
	n = F
	H = e
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(G+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4))) = am
	K = H + -1
	if K != 0 {
		n = n + 4
		H = K
		goto m
	}
	if -1 < c {
		goto n
	}
	an = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, an)
	a = m.M
n:
	*I(p.Add(a, v(u(b))+40)) = e << 1
	L = -1
	*I(p.Add(a, v(u(b))+28)) = L
	*I(p.Add(a, v(u(b))+32)) = l
	P = L
	Q = l + e<<2
	R = e
o:
	*I(p.Add(a, v(u(b))+36)) = R + 1
	V = P
	W = Q
p:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = ay
	A = k
	c = V
	goto d
a:
	if X == -1 {
		goto q
	}
	g = base.F64_convert_i64_u(X)
r:
	if base.F64_le(f, d(1)) != 0 {
		ad = d(0.1)
		goto s
	}
	if base.F64_lt(f, g) != 0 {
		goto t
	}
	Z = g
u:
	if o&1 != 0 {
		goto v
	}
	t = Z
w:
	aa = d(1)
	ab = Fn11974(m, t)
	a = m.M
	if base.F64_lt(ab, aa) != 0 {
		goto x
	}
	ac = ab
y:
	ad = base.F64_mul(base.F64_add(base.F64_mul(t, ac), f), d(0.1))
s:
	*J(p.Add(a, v(u(l1))+80)) = 0
	az = *I(p.Add(a, v(u(l1))+96))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 64, 8)))
	w = base.F64_add(ad, aD)
	*D(p.Add(a, v(u(l1))+72)) = w
	*D(p.Add(a, v(u(l1))+64)) = w
	*D(p.Add(a, v(u(l1))+88)) = w
	if o&1 != 0 {
		goto z
	}
	x = f
A:
	if base.F64_lt(g, x) != 0 {
		goto B
	}
	y = x
C:
	*D(p.Add(a, v(u(l1))+56)) = y
	*D(p.Add(a, v(u(l1))+16)) = y
	m.G0 = b + 48
	return
D:
	av = *I(p.Add(a, v(u(b))+28))
	if -1 < av {
		goto E
	}
	aw = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, aw)
	a = m.M
E:
	ax = i(*B(p.Add(a, v(u(l1))+128)))
	s = aC
	o = ax
	goto a
F:
	U = c + 1
	*I(p.Add(a, v(u(b))+28)) = U
	V = U
	W = O
	goto p
c:
	as = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if -1 < at {
		goto G
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Fn9058(m, au)
	a = m.M
G:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	return
f:
	ap = base.B2i32(c < 0)
	if c < 0 {
		goto H
	}
	S = c
I:
	*I(p.Add(a, v(u(b))+20)) = S
	aq = *I(p.Add(a, v(u(b))+32))
	if c < 0 {
		goto J
	}
	T = h
K:
	*I(p.Add(a, v(u(b))+16)) = T
	aA = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = aA
	aC = Fn18663(m, l0, f, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	goto D
b:
	ao = *I(p.Add(a, v(u(b))+32))
	if c < 0 {
		goto L
	}
	N = h
M:
	O = N + e<<2
	if ai == 0 {
		goto F
	}
	P = c
	Q = O
	R = r
	goto o
g:
	e = r
	goto h
i:
	E = 4
	goto j
k:
	G = al
	goto l
L:
	N = ao
	goto M
H:
	S = r
	goto I
J:
	T = aq
	goto K
q:
	g = d(1.7976931348623157e+308)
	goto r
t:
	Z = f
	goto u
v:
	t = f
	goto w
x:
	ac = aa
	goto y
z:
	x = s
	goto A
B:
	y = g
	goto C
}
func Fn19797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, e, W, X, Y, C, D, Z, aa, c, ab, E, ac, ad, o, F i
	var q, G, K, ae, L, af, l, N, ag, ah, ai, O, r, aj, ak, al i
	var P, s, t, am, an, g, w, n, x, y, ao, z, ap, Q, aq, ar i
	var R, as, at, d, au, S, k i
	var f, av, aw, T, A, U j
	V = m.G0
	e = V - 32
	m.G0 = e
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	Y = *I(p.Add(a, v(u(l3))+24))
	C = X - Y
	if C&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = W
	D = 0
	Fn52178(m, 1582, D, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	k = D
a:
	m.G0 = e + 32
	return k
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 248, aa, 9685386)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if C != 2 {
		goto e
	}
	if c == 0 {
		k = c
		goto a
	}
	E = e + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = f
	ac = *I(p.Add(a, v(u(l3))+20))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	F = ac + ad<<(uint(o)%32)
	q = *I(p.Add(a, v(u(l3))+24))
	G = 6
	K = 67108860
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(u(q)>>(uint(G)%32))&K)), 0, 4)))
	L = 255
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+q&L<<(uint(o)%32))), 0, 4)))
	l = 1
	N = q + l
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(u(N)>>(uint(G)%32))&K)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+N&L<<(uint(o)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = av
	ai = 12
	aw = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	O = 15060140
	*I(p.Add(a, v(u(c))+44)) = O
	r = 0
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, v(u(c))+28)) = r
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	aj = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aj)
	ak = 256
	*H(p.Add(a, v(u(c))+96)) = h(ak)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = f
	al = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if al&4096 != 0 {
		goto f
	}
	P = 3
g:
	*I(p.Add(a, v(u(c))+52)) = P
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = T
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = 2
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = A
	*I(p.Add(a, v(u(c))+124)) = ah
	*I(p.Add(a, v(u(c))+120)) = af
	*I(p.Add(a, v(u(c))+52)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 100
	*J(p.Add(a, v(u(c))+232)) = -4582834833314545664
	*J(p.Add(a, v(u(c))+224)) = 4640537203540230144
	*J(p.Add(a, v(u(c))+216)) = -4587338432941916160
	*J(p.Add(a, v(u(c))+208)) = 4636033603912859648
	*I(p.Add(a, u(c))) = 10851672
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	k = c
	goto a
b:
	return 0
e:
	if c == 0 {
		k = c
		goto a
	}
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = U
	am = *I(p.Add(a, v(u(l3))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	w = am + an<<(uint(g)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	x = 6
	y = 67108860
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(n)>>(uint(x)%32))&y)), 0, 4)))
	z = 255
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+n&z<<(uint(g)%32))), 0, 4)))
	Q = n + 1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(Q)>>(uint(x)%32))&y)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+Q&z<<(uint(g)%32))), 0, 4)))
	R = n + g
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(R)>>(uint(x)%32))&y)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+R&z<<(uint(g)%32))), 0, 4)))
	d = Fn19406(m, c, e+16, ap, ar, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(S)
	*I(p.Add(a, v(u(d))+172)) = S
	*I(p.Add(a, v(u(d))+168)) = 15060140
	*J(p.Add(a, v(u(d))+160)) = 0
	*I(p.Add(a, v(u(d))+52)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 100
	*J(p.Add(a, v(u(d))+232)) = -4582834833314545664
	*J(p.Add(a, v(u(d))+224)) = 4640537203540230144
	*J(p.Add(a, v(u(d))+216)) = -4587338432941916160
	*J(p.Add(a, v(u(d))+208)) = 4636033603912859648
	*I(p.Add(a, u(d))) = 10851672
	k = c
	goto a
f:
	P = l
	goto g
}
func Fn20380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, ad, c, ae, J, r, af, ag, ah, ai, aj, ak, K, al, am, an i
	var k, s, L, N, ao, O, t, z, A, d, e, w, f, ap, aq, P i
	var Q, R, S, ar, T, U, l, n, x, o, V, W, y, q, g, j i
	var as, C, at, au, X, av, aw, ax, ay, az, aA, aB, aC, aD, D, aE i
	var Y, E, Z, aa, ab, aF, ac, aG, aH, aI, F i
	_, _, _, _, _, _ = aj, am, aq, ar, az, aH
	G = 0
	ad = m.G0
	c = ad - 112
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if ae != 15060140 {
		F = G
		goto c
	}
	J = *I(p.Add(a, v(u(l1))+4))
	if J == 16 {
		goto e
	}
	if J != 4 {
		F = G
		goto c
	}
	r = *I(p.Add(a, u(l1)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ai
	*I(p.Add(a, v(u(c))+8)) = ah
	*I(p.Add(a, v(u(c))+4)) = ag
	*I(p.Add(a, u(c))) = af
	aj = Fn9424(m, c+48, 494107, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	K = c + 48
	al = Fn9478(m, K)
	a = m.M
	am = Fn28767(m, l2, K, al, 15078284)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	F = 1
c:
	m.G0 = c + 112
	return F
e:
	k = *I(p.Add(a, u(l1)))
	s = 0
g:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+s)), 0, 2))))
	N = 8
	ao = L<<(uint(N)%32) | i(u(L)>>(uint(N)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+96+s)), 0, 2))) = h(ao)
	O = s + 2
	if O != 16 {
		s = O
		goto g
	}
	t = -1
	z = c + 96
	A = 0
	d = t
	e = t
	w = t
	f = t
h:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	if ap == 0 {
		goto i
	}
	if d < 0 {
		l = d
		n = e
		x = w
		o = f
		goto d
	}
	aq = base.B2i32(f < e)
	if f < e {
		goto j
	}
	P = w
k:
	if f < e {
		goto l
	}
	Q = f
m:
	R = -1
	l = R
	n = R
	x = P
	o = Q
d:
	V = A + 1
	if V != 8 {
		z = z + 2
		A = V
		d = l
		e = n
		w = x
		f = o
		goto h
	}
	W = base.B2i32(-1 < l) & base.B2i32(o < n)
	if W != 0 {
		goto n
	}
	y = o
o:
	if W != 0 {
		goto p
	}
	q = x
q:
	g = c + 48
	j = 0
r:
	if j != q {
		goto s
	}
	if q != 0 {
		C = g
		goto t
	}
	as = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(as)
	C = g + 1
t:
	at = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(at)
	Y = C
	E = y + q + -1
u:
	Z = 1
	aa = Y + Z
	if E < 7 {
		g = aa
		j = E + Z
		goto r
	}
	ab = aa
v:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aF)
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	ac = c + 48
	aG = Fn9478(m, ac)
	a = m.M
	aH = Fn28767(m, l2, ac, aG, 15078284)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto f
	}
a:
	return 0
i:
	S = 1
	ar = base.B2i32(-1 < d)
	if -1 < d {
		goto x
	}
	T = S
y:
	if -1 < d {
		goto z
	}
	U = A
A:
	l = U
	n = T
	x = w
	o = f
	goto d
j:
	P = d
	goto k
l:
	Q = e
	goto m
x:
	T = e + S
	goto y
z:
	U = d
	goto A
n:
	y = n
	goto o
p:
	q = l
	goto q
s:
	if q != 0 {
		goto b
	}
	if j != 6 {
		goto b
	}
	if y == 6 {
		goto B
	}
	if y != 5 {
		goto b
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 2))))
	X = 65535
	if au&X != X {
		goto b
	}
B:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 13, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 15, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ay
	*I(p.Add(a, v(u(c))+24)) = ax
	*I(p.Add(a, v(u(c))+20)) = aw
	*I(p.Add(a, v(u(c))+16)) = av
	az = Fn9424(m, g, 494107, c+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto w
b:
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96+j<<1)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = aB
	aC = Fn9424(m, g, 40230, c+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = g + aC
	if j == 7 {
		ab = D
		goto v
	}
	aE = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aE)
	Y = D
	E = j
	goto u
}
func Fn20506(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, O, P, r, h, s, f, t, w, Q, x, R, y, z, A i
	var k, C, l, D, E, n, F, G, H, K, T, d, V, W, X, Y i
	var Z, o, aa, ab, ac, ad, ae, af, ag, ah, e, ai, L, g, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var q i
	var aB, aC, aD, aE, aF j
	_ = al
	N = m.G0
	c = N - 592
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(3336), 4)))))
	if P == 1 {
		q = 0
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+4))
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = h
	*I(p.Add(a, v(u(c))+580)) = h
	base.MemoryFill(m, c+40, i(0), i(537))
	s = *I(p.Add(a, v(u(l0))+8))
	f = h
f:
	t = c + 40 + f
	if f == 511 {
		goto g
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+36+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	if w != 0 {
		f = f + 1
		goto f
	}
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 744, 4)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, v(u(c))+568)) = aB
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	*I(p.Add(a, v(u(c))+584)) = R
	y = 0
	z = i(*B(p.Add(a, v(u(c))+40)))
	if z == y {
		n = y
		goto i
	}
	A = 0
	k = c + 40
	C = z
j:
	if C&255 == 47 {
		goto k
	}
	l = A
l:
	D = k + 1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if E != 0 {
		A = l
		k = D
		C = E
		goto j
	}
	n = l
i:
	*I(p.Add(a, v(u(c))+20)) = 9823728
	F = 0
	*I(p.Add(a, v(u(c))+24)) = F
	G = c + 40
	if n != 0 {
		goto m
	}
	H = F
n:
	K = Fn9646(m, c+28, G+H)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	aC = *J(p.Add(a, v(u(c))+568))
	d = Fn9646(m, c+8, 408669)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c+20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	o = Fn28845(m, r, d, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < af {
		goto o
	}
	ag = *I(p.Add(a, u(d)))
	ah = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
o:
	if o != 0 {
		goto e
	}
	e = Fn9646(m, c+8, 265349)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = 16
	g = Fn52206(m, L, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	if g == 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aC
	*I(p.Add(a, u(g))) = 9971128
	*I(p.Add(a, v(u(g))+4)) = 0
q:
	al = Fn28845(m, r, e, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto r
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < av {
		goto e
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
e:
	ay = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < ay {
		q = o
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aA = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, az, aA&2147483647)
	a = m.M
	q = o
b:
	m.G0 = c + 592
	return q
g:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(Q)
	goto h
k:
	l = k
	goto l
m:
	H = n - G + 1
	goto n
c:
	return 0
a:
	ar = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < as {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	au = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, at, au&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto c
d:
	ab = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto t
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
p:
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
r:
	an = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ao {
		goto u
	}
	ap = *I(p.Add(a, u(e)))
	aq = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
}
func Fn22038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, w, x, y, d, z, A, B, C, D, E, F, G, H, K i
	var L, N, O, P, e, Q, R, f, S, T, U, V, W, X, Y, g i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, h, aw, ax, k, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, n, o, c, aX, aY, q, aZ, r, a0, a1, a2 i
	var s i
	var a3, a4, a5, a6, a7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y, F, H, L, O, Q, T, Y, af, ah, aj, al, aw, aA, aE, aI
	_, _, _, _ = aP, aR, aT, aV
	t = m.G0
	b = t - 16
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	y = Fn8422(m, b+4, l2+x+28)
	a = m.M
	d = Fn8427(m, b+4, 17640416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, d, 10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	H = Fn8423(m, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn8135(m, l2, C)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn8097(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l1 < 1 {
		goto e
	}
	e = l1
f:
	Q = Fn9639(m, l2, 1555544, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto f
	}
e:
	S = Fn9478(m, l3)
	a = m.M
	T = Fn9639(m, l2, l3, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn22039(m, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-12)), 0, 4)))
	Y = Fn8422(m, b+8, l2+X+28)
	a = m.M
	g = Fn8427(m, b+8, 17640416)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, g, 10)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ah = Fn8423(m, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn8135(m, l2, ac)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn8097(m, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto g
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn22040(m, at, l1, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	if l1 < 1 {
		goto h
	}
	h = l1
i:
	aw = Fn9639(m, l2, 1555544, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = h + -1
	if k != 0 {
		h = k
		goto i
	}
h:
	ay = Fn9639(m, l2, 1537063, 22)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	aA = Fn8125(m, ay, a5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9639(m, l2, 1537086, 23)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a6 = *J(p.Add(a, v(u(l0))+64))
	aE = Fn8125(m, aC, a6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+-12)), 0, 4)))
	aI = Fn8422(m, b+12, l2+aH+28)
	a = m.M
	l = Fn8427(m, b+12, 17640416)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 28, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i) i)(m, l, 10)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	aR = Fn8423(m, b+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn8135(m, l2, aM)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn8097(m, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+36))
	o = *I(p.Add(a, v(u(l0))+40))
	if n == o {
		goto j
	}
	c = n
k:
	aX = *I(p.Add(a, v(u(l0))+32))
	aY = *I(p.Add(a, v(u(l0))+52))
	q = 2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX+aY<<(uint(q)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+c&255<<(uint(q)%32))), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 36, 4)))
	m.T0[a1].(func(*base.Module, i, i, i))(m, r, l1+1, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = c + 1
	if o != s {
		c = s
		goto k
	}
j:
	m.G0 = b + 16
	return
b:
	E = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn8423(m, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
a:
	return
c:
	ae = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn8423(m, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
d:
	aO = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = Fn8423(m, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
}
func Fn22115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, X, Y, Z, h, c, aa, t, ab, ac, n, ad, y, ae, z i
	var af, ag, f, k, A, ah, o, ai, C, D, g, l, aj, w, ak, al i
	var q, am, E, an, F, ao, r, ap, G, aq, H, ar, as, at, K, au i
	var av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, aG, L, N, aH i
	var aI, aJ, x, O, s, P, aK, Q, aL, R, aM, T, aN, U, V, aO i
	var aP i
	var aQ j
	_, _, _ = ad, am, ap
	W = m.G0
	d = W - 48
	m.G0 = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 528, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	c = Fn9782(m, d+20, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 1
	*J(p.Add(a, v(u(d))+32)) = 4
	t = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ad = base.B2i32(n < 0)
	if n < 0 {
		goto h
	}
	y = c
i:
	ae = *I(p.Add(a, v(u(c))+4))
	if n < 0 {
		goto j
	}
	z = n
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	m.T0[af].(func(*base.Module, i, i, i, i, i))(m, ab, y, z, d+40, d+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(h))+4))
	if f == 0 {
		e = t
		goto a
	}
	k = *I(p.Add(a, v(u(d))+40))
	A = base.I32_popcnt(f)
	if 1 < u(A) {
		goto l
	}
	o = (f + -1) & k
e:
	ai = *I(p.Add(a, u(h)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ai+o<<2)), 0, 4)))
	if C == 0 {
		e = t
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		e = t
		goto a
	}
	g = D
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		goto n
	}
	if 1 < u(A) {
		goto o
	}
	w = l & (f + -1)
f:
	if w == o {
		goto g
	}
p:
	e = 0
a:
	az = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < az {
		goto q
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
q:
	if e != 0 {
		goto r
	}
	aC = *I(p.Add(a, v(u(l0))+204))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 232, 4)))
	*I(p.Add(a, v(u(d))+4)) = aD
	*I(p.Add(a, u(d))) = l1
	Fn52178(m, 1735, 0, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
b:
	m.G0 = d + 48
	return base.B2i32(e == 0)
c:
	return 0
d:
	av = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aw {
		goto s
	}
	ax = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto c
h:
	y = ac
	goto i
j:
	z = ae
	goto k
l:
	if u(k) < u(f) {
		o = k
		goto e
	}
	ah = base.I32_rem_u_s(k, f)
	o = ah
	goto e
t:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	e = au
	goto a
g:
	K = *I(p.Add(a, u(g)))
	if K != 0 {
		g = K
		goto m
	}
	goto p
n:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	am = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	E = g + 8
v:
	an = *I(p.Add(a, v(u(g))+12))
	if q < 0 {
		goto w
	}
	F = q
x:
	ao = *I(p.Add(a, u(c)))
	r = i(*S(p.Add(a, v(u(c))+11)))
	ap = base.B2i32(r < 0)
	if r < 0 {
		goto y
	}
	G = c
z:
	aq = *I(p.Add(a, v(u(c))+4))
	if r < 0 {
		goto A
	}
	H = r
B:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i, i, i) i)(m, ak, E, F, G, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	if as == 0 {
		goto t
	}
	goto g
o:
	if u(l) < u(f) {
		w = l
		goto f
	}
	aj = base.I32_rem_u_s(l, f)
	w = aj
	goto f
u:
	E = al
	goto v
w:
	F = an
	goto x
y:
	G = ao
	goto z
A:
	H = aq
	goto B
r:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if aF == 1 {
		aG = *I(p.Add(a, v(u(l0))+132))
		L = *I(p.Add(a, v(u(e))+8))
		N = aG + i(u(L)>>3)
		aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
		aI = i(j(aH) | j(i(1)<<(uint(L&7)%32)))
		*B(p.Add(a, u(N))) = b(aI)
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if aJ == 0 {
		goto C
	}
	x = *I(p.Add(a, v(u(e))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if u(x+O) <= u(x) {
		goto b
	}
	s = x
	P = O
D:
	aK = *I(p.Add(a, v(u(l0))+132))
	Q = aK + i(u(s)>>3)
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	R = 1
	aM = i(j(aL) | j(R<<(uint(s&7)%32)))
	*B(p.Add(a, u(Q))) = b(aM)
	T = P + -1
	if T != 0 {
		s = s + R
		P = T
		goto D
	}
	goto b
C:
	aN = *I(p.Add(a, v(u(l0))+132))
	U = *I(p.Add(a, v(u(e))+8))
	V = aN + i(u(U)>>3)
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aP = i(j(aO) | j(i(1)<<(uint(U&7)%32)))
	*B(p.Add(a, u(V))) = b(aP)
	goto b
}
func Fn22442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aj, c, G, ak, t, l, q, e, al, am, H, K, an, ao, ap i
	var f, L, aq, ar, as, w, N, at, O, au, n, P, Q, av, aw, R i
	var ax, S, ay, az, x, aA, T, aB, aC, aD, aE, aF, U, V, g, aG i
	var aH, aI, aJ, d, aK, y, aL, W, aM, r, z, A, X, Y, aN, aO i
	var aP, aQ, o, Z, aR, aa, aS, aT, s, aU, ab, aV, C, aW, aX, ac i
	var ad, h, aY, aZ, ae, a0, a1, a2, D, a3, a4, af, a5, E i
	var ag, ah, ai, a6 j
	_ = aO
	F = 0
	aj = m.G0
	c = aj - 960
	m.G0 = c
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, v(u(l0))+216)) = ag + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))) = b(F)
	*I(p.Add(a, v(u(c))+184)) = 766
	*I(p.Add(a, v(u(c))+180)) = 15060140
	*I(p.Add(a, v(u(c))+176)) = F
	*I(p.Add(a, v(u(c))+172)) = c + 192
	if v(ag) < 2 {
		goto k
	}
	G = 0
	Fn52178(m, 1172, G, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = 1
d:
	m.G0 = c + 960
	return E
a:
	a3 = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))))
	if a4 != 1 {
		goto l
	}
	af = 0
	*I(p.Add(a, v(u(c))+184)) = af
	*B(p.Add(a, v(u(c))+188)) = b(af)
	a5 = *I(p.Add(a, v(u(c))+172))
	Fn9058(m, a5)
	a = m.M
l:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return 0
k:
	*I(p.Add(a, v(u(c))+168)) = l2
	t = c + 152
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ah = 32
	ai = base.I64_extend_i32_u(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.I64_extend_i32_u(q)<<(uint(ah)%64) | ai
	e = *I(p.Add(a, v(u(l))+4))
	*J(p.Add(a, u(t))) = base.I64_extend_i32_u(e)<<(uint(ah)%64) | ai
	if e == q {
		goto e
	}
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	H = 2
	K = al + am<<(uint(H)%32)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+e&255<<(uint(H)%32))), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 109, 1))))
	if ap != 1 {
		w = e
		goto b
	}
	f = e + 1
m:
	if q == f {
		goto n
	}
	L = 1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(f)>>6)&67108860)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+f&255<<2)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 109, 1))))
	if as != L {
		goto o
	}
	f = f + L
	goto m
p:
	N = l0 + 32
	at = *I(p.Add(a, v(u(c))+168))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	au = *I(p.Add(a, v(u(c))+156))
	n = au
q:
	P = base.B2i32(n != O)
	if n == O {
		s = P
		goto c
	}
	Q = *I(p.Add(a, v(u(c))+152))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	R = 2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av+aw<<(uint(R)%32)+i(u(n)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ax+n&255<<(uint(R)%32))), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 144, 4)))
	x = m.T0[az].(func(*base.Module, i, i) i)(m, S, c+172)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if x != 0 {
		goto r
	}
	T = *I(p.Add(a, v(u(l0))+72))
	aB = *I(p.Add(a, v(u(l0))+76))
	if u(aB) < u(T+1) {
		goto s
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(aC)
	C = 1
f:
	aW = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+72)) = aW + C
g:
	aX = *I(p.Add(a, v(u(c))+156))
	ac = *I(p.Add(a, v(u(c))+152))
	ad = *I(p.Add(a, v(u(c))+164))
	h = aX + 1
t:
	if ad != h {
		goto u
	}
	D = ad
v:
	*I(p.Add(a, v(u(c))+156)) = D
	n = D
	goto q
e:
	goto p
b:
	*I(p.Add(a, v(u(t))+4)) = w
	goto e
o:
	w = f + 0
	goto b
n:
	w = q
	goto b
c:
	aU = i(*B(p.Add(a, v(u(c))+188)))
	if aU != 1 {
		E = s
		goto d
	}
	ab = 0
	*I(p.Add(a, v(u(c))+184)) = ab
	*B(p.Add(a, v(u(c))+188)) = b(ab)
	aV = *I(p.Add(a, v(u(c))+172))
	Fn9058(m, aV)
	a = m.M
	E = s
	goto d
r:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	V = *I(p.Add(a, v(u(l0))+72))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aG = *I(p.Add(a, v(u(l0))+76))
	if u(aG) < u(V+g) {
		goto w
	}
	if g == 0 {
		C = g
		goto f
	}
	base.MemoryCopy(m, V, U, g)
	C = g
	goto f
s:
	aD = *I(p.Add(a, v(u(l0))+124))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, N, 9359917, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto g
	}
	s = P
	goto c
w:
	aH = *I(p.Add(a, v(u(l0))+124))
	aI = m.T0[aH].(func(*base.Module, i, i, i) i)(m, N, U, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto g
	}
	d = c + 16
	aK = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aK+496)), 0, 4)))
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aL)
	W = y + -120
	if 89 < u(W) {
		goto x
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 11141184, 4)))
	r = d
	z = aM
	A = 127
y:
	if A == 0 {
		goto z
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		r = r + Y
		z = z + Y
		A = A + -1
		goto y
	}
h:
	aP = i(*B(p.Add(a, u(d))))
	if aP == 0 {
		goto A
	}
	aQ = Fn9471(m, d, 276951)
	a = m.M
	if aQ != 0 {
		goto i
	}
A:
	o = 0
B:
	Z = d + o
	if 127 == o {
		goto C
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[12]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aR)
	aa = o + 1
	if aa != 14 {
		o = aa
		goto B
	}
i:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = y
	*I(p.Add(a, u(c))) = l0 + 224
	Fn52178(m, 1026, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 1
	goto c
x:
	aO = Fn9475(m, y, d, 128)
	a = m.M
	goto h
z:
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aN)
	goto h
C:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aS)
	goto i
j:
	D = h
	goto v
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ae = 2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ<<(uint(ae)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+h&255<<(uint(ae)%32))), 0, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 109, 1))))
	if a2 != 0 {
		h = h + 1
		goto t
	}
	goto j
	goto j
}
func Fn23829(m *base.Module, l0 int32) {
	a := m.M
	var C, Z, c, D, aa, ab, ac, E, ad, F, ae, af, ag, ah, G, ai i
	var H, aj, e, ak, al, am, K, an, L, ao, ap, N, b, aq, ar, h i
	var O, as, l, P, d, Q, n, at, au, av, R, f, aw, o, q, ax i
	var ay, r, S, g, T, s, V, t, az, w, x, aA, y, z, aB, aC i
	var aD, aE, aF, W, X, aG, aH, aI, aJ, aK, aL i
	var A, Y, aM, aN j
	_, _, _, _, _, _, _, _, _, _ = aa, ac, af, ai, ap, aB, aE, aI, aK, aL
	C = 0
	Z = m.G0
	c = Z - 32
	m.G0 = c
	D = 1
	aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, C, i(17902484), 4))), base.Ui32(D)))
	ab = base.AtomicLoad32_8u(m, C, i(17902488))
	if ab != D {
		goto d
	}
	ac = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17902484), 4))), base.Ui32(i(1))))
	E = 17902492
	ad = i(*B(p.Add(a, base.MemoryEA(m, 17902492, 0, 1))))
	if ad&15 != 0 {
		goto i
	}
	F = 0
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(4), 4))), base.Ui32(F), base.Ui32(i(10))))
	if ae == F {
		goto j
	}
i:
	af = Fn9547(m, E, 0)
	a = m.M
j:
	ag = base.AtomicLoad32_8u(m, i(0), i(17902488))
	if ag != 1 {
		goto a
	}
	ah = m.G1
	G = 6001
k:
	ai = Fn9550(m, 17902492)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 10000000
	H = 16
	aj = m.G0
	e = aj - H
	m.G0 = e
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8)))
	if A < 1 {
		goto e
	}
	Y = base.I64_div_u_s(A, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Y
	aM = Y*3294967296 + A
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(aM)
	ak = m.G1
l:
	al = Fn9094(m, e, e)
	a = m.M
	if al != -1 {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak+28)), 0, 4)))
	if am == 27 {
		goto l
	}
e:
	m.G0 = e + 16
	K = 17902492
	an = i(*B(p.Add(a, k[13])))
	if an&15 != 0 {
		goto m
	}
	L = 0
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if ao == L {
		goto n
	}
m:
	ap = Fn9547(m, K, 0)
	a = m.M
n:
	N = G + -1
	if N != 0 {
		goto o
	}
	b = Fn9626(m, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = 0
	O = Fn64572(m, ar, 65536, h, h)
	a = m.M
	if O == h {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
p:
	as = *I(p.Add(a, u(b)))
	l = 0
	P = Fn64572(m, as, 2, l, l)
	a = m.M
	if P == l {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 13272
q:
	d = 0
r:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if Q == 47 {
		goto f
	}
	if Q == 92 {
		goto f
	}
	d = d + -1
	goto r
d:
	m.G0 = c + 32
	return
a:
	aK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17902484), 4))), base.Ui32(i(1))))
	aL = Fn9550(m, 17902492)
	a = m.M
	goto d
s:
	aI = Fn9629(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
o:
	if l0 != 0 {
		X = l0
		goto t
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	if W == 0 {
		goto u
	}
	X = W
t:
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(6288), 4)))))
	if aG != 0 {
		goto a
	}
u:
	aH = base.AtomicLoad32_8u(m, i(0), i(17902488))
	if aH != 0 {
		G = N
		goto k
	}
	goto a
b:
	return
f:
	n = 0
	if d != -5 {
		f = n
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 1))))
	if at != 112 {
		f = n
		goto c
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 1))))
	if au != 108 {
		f = n
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[17]))), 0, 1))))
	if av == 95 {
		goto v
	}
	R = 0
w:
	f = R
c:
	if f == 0 {
		goto g
	}
	aw = *I(p.Add(a, u(b)))
	o = 0
	q = Fn64572(m, aw, 512, o, o)
	a = m.M
	if q == o {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = f
	ax = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ax
g:
	ay = *I(p.Add(a, u(b)))
	r = 0
	S = Fn64572(m, ay, 128, r, r)
	a = m.M
	if S == r {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 397
x:
	g = 33
y:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[18]))), 0, 1))))
	if T == 47 {
		goto h
	}
	if T == 92 {
		goto h
	}
	s = -1
	V = g + s
	if V != s {
		g = V
		goto y
	}
	t = s
z:
	az = *I(p.Add(a, u(b)))
	w = 0
	x = Fn64572(m, az, 64, w, w)
	a = m.M
	if x == w {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 32 - t
	*I(p.Add(a, u(x))) = t + 508735
A:
	aA = *I(p.Add(a, u(b)))
	y = 0
	z = Fn64572(m, aA, 256, y, y)
	a = m.M
	if z == y {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 18
	*I(p.Add(a, u(z))) = 275374
B:
	*I(p.Add(a, u(c))) = 1414757
	aB = Fn9627(m, b, 13272, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto C
	}
	goto s
v:
	R = 305676
	goto w
C:
	aD = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn9629(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto b
h:
	t = g
	goto z
}
func Fn25293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, k, l, H, w, x, J, y, z, K, g, h, A, L, N i
	var n, O, P, Q, o, R, S, T, U, V, C, W, X, D, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, q, al, am, an, ao i
	var ap, aq, r, ar, as, at, au, av, aw, ax, E, F, ay, az, aA, aB i
	var f, aC, aD, s, aE, aF, aG, d, aH, aI, t, aJ, aK, aL, e i
	var aM, aN j
	G = m.G0
	c = G - 64
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k != 0 {
		goto j
	}
	l = 0
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if H == l {
		g = l
		h = l
		goto g
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	g = w
	h = w
g:
	A = h ^ g
	if h&1 != 0 {
		e = A
		goto b
	}
	if g&1 != 0 {
		e = A
		goto b
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 128, 4)))
	n = m.T0[N].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 128, 4)))
	o = m.T0[Q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 168, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 245 {
		goto k
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(C)
	*B(p.Add(a, v(u(c))+36)) = b(C)
	*I(p.Add(a, v(u(c))+32)) = 0
	W = Fn11016(m, l0, c+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	if W == 0 {
		goto l
	}
	d = 1
c:
	aH = i(*B(p.Add(a, v(u(c))+56)))
	if aH != 1 {
		e = d
		goto b
	}
	aI = i(*B(p.Add(a, v(u(c))+36)))
	if aI&1 != 0 {
		e = d
		goto b
	}
	t = *I(p.Add(a, v(u(c))+32))
	if t == 0 {
		e = d
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	m.T0[aK].(func(*base.Module, i))(m, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 64
	return e & 1
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	y = 255
	z = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+l1)), 0, 1))))
	g = base.B2i32(K&x&y != z)
	h = base.B2i32(x&J&y != z)
	goto g
a:
	return 0
i:
	aC = i(*B(p.Add(a, v(u(c))+24)))
	if aC != 1 {
		d = f
		goto c
	}
	aD = i(*B(p.Add(a, v(u(c))+4)))
	if aD&1 != 0 {
		d = f
		goto c
	}
	s = *I(p.Add(a, u(c)))
	if s == 0 {
		d = f
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	m.T0[aF].(func(*base.Module, i))(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = f
	goto c
m:
	f = base.B2i32(ag != 0)
	goto i
k:
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 212, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if n == o {
		goto n
	}
	if aw == 0 {
		e = 1
		goto b
	}
n:
	E = *I(p.Add(a, v(u(l0))+4))
	if u(o) < u(n) {
		goto o
	}
	F = o
p:
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 180, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, l0, E, E+l1, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = base.B2i32(aA != 0)
	goto b
h:
	ao = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if ap != 1 {
		goto d
	}
	aq = i(*B(p.Add(a, v(u(c))+36)))
	if aq&1 != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(c))+32))
	if r == 0 {
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
l:
	D = 1
	*B(p.Add(a, v(u(c))+24)) = b(D)
	*B(p.Add(a, v(u(c))+4)) = b(D)
	*I(p.Add(a, u(c))) = 0
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 256, 4)))
	m.T0[Z].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = Fn11016(m, l0, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 256, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l0, 0-l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if ab != 0 {
		f = 1
		goto i
	}
	ag = Fn28912(m, c+32, c, 0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto m
	}
e:
	ai = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aj != 1 {
		goto f
	}
	ak = i(*B(p.Add(a, v(u(c))+4)))
	if ak&1 != 0 {
		goto f
	}
	q = *I(p.Add(a, u(c)))
	if q == 0 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i))(m, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto h
o:
	F = n
	goto p
}
func Fn26117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, V, W, X, D, E, Y, e, Z, F, aa, d, ab, ac i
	var n, G, ad, o, H, f, K, q, ae, af, ag, L, g, ah, r, s i
	var ai, aj, t, N, h, O, w, P, x, ak, y, z, al, A, C, am i
	var an, ao, ap, aq, ar, as, at, au, Q, av, aw, ax, R, ay, az, aA i
	var aB, l i
	var S, aC j
	_, _, _, _, _, _, _ = ao, ar, at, av, ay, aA, aB
	T = m.G0
	c = T - 48
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 1029, 1))) = b(V)
	W = Fn15245(m, l0, 128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		l = 0
		goto b
	}
	D = 16
	if l1|D == D {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 310611
	E = 0
	Fn52178(m, 1235, E, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = E
b:
	m.G0 = c + 48
	return l
a:
	return 0
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(Z+-3) < 2 {
		goto g
	}
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = S
	F = 0
	*I(p.Add(a, v(u(e))+588)) = F
	*B(p.Add(a, v(u(e))+76)) = b(F)
	*I(p.Add(a, v(u(e))+72)) = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = S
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
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 13172
i:
	f = 0
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	if K == 47 {
		goto k
	}
	if K != 92 {
		f = f + -1
		goto j
	}
k:
	q = 0
	if f != -7 {
		g = q
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if ae != 112 {
		g = q
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if af != 108 {
		g = q
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if ag == 95 {
		goto l
	}
	L = 0
m:
	g = L
c:
	if g == 0 {
		goto d
	}
	ah = *I(p.Add(a, u(d)))
	r = 0
	s = Fn64572(m, ah, 512, r, r)
	a = m.M
	if s == r {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = g
	ai = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ai
d:
	aj = *I(p.Add(a, u(d)))
	t = 0
	N = Fn64572(m, aj, 128, t, t)
	a = m.M
	if N == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 2582
n:
	h = 29
o:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[23]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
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
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 28 - x
	*I(p.Add(a, u(z))) = x + 514654
q:
	al = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, al, 256, A, A)
	a = m.M
	if C == A {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 8
	*I(p.Add(a, u(C))) = 259016
r:
	am = *I(p.Add(a, v(u(l0))+v(k[9])))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 262799
	*I(p.Add(a, v(u(c))+20)) = 17818768
	*I(p.Add(a, v(u(c))+16)) = an
	ao = Fn9627(m, d, 13172, c+16)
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
	Q = 0
	av = Fn16042(m, 17823484, l0, 3, Q, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818920, 1))))
	if ax != 0 {
		goto t
	}
	R = 1
	*B(p.Add(a, k[24])) = b(R)
	l = R
	goto b
l:
	L = 305676
	goto m
s:
	aq = i(m.ExcTag)
	aC = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
e:
	x = h
	goto p
t:
	ay = Fn9546(m, 17697072)
	a = m.M
	az = *I(p.Add(a, k[25]))
	if az != 0 {
		goto u
	}
	*I(p.Add(a, k[25])) = 15
u:
	aA = Fn9514(m, 17697100)
	a = m.M
	aB = Fn9550(m, 17697072)
	a = m.M
	l = 1
	goto b
}
func Fn26290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) float64 {
	a := m.M
	var f, q, W, r, s, t, w, h, c d
	var X, b, l, x, Y, y, Z, z, aa, A, ab, n, C, o, ac, ad i
	var ae, E, af, ag, ah, ai, g, F, G, H, aj, K, ak, L, N, al i
	var am, an, O, ao, ap, P, aq, ar, Q, as, at, R, au, av, e, aw i
	var ax, ay, az, aA, aB, aC, T, aD, aE, aF, aG, aH, U, aI, aJ, aK i
	var aL, aM, aN, aO, aP, V, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY j
	_, _ = ay, aB
	f = d(0)
	X = m.G0
	b = X - 32
	m.G0 = b
	if base.F64_eq(l3, f) != 0 {
		c = f
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	if l2 < x {
		c = f
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 128, 8)))
	Z = *I(p.Add(a, v(u(l))+16))
	z = 176
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if aa != 0 {
		goto f
	}
	A = 180
g:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l+A)), 0, 4)))
	n = l2*z + ab + 24
	C = l2 + 1
	o = Z + l2<<2
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 8)))
	if aU&aT == 0 {
		goto i
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	E = *I(p.Add(a, v(u(y))+28))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	q = base.F64_convert_i64_u(aV)
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 304, 4)))
	g = *I(p.Add(a, u(l0)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 1360, 8)))
	if base.F64_lt(base.F64_mul(q, base.F64_convert_i32_u(ai)), base.F64_convert_i64_u(aW)) != 0 {
		goto j
	}
	F = 40
k:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(ae+F)), 0, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	t = base.F64_mul(W, q)
	w = base.F64_mul(r, base.F64_add(s, t))
	h = base.F64_div(w, l3)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6936, 4)))
	if H == G {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aj == 0 {
		goto a
	}
	K = g + 6936
	Fn20658(m, b+16, K, 1, 0, 128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 4)))
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = N
	*J(p.Add(a, u(b))) = 0
	if L == N {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if al == 0 {
		goto a
	}
	Fn20658(m, b, K, 1, 273478, 128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	an = i(*B(p.Add(a, u(b))))
	if an&1 == 0 {
		goto a
	}
	O = Fn20668(m, b, 21572, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if ap != 1 {
		goto a
	}
	P = Fn20668(m, O, 414135, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ar != 1 {
		goto a
	}
	Q = Fn20668(m, P, 124502, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if at != 1 {
		goto a
	}
	R = Fn20668(m, Q, 61667, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if av != 1 {
		goto a
	}
	e = Fn20668(m, R, 490906, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aD != 1 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aG = i(*B(p.Add(a, v(u(e))+2)))
	aH = i(*B(p.Add(a, v(u(e))+1)))
	if aH != 0 {
		goto l
	}
	U = 2
m:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 10214465, 1))))
	Fn20663(m, aE, aF, aG, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto n
	}
a:
	aL = i(*B(p.Add(a, v(u(b))+16)))
	if aL&1 == 0 {
		c = h
		goto d
	}
	aM = *I(p.Add(a, v(u(b))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aO = i(*B(p.Add(a, v(u(b))+18)))
	aP = i(*B(p.Add(a, v(u(b))+17)))
	if aP != 0 {
		goto o
	}
	V = 2
p:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 10214465, 1))))
	Fn20663(m, aM, aN, aO, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto q
	}
	c = h
d:
	m.G0 = b + 32
	return c
f:
	A = z
	goto g
i:
	T = C + -1
	if x < T {
		n = n + -176
		C = T
		o = o + -4
		goto h
	}
	c = f
	goto d
j:
	F = 24
	goto k
b:
	return d(0)
e:
	aA = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = Fn10058(m, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
c:
	ax = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = Fn10058(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto e
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	U = 3
	goto m
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	V = 3
	goto p
}
func Fn26894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, H, K, L, N, O, P, Q, h, R, k i
	var l, S, T, e, U, V, W, X, Y, f, Z, aa, ab, ac, ad, n i
	var o, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, q, r, ap, aq i
	var s, ar, as, t, at, au, av, aw, ax, ay, az, w, aA, g, x, y i
	var aB, aC, aD, z, aE, aF, aG, A, d i
	var aH, aI, aJ j
	_, _, _, _, _, _, _, _, _ = P, S, W, ac, ar, au, aw, ay, aF
	C = m.G0
	c = C - 48
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 84, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 2 {
		goto g
	}
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 132, 4)))
	aH = m.T0[K].(func(*base.Module, i) j)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	P = Fn28753(m, l3, aH, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 48
	return d
g:
	if l2 != 0 {
		goto h
	}
	h = 0
	Fn52178(m, 1564, h, h)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		d = 1
		goto b
	}
a:
	return 0
h:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l != 0 {
		goto i
	}
	S = Fn28764(m, l3, 1494757, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = k
	goto b
i:
	if l4 == 15060140 {
		goto c
	}
	if l5 != 0 {
		goto c
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(e)
	*I(p.Add(a, v(u(c))+40)) = e
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+24)) = e
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	W = Fn28755(m, c+28, U, l, l4, V, c+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = *I(p.Add(a, v(u(c))+24))
	if Y != 0 {
		r = 1
		goto j
	}
	f = 0
	*B(p.Add(a, v(u(c))+20)) = b(f)
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = f
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ac = Fn28755(m, c+4, Z, aa, l4, ab, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		goto k
	}
	o = *I(p.Add(a, v(u(c))+4))
	ae = *I(p.Add(a, v(u(c))+8))
	Fn28103(m, l3, o, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	ao = i(*B(p.Add(a, v(u(c))+20)))
	if ao == 0 {
		goto f
	}
	q = o
l:
	Fn9058(m, q)
	a = m.M
f:
	r = base.B2i32(n != 0)
j:
	ap = i(*B(p.Add(a, v(u(c))+44)))
	if ap != 1 {
		goto m
	}
	aq = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aq)
	a = m.M
m:
	s = 0
	if r == s {
		d = s
		goto b
	}
c:
	ar = Fn28764(m, l3, 545311, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	at = Fn9478(m, t)
	a = m.M
	au = Fn28764(m, l3, t, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn28764(m, l3, 1555618, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn28764(m, l3, 40081, 2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l2))+4))
	if w == 0 {
		goto n
	}
	aA = *I(p.Add(a, u(l2)))
	g = aA
	x = w
o:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))) = b(aB)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(y&15)), 10817560, 1))))
	*B(p.Add(a, v(u(c))+29)) = b(aC)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>4))), 10817560, 1))))
	*B(p.Add(a, v(u(c))+28)) = b(aD)
	z = c + 28
	aE = Fn9478(m, z)
	a = m.M
	aF = Fn28764(m, l3, z, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = x + -1
	if A != 0 {
		g = g + 1
		x = A
		goto o
	}
n:
	d = 0
	goto b
k:
	am = i(*B(p.Add(a, v(u(c))+20)))
	if am != 1 {
		goto f
	}
	an = *I(p.Add(a, v(u(c))+4))
	q = an
	goto l
d:
	aj = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if ak != 1 {
		goto p
	}
	al = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, al)
	a = m.M
p:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
e:
	ag = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if ah != 1 {
		goto q
	}
	ai = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, ai)
	a = m.M
q:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto d
}
func Fn26969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, t, q, am, w, an, A, ao, N, e, x, O, ap, aq, C, y i
	var P, D, ar, Q, as, R, S, at, au, T, c, g, av, aw, z, ax i
	var ay, az, f, aA, aB, aC, aD, U, aE, E, V, F, G, K, aF, aG i
	var aH, W, aI, aJ, aK, aL, l, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var X, Y, r, Z, aa, aV, aW, aX, d, aY, aZ, ab, a0, a1, L, n i
	var a2, a3, a4, a5, a6, a7, a8, ac, ad, s, ae, af, a9, ba, o, bb i
	var bc, ag i
	var ah, bd, ai, aj, ak j
	_, _, _, _ = an, at, aL, aX
	al = m.G0
	t = al - 256
	m.G0 = t
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	if q == 0 {
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 120, 4)))
	w = *I(p.Add(a, v(u(q))+112))
	an = base.B2i32(w < 0)
	if w < 0 {
		goto i
	}
	A = w
j:
	if A == 0 {
		goto d
	}
	ao = *I(p.Add(a, v(u(q))+116))
	if w < 0 {
		goto k
	}
	N = q + 116
l:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N+A<<2+-4)), 0, 4)))
	if e != 0 {
		goto m
	}
d:
	x = 1645
	O = 0
	ap = *I(p.Add(a, v(u(l1))+1756))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	C = O
	y = -40
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[27]))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[28]))), 0, 4)))
	if x < D {
		goto e
	}
	if P+D <= x {
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	Q = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+(x-D)<<(uint(Q)%32)+C<<(uint(Q)%32))), 0, 4)))
	S = as
o:
	at = Fn24115(m, l1, x, O, 2, S, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ag = 1
p:
	m.G0 = t + 256
	return ag
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	g = 0
	*I(p.Add(a, u(T))) = g
	*I(p.Add(a, v(u(l1))+v(k[29]))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 2))) = h(g)
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = ah
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+600)) = g
	*I(p.Add(a, v(u(c))+588)) = g
	*I(p.Add(a, v(u(c))+72)) = g
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if av == g {
		goto q
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 220, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 232, 4)))
	az = *I(p.Add(a, v(u(z))+200))
	f = Fn25206(m, t+8, aw, ax, z+224, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn26964(m, l0, l1, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn26965(m, l0, l1, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		goto f
	}
	U = *I(p.Add(a, v(u(c))+44))
	if U == 0 {
		goto g
	}
	aE = *I(p.Add(a, v(u(l1))+1508))
	E = U
r:
	if u(1+E) <= u(aE) {
		goto g
	}
	V = *I(p.Add(a, v(u(c))+52))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 240, 4)))
	G = *I(p.Add(a, v(u(V))+236))
	if G == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 240, 4))) = F
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	K = E + -1
	*I(p.Add(a, v(u(c))+44)) = K
	if K != 0 {
		E = K
		goto r
	}
g:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 232, 4)))
	aH = *I(p.Add(a, v(u(f))+200))
	W = Fn24115(m, l1, aF, f+224, aG, aH, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if W == 0 {
		goto f
	}
	Fn25208(m, W, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
f:
	aX = Fn26968(m, f)
	a = m.M
c:
	d = e + 16
	aY = *I(p.Add(a, v(u(l1))+1024))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 1096, 4)))
	if aZ != 2 {
		goto u
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 4))) = ab
	a0 = *I(p.Add(a, v(u(d))+632))
	a1 = *I(p.Add(a, v(u(d))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 4))) = ab + a0 + a1
u:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = L
	*I(p.Add(a, v(u(d))+44)) = L
	*I(p.Add(a, v(u(d))+52)) = L
	*I(p.Add(a, v(u(d))+56)) = 14814388
	*I(p.Add(a, v(u(d))+48)) = e + 68
	*I(p.Add(a, v(u(d))+60)) = e + 72
	Fn52153(m, e+20)
	a = m.M
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+652)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 1
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))) = b(n)
	*H(p.Add(a, v(u(e))+84)) = h(n)
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 624, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(e+632)), 0, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(e+640)), 0, 4))) = n
	*I(p.Add(a, v(u(e))+616)) = n
	*I(p.Add(a, v(u(e))+604)) = n
	*I(p.Add(a, v(u(e))+88)) = n
	a2 = *I(p.Add(a, v(u(l1))+v(k[29])))
	Fn25221(m, a2, l1, d, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+v(k[29]))) = d
	a4 = *I(p.Add(a, v(u(c))+72))
	if a4 != 3 {
		goto h
	}
	a5 = *I(p.Add(a, v(u(c))+600))
	a6 = *I(p.Add(a, v(u(d))+72))
	if a6 == 4 {
		goto h
	}
	*I(p.Add(a, v(u(d))+600)) = a5
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4)))
	*I(p.Add(a, v(u(d))+592)) = a7
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+596)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+612)), 0, 1))) = b(a8)
	ac = 0
	*B(p.Add(a, v(u(d))+597)) = b(ac)
	ad = e + 92
	s = ac
v:
	ae = ad + s
	if s == 511 {
		goto w
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+76+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(af)
	if af != 0 {
		s = s + 1
		goto v
	}
x:
	ba = Fn9478(m, ad)
	a = m.M
	*I(p.Add(a, v(u(d))+72)) = 3
	*I(p.Add(a, v(u(d))+588)) = ba
h:
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 8))) = ak
	o = 0
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*H(p.Add(a, v(u(c))+68)) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = o
	*I(p.Add(a, v(u(c))+72)) = o
	*I(p.Add(a, v(u(c))+600)) = o
	*I(p.Add(a, v(u(c))+588)) = o
	bb = *I(p.Add(a, v(u(l1))+v(k[29])))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 72, 4)))
	ag = base.B2i32(bc == 3)
	goto p
i:
	A = am
	goto j
k:
	N = ao
	goto l
y:
	S = 433701
	goto o
e:
	R = y + 4
	if R != 0 {
		C = P + C
		y = R
		goto n
	}
	goto y
a:
	return 0
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn26964(m, l0, l1, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn26965(m, l0, l1, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 232, 4)))
	if aP != 2 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(l))+220))
	aR = *I(p.Add(a, v(u(l))+200))
	aS = *I(p.Add(a, v(u(c))+72))
	if aS == 4 {
		goto z
	}
	*I(p.Add(a, v(u(c))+600)) = aQ
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l+224)), 0, 4)))
	*I(p.Add(a, v(u(c))+592)) = aT
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+228)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+596)), 0, 1))) = b(aU)
	X = 0
	*B(p.Add(a, v(u(c))+597)) = b(X)
	Y = c + 76
	r = X
A:
	Z = Y + r
	if r == 511 {
		goto B
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aa)
	if aa != 0 {
		r = r + 1
		goto A
	}
C:
	aW = Fn9478(m, Y)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = 3
	*I(p.Add(a, v(u(c))+588)) = aW
z:
	goto c
b:
	aK = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	aL = Fn26968(m, f)
	a = m.M
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
s:
	*I(p.Add(a, v(u(c))+48)) = F
	goto t
B:
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aV)
	goto C
w:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(a9)
	goto x
}
func Fn27019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, f, E, b, e, F, g, h, d, k, G, H, l, n, o, am i
	var K, L, N, O, q, P, Q, R, r, s, an, S, T, U, V, t i
	var W, w, x, X, Y, Z, aa, c, ao, ab, ac, ad, y, z, ae, ap i
	var af, ag, aq, ah, ar, as, at, ai, A, aj, B, au, ak, C, D, av i
	var aw i
	var ax j
	al = m.G0
	f = al - 32
	m.G0 = f
	if l4 < 1 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if (E-b)>>2 < l4 {
		goto f
	}
	e = b - l1
	F = e >> 2
	if l4 <= F {
		goto g
	}
	g = l2 + e
	h = l3 - g
	if l3 == g {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, b, g, h)
b:
	d = b + h
	*I(p.Add(a, v(u(l0))+4)) = d
	if F < 1 {
		goto a
	}
	k = l4 << 2
	G = l1 + k
	if u(b) <= u(d-k) {
		O = d
		goto h
	}
	H = l3 + l1
	l = 0 - l2
	n = H
	o = H - k
i:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 4))) = am
	K = 4
	L = n + K
	N = o + K
	if u(N+l) < u(b) {
		n = L
		o = N
		goto i
	}
	O = L - l2
h:
	*I(p.Add(a, v(u(l0))+4)) = O
	if d == G {
		goto c
	}
	q = d - G
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, d-q, l1, q)
c:
	if b == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, l2, e)
a:
	m.G0 = f + 32
	return
j:
	Fn27166(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *I(p.Add(a, u(l0)))
	x = (b-w)>>2 + l4
	if 1073741824 <= u(x) {
		goto j
	}
	X = E - w
	Y = X >> 1
	if u(x) < u(Y) {
		goto k
	}
	Z = x
l:
	if u(X) < 2147483644 {
		goto m
	}
	aa = 1073741823
n:
	c = Fn27164(m, f+12, aa, (l1-w)>>2, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ac = l4 << 2
	ad = ab + ac
	y = l2
	z = ab
	ae = ac
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ap
	af = 4
	ag = ae + -4
	if ag != 0 {
		y = y + af
		z = z + af
		ae = ag
		goto o
	}
	*I(p.Add(a, v(u(c))+8)) = ad
	aq = *I(p.Add(a, v(u(l0))+4))
	ah = aq - l1
	if ah == 0 {
		goto p
	}
	base.MemoryCopy(m, ad, l1, ah)
p:
	ar = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l1
	as = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = as + (ar - l1)
	at = *I(p.Add(a, v(u(c))+4))
	ai = *I(p.Add(a, u(l0)))
	A = l1 - ai
	aj = at - A
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, aj, ai, A)
q:
	B = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = B
	*I(p.Add(a, u(l0))) = aj
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*I(p.Add(a, v(u(c))+8)) = B
	au = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = ax
	*I(p.Add(a, v(u(c))+12)) = au
	*I(p.Add(a, u(c))) = B
	ak = *I(p.Add(a, v(u(c))+4))
	C = *I(p.Add(a, v(u(c))+8))
	if ak == C {
		goto r
	}
	*I(p.Add(a, v(u(c))+8)) = C + (ak-C+3)&-4
r:
	D = *I(p.Add(a, u(c)))
	if D == 0 {
		goto s
	}
	av = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, D, av-D)
	a = m.M
s:
	goto a
g:
	P = l4 << 2
	Q = l1 + P
	R = b - P
	if u(b) <= u(R) {
		V = b
		goto t
	}
	r = b
	s = R
u:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = an
	S = 4
	T = r + S
	U = s + S
	if u(U) < u(b) {
		r = T
		s = U
		goto u
	}
	V = T
t:
	*I(p.Add(a, v(u(l0))+4)) = V
	if b == Q {
		goto e
	}
	t = b - Q
	if t == 0 {
		goto e
	}
	base.MemoryCopy(m, b-t, l1, t)
e:
	W = l4 << 2
	if W == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, l2, W)
	goto a
k:
	Z = Y
	goto l
m:
	aa = Z
	goto n
d:
	return
}
func Fn27030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ad, d, ae, af, q, ag, ah, c, y, ai, r, s, aj, ak, g i
	var z, A, C, D, E, e, F, G, H, k, l, n, f, al, am, an i
	var ao, ap, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, O, P i
	var Q, R, az, aA, aB, S, t, aC, aD, aE, w, T, U, V, aF, aG i
	var W, aH, aI, aJ, aK, X, Y, aL, aM, Z, aa, ab, ac, x, o i
	var aN j
	_ = ar
	h = 0
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if ae == h {
		o = h
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if u(af-q) < 16 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = q + 16
	c = q
f:
	if c == 0 {
		o = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9359917
	y = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, u(c))) = y
	ai = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	s = (y<<3 + 15) & -8
	if u(ai-r) < u(s) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+4)) = r + s
	g = r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g
	if g == 0 {
		o = h
		goto b
	}
	z = l1 + 48
	A = *I(p.Add(a, u(c)))
	C = g + A<<2 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	D = 0
	if A == D {
		Z = C
		aa = D
		ab = g
		goto i
	}
	E = 0
	e = E
	F = E
	G = z
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if n == f {
		goto a
	}
	if f == 0 {
		goto a
	}
	if f == 15060140 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	an = Fn9471(m, al, am)
	a = m.M
	if an == 0 {
		goto a
	}
	if n != 15060140 {
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	ap = base.I32_rem_u_s(l, ao)
	if ap == 0 {
		goto a
	}
k:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(K)
	*I(p.Add(a, v(u(d))+20)) = K
	*I(p.Add(a, v(u(d))+16)) = 15060140
	*J(p.Add(a, v(u(d))+8)) = 0
	aq = *I(p.Add(a, u(k)))
	ar = Fn28755(m, d+8, aq, l, n, f, d+28)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(d))+8))
	N = *I(p.Add(a, v(u(d))+12))
	at = Fn52155(m, l0, L, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+e)), 0, 4))) = at
	R = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+e)), 0, 4))) = N
	az = i(*B(p.Add(a, v(u(d))+24)))
	if az != 1 {
		S = Q
		t = R
		goto l
	}
	Fn9058(m, L)
	a = m.M
	aA = *I(p.Add(a, v(u(c))+12))
	aB = *I(p.Add(a, v(u(c))+8))
	S = aB
	t = aA
l:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(t+e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S+e)), 0, 4)))
	aE = *I(p.Add(a, v(u(l1))+60))
	w = aE
	T = aC
	U = t
	V = aD
m:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	W = m.T0[aG].(func(*base.Module, i, i, i) i)(m, w, V, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U+e)), 0, 4))) = W
	aI = *I(p.Add(a, v(u(c))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+e)), 0, 4)))
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W+aJ)), 0, 1))) = b(aK)
	X = F + 1
	Y = *I(p.Add(a, u(c)))
	if u(X) < u(Y) {
		e = e + 4
		F = X
		G = H
		goto j
	}
	aL = *I(p.Add(a, v(u(c))+12))
	aM = *I(p.Add(a, v(u(c))+8))
	Z = aL
	aa = Y
	ab = aM
i:
	ac = aa << 2
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+ac)), 0, 4))) = x
	*I(p.Add(a, v(u(l1))+52)) = z
	*I(p.Add(a, v(u(l1))+48)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+ac)), 0, 4))) = x
	*I(p.Add(a, v(u(l1))+56)) = x
	o = c
b:
	m.G0 = d + 32
	return o
e:
	ag = Fn52150(m, l0, 16)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = ag
		goto f
	}
c:
	return 0
g:
	aj = Fn52150(m, l0, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	g = aj
	goto h
a:
	ay = *I(p.Add(a, v(u(c))+8))
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+e)), 0, 4))) = O
	P = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+e)), 0, 4))) = l
	w = f
	T = l
	U = P
	V = O
	goto m
d:
	av = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if aw != 1 {
		goto n
	}
	ax = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, ax)
	a = m.M
n:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto c
}
func Fn27049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var k, Q, c, x, y, h, R, d, z, q, j, l, S, e, A, T i
	var U, V, W, X, Y, f, C, Z, aa, ab, ac, ad, D, E, ae, F i
	var af, G, ag, ah, r, ai, aj, ak, al, am, H, s, n, t, J, an i
	var o, ao, ap, aq, K, ar, as, at, au, av, aw, L, ax, ay, w, N i
	var az, O, P, g i
	k = 0
	Q = m.G0
	c = Q - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == k {
		g = k
		goto b
	}
	y = x
	h = 0
i:
	R = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(R+h<<2)), 0, 4)))
	z = 0
	q = z
	j = y
	l = z
j:
	S = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(S+q)), 0, 4)))
	if e == d {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if A == 5 {
		f = j
		goto c
	}
	if u(A+-3) < 2 {
		f = j
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if T == 5 {
		f = j
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+l)), 0, 1))))
	if V != 0 {
		f = j
		goto c
	}
	W = Fn21350(m, d, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	Y = *I(p.Add(a, v(u(l0))+8))
	f = Y
c:
	C = l + 1
	if u(C) < u(f) {
		q = q + 4
		j = f
		l = C
		goto j
	}
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	r = Z
f:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+h)), 0, 1))))
	if ai != 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aj != 5 {
		goto m
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = ak + 1
d:
	O = h + 1
	P = *I(p.Add(a, v(u(l0))+8))
	if u(O) < u(P) {
		y = P
		h = O
		goto i
	}
	g = 0
b:
	m.G0 = c + 64
	return g
l:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	if aa != 1 {
		goto g
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if ab != 0 {
		goto n
	}
	ac = *I(p.Add(a, v(u(e))+64))
	F = ac
o:
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = af - F
	G = *I(p.Add(a, v(u(l4))+4))
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G+l)), 0, 1))) = b(ag)
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ah + -1
	r = G
	goto f
a:
	return 0
g:
	E = *I(p.Add(a, v(u(l4))+4))
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E+h)), 0, 1))) = b(ae)
	r = E
	goto f
n:
	ad = *I(p.Add(a, v(u(d))+64))
	D = *I(p.Add(a, v(u(e))+64))
	if u(D) <= u(ad) {
		F = D
		goto o
	}
	goto g
m:
	al = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = al + 1
	am = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, u(l2))) = am + H
	if H == 0 {
		goto d
	}
	s = 0
	n = s
	t = s
	J = s
p:
	an = *I(p.Add(a, v(u(d))+60))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(an+t)), 0, 4)))
	if l5&281474976710656 != 0 {
		goto h
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ao&1 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 141588
	Fn52178(m, 1178, 0, c+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = 1
	goto b
h:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if aq != 1 {
		w = n
		goto e
	}
	K = *I(p.Add(a, v(u(o))+12))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 652, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		w = n
		goto e
	}
	if n == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 36254
	Fn52178(m, 1235, 0, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = 1
	goto b
e:
	N = J + 1
	az = *I(p.Add(a, v(u(d))+64))
	if u(N) < u(az) {
		n = w
		t = t + 4
		J = N
		goto p
	}
	goto d
q:
	if l5&36028797018963968 != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 141690
	Fn52178(m, 1178, 0, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = 1
	goto b
r:
	L = 1
	ax = i(*B(p.Add(a, v(u(o))+1)))
	if ax != L {
		w = L
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 234929
	*I(p.Add(a, v(u(c))+16)) = 36747
	Fn52178(m, 1221, 0, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = 1
	goto b
}
func Fn27088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, Y, q, Z, r, s, aa, ab, ac, d, t, k, l, ad, w i
	var x, ae, af, ag, y, z, A, ah, ai, aj, ak, al, am, C, D, E i
	var F, an, e, ao, G, ap, aq, ar, as, K, L, f, at, au, N, av i
	var g, aw, ax, ay, az, O, P, Q, R, aA, aB, aC, aD, aE, aF, S i
	var aG, T, V, aH, aI, aJ, aK, aL, aM, c i
	var n, o, W, aN j
	_ = ar
	X = m.G0
	b = X - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 1))))
	if Y&66 == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+1936))
	if q == 999999 {
		goto e
	}
	if 80015 < u(q) {
		goto c
	}
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if Z != 0 {
		goto f
	}
	c = 0
b:
	m.G0 = b + 64
	return c
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if s == 0 {
		goto g
	}
	aa = *I(p.Add(a, v(u(l3))+100))
	d = aa
	t = s << 2
	k = 0
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if ad != 0 {
		y = k
		z = l
		goto i
	}
	w = 1
	x = k + w
	ae = Fn27089(m, l0, l2, x, l, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		c = w
		goto b
	}
	ag = *I(p.Add(a, u(d)))
	y = x
	z = ag
i:
	A = 1
	ah = Fn27191(m, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		c = A
		goto b
	}
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = Fn27012(m, l0, l1, ak, b+56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = A
		goto b
	}
	C = t + -4
	if C != 0 {
		d = d + 4
		t = C
		k = y
		goto h
	}
	D = *I(p.Add(a, v(u(l3))+100))
	E = *I(p.Add(a, v(u(l3))+104))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = o
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 2))) = h(F)
	*J(p.Add(a, v(u(b))+24)) = o
	an = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+52)) = an
	if E == F {
		goto d
	}
	e = D
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	W = 4294967616
	*J(p.Add(a, v(u(b))+16)) = W
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = W
	ar = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, G, b+8, 2, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+28))
	L = *I(p.Add(a, v(u(b))+32))
	if K == L {
		goto k
	}
	f = K
l:
	at = *I(p.Add(a, v(u(b))+24))
	au = *I(p.Add(a, v(u(b))+44))
	N = 2
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at+au<<(uint(N)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(av+f&255<<(uint(N)%32))), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 116, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 1 {
		goto m
	}
	O = l3 + 112
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if Q == 0 {
		goto o
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, R, aA, aB)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		O = P
		goto n
	}
m:
	S = f + 1
	if S != L {
		f = S
		goto l
	}
k:
	aG = *I(p.Add(a, v(u(b))+36))
	T = i(u(aG) >> 1)
	*I(p.Add(a, v(u(b))+32)) = T
	*I(p.Add(a, v(u(b))+28)) = T
	V = e + 4
	if V != D+E<<2 {
		e = V
		goto j
	}
d:
	aN = j(*U(p.Add(a, v(u(l0))+1500)))
	aH = Fn15020(m, l0+776, b+56, aN)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = aH
	goto b
f:
	r = 0
	*I(p.Add(a, v(u(l3))+104)) = r
	c = r
	goto b
o:
	aJ = *I(p.Add(a, u(e)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4)))
	*I(p.Add(a, v(u(b))+4)) = aL
	*I(p.Add(a, u(b))) = aK
	Fn52178(m, 3820, 0, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = 1
	goto b
g:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = n
	ab = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 2))) = h(ab)
	*J(p.Add(a, v(u(b))+24)) = n
	ac = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+52)) = ac
	goto d
a:
	return 0
}
func Fn27254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, e, y, f, z, g, A, C, d, D, E, F, G, H, K i
	var h, L, N, O, P, c, k, Q, R, T, U, V, W, l, X, Y i
	var Z, aa, ab, ac, ad, ae, n, o, af, ag, ah, q, ai, aj, ak, al i
	var r, am, an, s, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var t, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, aN i
	var aO, aP, aQ j
	_, _, _, _ = V, aq, at, aE
	x = m.G0
	b = x - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y == 0 {
		goto d
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	Fn20658(m, b+32, l1, 1, f, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	g = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if g == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		goto g
	}
	Fn20658(m, b+16, l1, 0, 145937, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	d = 0
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(d) < u(D) {
		goto j
	}
	E = i(*B(p.Add(a, v(u(b))+16)))
	if E&1 == 0 {
		goto k
	}
	F = *I(p.Add(a, v(u(b))+20))
	G = *I(p.Add(a, v(u(b))+24))
	H = i(*B(p.Add(a, v(u(b))+18)))
	K = i(*B(p.Add(a, v(u(b))+17)))
	if K != 0 {
		goto l
	}
	h = 2
m:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 10214465, 1))))
	Fn20663(m, F, G, H, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
k:
	aG = i(*B(p.Add(a, v(u(b))+32)))
	if aG&1 == 0 {
		goto d
	}
	aH = *I(p.Add(a, v(u(b))+36))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	aJ = i(*B(p.Add(a, v(u(b))+34)))
	aK = i(*B(p.Add(a, v(u(b))+33)))
	if aK != 0 {
		goto o
	}
	w = 2
p:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 10214465, 1))))
	Fn20663(m, aH, aI, aJ, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto q
	}
d:
	m.G0 = b + 48
	return
c:
	return
a:
	aD = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = Fn10058(m, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto c
j:
	P = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	c = P + d*72
	k = *I(p.Add(a, u(l1)))
	if k == 0 {
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if Q == 0 {
		goto e
	}
	Fn20658(m, b, l1, 1, 0, 128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	T = i(*B(p.Add(a, u(b))))
	if T&1 == 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	V = Fn20670(m, b, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if l == 26 {
		n = 1016849
		goto r
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 100, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 160, 4)))
	aa = *I(p.Add(a, v(u(c))+16))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+aa*112)), 52, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+l*24)), 0, 4)))
	ad = Fn11142(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	n = ad
r:
	o = Fn21535(m, b, 451365, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ag != 1 {
		goto h
	}
	ah = *I(p.Add(a, v(u(c))+4))
	q = Fn20669(m, o, 136071, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aj != 1 {
		goto h
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	r = al << 3
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 10214256, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 10214260, 4)))
	s = 0
	Fn20661(m, ak, 347655, am, an, s, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
h:
	av = i(*B(p.Add(a, u(b))))
	if av&1 == 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, v(u(b))+8))
	ay = i(*B(p.Add(a, v(u(b))+2)))
	az = i(*B(p.Add(a, v(u(b))+1)))
	if az != 0 {
		goto t
	}
	t = 2
u:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 10214465, 1))))
	Fn20663(m, aw, ax, ay, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto v
	}
s:
	d = d + 1
	goto i
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = 3
	goto m
f:
	as = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn10058(m, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
b:
	ap = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn10058(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto f
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = 3
	goto u
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	w = 3
	goto p
}
func Fn27490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, k, n, C, o, D, E, q, F, r, G, K, s, t, L i
	var l, N, w, O, x, P, Q, y, R, S, e, T, V, W, X, Y i
	var Z, aa, ab, ac, ad, d, ae, af, z, ag, f i
	var g, ah, ai, aj, ak, al j
	_, _, _, _ = Q, V, Z, ad
	A = m.G0
	c = A - 1216
	m.G0 = c
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 2))))
	base.MemoryCopy(m, c+16, l1, i(252))
	n = l1 + 252
	base.MemoryCopy(m, c+268, n, i(128))
	C = *I(p.Add(a, v(u(l1))+380))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = C
	o = *I(p.Add(a, v(u(l1))+388))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4))) = o
	D = i(*B(p.Add(a, v(u(l1))+392)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 1))) = b(D)
	E = *I(p.Add(a, v(u(l1))+384))
	if o != 0 {
		goto c
	}
	q = c + 396
d:
	*I(p.Add(a, v(u(c))+400)) = q
	base.MemoryCopy(m, c+416, l1+400, i(210))
	F = *I(p.Add(a, v(u(l1))+612))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = F
	r = *I(p.Add(a, v(u(l1))+620))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 4))) = r
	G = i(*H(p.Add(a, v(u(l1))+624)))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 2))) = h(G)
	K = *I(p.Add(a, v(u(l1))+616))
	if r != 0 {
		goto e
	}
	s = c + 628
f:
	*I(p.Add(a, v(u(c))+632)) = s
	base.MemoryFill(m, c+668, i(0), i(389))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 654, 1))))
	if u(t+-5) < 4 {
		goto g
	}
	if t != 15 {
		l = k
		goto h
	}
g:
	L = i(*H(p.Add(a, v(u(l1))+652)))
	l = (k + L + 1) & 65535
h:
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, c+670, l1+654, l)
i:
	base.MemoryCopy(m, c+1068, l1+1052, i(144))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+644)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+652)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+660)), 0, 8))) = g
	N = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+668)), 0, 2))) = h(N)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1060, 8))) = g
	w = 17903192
	O = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if O&15 != 0 {
		goto j
	}
	x = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if P == x {
		goto k
	}
j:
	Q = Fn9547(m, w, 0)
	a = m.M
k:
	y = 1
	R = *I(p.Add(a, v(u(l1))+12))
	S = *I(p.Add(a, v(u(l1))+16))
	e = Fn23903(m, l0, R, S, l1+655, k+-1, y, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
	V = Fn9550(m, 17903192)
	a = m.M
	f = y
b:
	m.G0 = c + 1216
	return f
c:
	q = E
	goto d
e:
	s = K
	goto f
l:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 479, 1))))
	if W != 0 {
		goto m
	}
	ah = *J(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+8)) = 765051
	*J(p.Add(a, u(c))) = ah
	Fn52178(m, 1347, 0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn23910(m, e)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = Fn9550(m, 17903192)
		a = m.M
		f = 1
		goto b
	}
a:
	return 0
m:
	aa = Fn27492(m, l0, e, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn23910(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9550(m, 17903192)
	a = m.M
	if aa != 0 {
		f = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 4)))
	if ae != 0 {
		goto n
	}
	ai = *J(p.Add(a, v(u(c))+276))
	*J(p.Add(a, v(u(l1))+260)) = ai
	aj = *J(p.Add(a, v(u(c))+268))
	*J(p.Add(a, v(u(l1))+252)) = aj
	*I(p.Add(a, v(u(d))+328)) = n
n:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1020, 1))))
	if af != 0 {
		goto o
	}
	ak = *J(p.Add(a, v(u(c))+424))
	*B(p.Add(a, v(u(d))+1020)) = b(ak)
o:
	z = 0
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1153, 1))))
	if ag != 2 {
		f = z
		goto b
	}
	al = *J(p.Add(a, v(u(c))+432))
	*B(p.Add(a, v(u(d))+1153)) = b(base.B2i32(al != 0))
	f = z
	goto b
}
func Fn27510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, b, d, g, s, t, h, w, x, k, y, z, A, B, C i
	var D, E, F, G, l, H, K, L, N, O, P, Q, R, T, U, V i
	var W, n, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, q, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, f i
	var aH, aI, aJ, aK j
	_, _, _, _, _, _ = s, w, y, H, X, at
	e = 0
	r = m.G0
	b = r - 96
	m.G0 = b
	if l0 == e {
		f = e
		goto b
	}
	if l1 == 0 {
		f = e
		goto b
	}
	base.MemoryFill(m, b+60, i(0), i(36))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	if d == g {
		goto c
	}
	s = Fn9696(m, b+60, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = b + 72
	w = Fn9696(m, h, d+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = b + 84
	y = Fn9696(m, k, d+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 71, 1))))
	if A < 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = B
	aH = *J(p.Add(a, v(u(b))+60))
	*J(p.Add(a, v(u(b))+48)) = aH
e:
	F = *I(p.Add(a, v(u(b))+48))
	G = i(*S(p.Add(a, v(u(b))+59)))
	if G < 0 {
		goto f
	}
	l = b + 48
g:
	*I(p.Add(a, v(u(b))+32)) = l
	H = Fn9423(m, l1, 65, 202486, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+48))
	O = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if P < 0 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = Q
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(b))+48)) = aI
j:
	V = *I(p.Add(a, v(u(b))+48))
	W = i(*S(p.Add(a, v(u(b))+59)))
	if W < 0 {
		goto k
	}
	n = b + 48
l:
	*I(p.Add(a, v(u(b))+16)) = n
	o = 65
	X = Fn9423(m, l1+o, o, 202486, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < Z {
		goto m
	}
	aa = *I(p.Add(a, v(u(b))+48))
	ab = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
m:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 95, 1))))
	if ac < 0 {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = ad
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(b))+48)) = aJ
o:
	ar = *I(p.Add(a, v(u(b))+48))
	as = i(*S(p.Add(a, v(u(b))+59)))
	if as < 0 {
		goto p
	}
	q = b + 48
q:
	*I(p.Add(a, u(b))) = q
	at = Fn9423(m, l1+130, 513, 202486, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto r
	}
	av = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < av {
		goto s
	}
	aw = *I(p.Add(a, v(u(b))+48))
	ax = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
s:
	ay = i(*S(p.Add(a, v(u(b))+95)))
	if -1 < ay {
		goto c
	}
	az = *I(p.Add(a, v(u(b))+84))
	aA = *I(p.Add(a, v(u(b))+92))
	Fn9018(m, az, aA&2147483647)
	a = m.M
c:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < aB {
		goto t
	}
	aC = *I(p.Add(a, v(u(b))+72))
	aD = *I(p.Add(a, v(u(b))+80))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
t:
	aE = i(*S(p.Add(a, v(u(b))+71)))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, v(u(b))+60))
	aG = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
u:
	f = base.B2i32(d != g)
b:
	m.G0 = b + 96
	return f
a:
	ah = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 60
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ai {
		goto v
	}
	aj = *I(p.Add(a, v(u(c))+24))
	ak = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
v:
	al = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < al {
		goto w
	}
	am = *I(p.Add(a, v(u(c))+12))
	an = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, am, an&2147483647)
	a = m.M
w:
	ao = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ao {
		goto x
	}
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
r:
	return 0
d:
	C = *I(p.Add(a, v(u(b))+60))
	D = *I(p.Add(a, v(u(b))+64))
	Fn7948(m, b+48, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	l = F
	goto g
i:
	R = *I(p.Add(a, v(u(b))+72))
	T = *I(p.Add(a, v(u(b))+76))
	Fn7948(m, b+48, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
k:
	n = V
	goto l
n:
	ae = *I(p.Add(a, v(u(b))+84))
	af = *I(p.Add(a, v(u(b))+88))
	Fn7948(m, b+48, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto o
p:
	q = ar
	goto q
}
func Fn29084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, c, n, o, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, K, L, e, N, O, P, Q, R, S, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var f, aC, g, aD, h, aE i
	var k, aF, aG, aH, aI, aJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s, x, D, F, H, P, aa, ac, af, ai, ak, am, ap, au, ay
	d = 0
	l = m.G0
	c = l - 192
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 160
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	if k == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	q = Fn29053(m, c+12, o, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	g = -6
e:
	aD = i(*B(p.Add(a, v(u(c))+28)))
	if aD != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	aE = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aE)
	a = m.M
f:
	m.G0 = c + 192
	return g
g:
	g = 0
	goto e
a:
	aA = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aB != 1 {
		goto h
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	aC = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aC)
	a = m.M
h:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	return 0
c:
	s = Fn28764(m, l2, 1534354, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn26877(m, l1, l2, l0+156, l0+164)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28764(m, l2, 1529666, 6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+52))
	A = *I(p.Add(a, v(u(l0))+56))
	Fn26873(m, l1, l2, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aF = *J(p.Add(a, v(u(l0))+128))
	if aF == 0 {
		goto i
	}
	D = Fn28764(m, l2, 1529204, 19)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn28763(m, l2, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9813(m, l2, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	e = L << 3
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 10820320, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 10820324, 4)))
	P = Fn28764(m, l2, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(l0))+120)))
	if R != 0 {
		goto j
	}
	S = *I(p.Add(a, v(u(l0))+68))
	aG = *J(p.Add(a, v(u(l0))+104))
	Fn29085(m, l2, S, aG, 792468, 6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	U = i(*B(p.Add(a, v(u(l0))+121)))
	if U != 0 {
		goto d
	}
	V = *I(p.Add(a, v(u(l0))+68))
	aH = *J(p.Add(a, v(u(l0))+112))
	Fn29085(m, l2, V, aH, 807485, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Z = *I(p.Add(a, v(u(l0))+72))
	if Z != 1 {
		goto k
	}
	aa = Fn28764(m, l2, 1533630, 28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	ae = *I(p.Add(a, v(u(l0))+76))
	switch ae + -1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	am = Fn28764(m, l2, 941584, 7)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if ao == 0 {
		goto o
	}
	ap = Fn28764(m, l2, 1529688, 9)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+172))
	as = *I(p.Add(a, v(u(l0))+176))
	Fn28103(m, l2, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
o:
	au = Fn28764(m, l2, 1531706, 4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+148))
	ax = *I(p.Add(a, v(u(l0))+152))
	ay = Fn28764(m, l2, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
i:
	X = *I(p.Add(a, v(u(l0))+68))
	aI = *J(p.Add(a, v(u(l0))+96))
	Fn29085(m, l2, X, aI, 789621, 14)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
k:
	ac = Fn28764(m, l2, 1533659, 24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1968, 4)))
	if 1 < u(ah+-1) {
		goto p
	}
	ai = Fn28764(m, l2, 911952, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	af = Fn28764(m, l2, 941722, 6)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	ak = Fn28764(m, l2, 1015086, 18)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn29785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, E, F, ag, ah, ai, e, o, q, G, H, K, f, L, aj i
	var ak, N, l, O, al, r, s, am, an, P, ao, c, Q, R, S, T i
	var h, n, U, t, w, V, W, k, ap, aq, x, g, X, Y, Z, aa i
	var y, z, A, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var ab, ac, aF, B, aG, C, ad, ae d
	af = m.G0
	b = af - 32
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ag = base.I32_div_s(E-F, i(-24))
	if u(ag) < 2 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = F + -40
	o = 1
e:
	if e+16 != E {
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	H = 5
	K = ai - ah
	if u((q-G)>>(uint(H)%32)) <= u(K>>(uint(H)%32)+1) {
		goto a
	}
	f = G + K
	L = 0
	aj = Fn29788(m, q+-16, f+16)
	a = m.M
	if aj == L {
		N = L
		goto g
	}
	ak = Fn29788(m, q+-8, f+24)
	a = m.M
	N = ak
g:
	if N == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	O = -32
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aw
	al = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = al + O
a:
	m.G0 = b + 32
	return
h:
	Fn9770(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn29787(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ab
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ac
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	B = base.F64_sub(aF, ab)
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	C = base.F64_sub(aG, ac)
	ad = base.F64_add(base.F64_mul(B, B), base.F64_mul(C, C))
	if base.F64_gt(ad, d(0)) == 0 {
		A = o
		goto c
	}
	ae = base.F64_sqrt(ad)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = base.F64_div(C, ae)
	*D(p.Add(a, v(u(b))+16)) = base.F64_div(B, ae)
	r = *I(p.Add(a, v(u(l0))+4))
	if o&1 != 0 {
		c = r
		goto j
	}
	s = 0
	am = Fn29788(m, r+-16, b+16)
	a = m.M
	if am == s {
		P = s
		goto k
	}
	an = Fn29788(m, r+-8, b+24)
	a = m.M
	P = an
k:
	if P != 0 {
		A = s
		goto c
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	c = ao
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(Q) <= u(c) {
		goto l
	}
	ax = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ax
	R = 24
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 8))) = ay
	S = 16
	az = *J(p.Add(a, base.MemoryEA(m, v(u(b+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 8))) = az
	T = 8
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(b+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8))) = aA
	z = c + 32
d:
	*I(p.Add(a, v(u(l0))+4)) = z
	A = 0
c:
	e = e + -24
	o = A
	goto e
l:
	h = *I(p.Add(a, u(l0)))
	n = c - h
	U = n >> 5
	t = U + 1
	if 134217728 <= u(t) {
		goto i
	}
	w = Q - h
	V = w >> 4
	if u(t) < u(V) {
		goto m
	}
	W = t
n:
	if u(w) < 2147483616 {
		goto o
	}
	k = 134217727
p:
	if k != 0 {
		goto q
	}
	x = 0
r:
	g = x + n
	aB = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aB
	X = 24
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+X)), 0, 8))) = aC
	Y = 16
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(b+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Y)), 0, 8))) = aD
	Z = 8
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(b+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Z)), 0, 8))) = aE
	aa = g - U<<5
	if n == 0 {
		goto s
	}
	base.MemoryCopy(m, aa, h, n)
s:
	*I(p.Add(a, v(u(l0))+8)) = x + k<<5
	y = g + 32
	*I(p.Add(a, v(u(l0))+4)) = y
	*I(p.Add(a, u(l0))) = aa
	if h == 0 {
		z = y
		goto d
	}
	Fn9018(m, h, w)
	a = m.M
	z = y
	goto d
q:
	if 134217728 <= u(k) {
		goto h
	}
	ap = Fn9012(m, k<<5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	x = ap
	goto r
m:
	W = V
	goto n
o:
	k = W
	goto p
b:
	return
}
func Fn29816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d6, t, a3, a4, ad, f, ae, af, x, y, h, c, W, ag, aA, a5 i
	var a6, d7, z, d8, d9, a7, a8, a9, ba, bb, A, C, ea, bc, eb, bd i
	var be, bf, ec, bg, bh, bi, ah, bj, bk, bl, bm, ed, bn, bo, bp, X i
	var Y, aB, ee, bq, ef, eg, br, bs, eh, bt, bu, bv, ei, bw, bx, by i
	var Z, aa, ab, aC, ej, bz, ek, bA, bB, el, bC, bD, bE, em, bF, bG i
	var bH, en, bI, bJ, bK, eo, L, bL, K, aD, aE, ep, bM, ai, aj, bN i
	var bO, bP, eq, er, N, bQ, ac, aF, aG, es, bR, O, aH, bS, bT, et i
	var eu, e, ev, bU, ew, bV, bW, bX, ex, bY, bZ, b0, b1, ak, b2, b3 i
	var b4, b5, ey, b6, b7, b8, al, o, ez, b9, eA, ca, cb, cc, eB, cd i
	var ce, cf, am, cg, ch, ci, cj, eC, ck, cl, cm, an, k, eD, cn, eE i
	var co, cp, cq, eF, cr, cs, ct, ao, cu, cv, cw, cx, eG, cy, cz, cA i
	var eH, cB, eI, cC, cD, cE, eJ, cF, cG, cH, ap, cI, cJ, cK, cL, eK i
	var cM, cN, cO, cP, cQ, cR, eL, cS, eM, cT, cU, cV, eN, cW, cX, cY i
	var cZ, aq, c0, c1, c2, c3, eO, c4, c5, c6, c7, c8, eP, E, eQ, eR i
	var c9, eS, l, da, eT, P, eU, db, aI, eV, ar, dc, aJ, eW, dd, de i
	var df, dg, Q, q, dh, di, dj, dk, aK, eX, dl, aL, eY, dm, eZ, n i
	var dn, do, dp, aM, as, e0, dq, aN, e1, at, aO, e2, au, dr, ds, r i
	var R, dt, du, dv, dw, aP, e3, dx, aQ, e4, dy, av, g, e5, e6, S i
	var T, e7, e8, dz, dA, dB, dC, dD, e9, dE, F, aR, dF, aS, aT, aU i
	var aV, aW, fa, dG, aw, ax, dH, dI, dJ, fb, dK, dL, dM, fc, w, dN i
	var s, fd, U, V, fe, ff, dO, dP, dQ, dR, dS, fg, dT, G, aX, dU i
	var aY, aZ, a0, a1, a2, fh, dV, ay, az, dW, dX, dY, fi, dZ, d0, d1 i
	var fj, H, d2, d3, d4, d5 i
	var fk, fl, fm, fn, fo, fp, fq, fr d
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH j
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX j
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd j
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu j
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK j
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 j
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg j
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw j
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM j
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 j
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij j
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz j
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP j
	var iQ, iR, iS, iT, iU, iV, iW, iX j
	_, _, _, _, _, _ = ef, eu, e9, fc, fg, fj
	d6 = m.G0
	t = d6 - 32
	m.G0 = t
	a3 = t + 16
	a4 = t + 24
	ad = l0
	f = l1
	ae = l3
	af = l4
k:
	x = f + -72
	y = f + -48
	h = f + -24
	c = ad
	W = af
	ag = 1 - ae
u:
	aA = f - c
	a5 = base.I32_div_s(aA, i(24))
	switch a5 {
	case 0, 1:
		goto a
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	default:
	}
	if 575 < aA {
		goto z
	}
	if W&1 == 0 {
		goto A
	}
	eo = m.G0
	L = eo - 32
	m.G0 = L
	if c == f {
		goto m
	}
	bL = L + 16
	K = c
	aD = 0
B:
	aE = K + 24
	if aE == f {
		goto m
	}
	ep = Fn29593(m, aE, K)
	a = m.M
	if ep == 0 {
		goto C
	}
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = gk
	bM = L + 24
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(K+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = gl
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = 10841320
	ai = 0
D:
	aj = K + ai
	bN = aj + 16
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj+40)), 0, 8))) = gm
	bO = aj + 8
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj+32)), 0, 8))) = gn
	if aD == ai {
		goto E
	}
	bP = ai + -24
	eq = Fn29593(m, L+8, bP+K)
	a = m.M
	if eq != 0 {
		ai = bP
		goto D
	}
E:
	gp = *J(p.Add(a, u(bM)))
	*J(p.Add(a, u(bN))) = gp
	gq = *J(p.Add(a, u(bL)))
	*J(p.Add(a, u(bO))) = gq
C:
	K = aE
	aD = aD + -24
	goto B
F:
	m.G0 = t + 32
	return
a:
	goto F
G:
	dm = t + 12
	eZ = m.G0
	n = eZ - 48
	m.G0 = n
	dn = 16
	is = *J(p.Add(a, base.MemoryEA(m, v(u(c+dn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+dn)), 0, 8))) = is
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10841320
	it = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = it
	do = 8
	dp = 0
H:
	aM = dp + 24
	as = aM + c
	e0 = Fn29593(m, as, n)
	a = m.M
	if e0 != 0 {
		dp = aM
		goto H
	}
	if aM == 24 {
		goto I
	}
	dq = f
J:
	aN = dq + -24
	e1 = Fn29593(m, aN, n)
	a = m.M
	if e1 == 0 {
		dq = aN
		goto J
	}
	au = aN
n:
	dr = n + 32
	ds = n + 40
	r = as
	R = au
K:
	if u(R) <= u(r) {
		goto L
	}
	iu = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 8))) = iu
	dt = 16
	du = r + dt
	iv = *J(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 8))) = iv
	dv = R + dt
	iw = *J(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 8)))
	*J(p.Add(a, u(du))) = iw
	ix = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*J(p.Add(a, v(u(r))+8)) = ix
	iy = *J(p.Add(a, u(ds)))
	*J(p.Add(a, u(dv))) = iy
	iz = *J(p.Add(a, u(dr)))
	*J(p.Add(a, v(u(R))+8)) = iz
	dw = r
M:
	aP = dw + 24
	e3 = Fn29593(m, aP, n)
	a = m.M
	if e3 != 0 {
		dw = aP
		goto M
	}
	dx = R
N:
	aQ = dx + -24
	e4 = Fn29593(m, aQ, n)
	a = m.M
	if e4 == 0 {
		dx = aQ
		goto N
	}
	r = aP
	R = aQ
	goto K
y:
	Z = c + 24
	aa = c + 48
	ab = c + 72
	aC = f + -24
	ej = m.G0
	bz = ej - 80
	m.G0 = bz
	Fn29818(m, c, Z, aa, ab, l2)
	a = m.M
	ek = Fn29593(m, aC, ab)
	a = m.M
	if ek == 0 {
		goto j
	}
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	f5 = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	*J(p.Add(a, v(u(ab))+8)) = f5
	bA = c + 88
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	bB = f + -8
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	*J(p.Add(a, u(bA))) = f7
	*J(p.Add(a, v(u(aC))+8)) = f4
	*J(p.Add(a, u(bB))) = f6
	el = Fn29593(m, ab, aa)
	a = m.M
	if el == 0 {
		goto j
	}
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	bC = c + 80
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
	*J(p.Add(a, v(u(aa))+8)) = f9
	bD = c + 64
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	bE = c + 88
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	*J(p.Add(a, u(bD))) = gb
	*J(p.Add(a, u(bC))) = f8
	*J(p.Add(a, u(bE))) = ga
	em = Fn29593(m, aa, Z)
	a = m.M
	if em == 0 {
		goto j
	}
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	bF = c + 56
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	*J(p.Add(a, v(u(Z))+8)) = gd
	bG = c + 40
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	bH = c + 64
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8)))
	*J(p.Add(a, u(bG))) = gf
	*J(p.Add(a, u(bF))) = gc
	*J(p.Add(a, u(bH))) = ge
	en = Fn29593(m, Z, c)
	a = m.M
	if en == 0 {
		goto j
	}
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bI = c + 32
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = gh
	bJ = c + 16
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	bK = c + 40
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8)))
	*J(p.Add(a, u(bJ))) = gj
	*J(p.Add(a, u(bI))) = gg
	*J(p.Add(a, u(bK))) = gi
j:
	m.G0 = bz + 80
	goto a
x:
	X = c + 24
	Y = c + 48
	aB = f + -24
	ee = m.G0
	bq = ee - 64
	m.G0 = bq
	ef = Fn29817(m, c, X, Y, l2)
	a = m.M
	eg = Fn29593(m, aB, Y)
	a = m.M
	if eg == 0 {
		goto l
	}
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 8)))
	*J(p.Add(a, v(u(Y))+8)) = fT
	br = c + 64
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	bs = f + -8
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	*J(p.Add(a, u(br))) = fV
	*J(p.Add(a, v(u(aB))+8)) = fS
	*J(p.Add(a, u(bs))) = fU
	eh = Fn29593(m, Y, X)
	a = m.M
	if eh == 0 {
		goto l
	}
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	bt = c + 56
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8)))
	*J(p.Add(a, v(u(X))+8)) = fX
	bu = c + 40
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	bv = c + 64
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	*J(p.Add(a, u(bu))) = fZ
	*J(p.Add(a, u(bt))) = fW
	*J(p.Add(a, u(bv))) = fY
	ei = Fn29593(m, X, c)
	a = m.M
	if ei == 0 {
		goto l
	}
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bw = c + 32
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = f1
	bx = c + 16
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	by = c + 40
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8)))
	*J(p.Add(a, u(bx))) = f3
	*J(p.Add(a, u(bw))) = f0
	*J(p.Add(a, u(by))) = f2
l:
	m.G0 = bq + 64
	goto a
w:
	A = c + 24
	C = f + -24
	ea = m.G0
	bc = ea - 112
	m.G0 = bc
	eb = Fn29593(m, A, c)
	a = m.M
	bd = Fn29593(m, C, A)
	a = m.M
	if eb != 0 {
		goto O
	}
	if bd == 0 {
		goto d
	}
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, v(u(A))+8)) = fz
	be = c + 40
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	bf = f + -8
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	*J(p.Add(a, u(be))) = fB
	*J(p.Add(a, v(u(C))+8)) = fy
	*J(p.Add(a, u(bf))) = fA
	ec = Fn29593(m, A, c)
	a = m.M
	if ec == 0 {
		goto d
	}
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bg = c + 32
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = fD
	bh = c + 16
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	bi = c + 40
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	*J(p.Add(a, u(bh))) = fF
	*J(p.Add(a, u(bg))) = fC
	*J(p.Add(a, u(bi))) = fE
d:
	m.G0 = bc + 112
	goto a
v:
	a6 = f + -24
	d7 = m.G0
	z = d7 - 16
	m.G0 = z
	fk = *D(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = fk
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(z))) = fl
	d8 = Fn29370(m, z+8, z)
	a = m.M
	if d8 == 0 {
		goto P
	}
	d9 = Fn29595(m, a6, c)
	a = m.M
	a7 = d9
Q:
	m.G0 = z + 16
	if a7 == 0 {
		goto a
	}
	a8 = t + 24
	a9 = c + 16
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = fs
	ft = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = ft
	ba = f + -16
	bb = f + -8
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	*J(p.Add(a, u(a9))) = fu
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = fv
	fw = *J(p.Add(a, u(a8)))
	*J(p.Add(a, u(bb))) = fw
	fx = *J(p.Add(a, v(u(t))+16))
	*J(p.Add(a, u(ba))) = fx
	goto a
P:
	fm = *D(p.Add(a, v(u(z))+8))
	fn = *D(p.Add(a, u(z)))
	a7 = base.F64_lt(fm, fn)
	goto Q
O:
	ah = c + 8
	if bd != 0 {
		fG = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
		fH = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
		*J(p.Add(a, u(ah))) = fH
		bj = c + 16
		fI = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
		bk = f + -8
		fJ = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
		*J(p.Add(a, u(bj))) = fJ
		*J(p.Add(a, v(u(C))+8)) = fG
		*J(p.Add(a, u(bk))) = fI
		goto d
	}
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, u(ah))) = fL
	bl = c + 16
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	bm = c + 40
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	*J(p.Add(a, u(bl))) = fN
	*J(p.Add(a, v(u(A))+8)) = fK
	*J(p.Add(a, u(bm))) = fM
	ed = Fn29593(m, C, A)
	a = m.M
	if ed == 0 {
		goto d
	}
	bn = c + 32
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8)))
	fP = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, u(bn))) = fP
	bo = c + 40
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8)))
	bp = f + -8
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8)))
	*J(p.Add(a, u(bo))) = fR
	*J(p.Add(a, v(u(C))+8)) = fO
	*J(p.Add(a, u(bp))) = fQ
	goto d
z:
	if ag != 1 {
		goto R
	}
	if c == f {
		goto S
	}
	eu = Fn29826(m, c, f, f, l2)
	a = m.M
S:
	goto a
A:
	er = m.G0
	N = er - 32
	m.G0 = N
	if c == f {
		goto o
	}
	bQ = N + 16
	ac = c
	aF = c + 32
T:
	aG = ac + 24
	if aG == f {
		goto o
	}
	es = Fn29593(m, aG, ac)
	a = m.M
	if es == 0 {
		goto U
	}
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = gr
	bR = N + 24
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(ac+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8))) = gs
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = 10841320
	O = aF
V:
	aH = O + -24
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = gt
	bS = 8
	bT = O + -16
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+bS)), 0, 8))) = gu
	et = Fn29593(m, N+bS, O+-56)
	a = m.M
	if et != 0 {
		O = aH
		goto V
	}
	gv = *J(p.Add(a, u(bQ)))
	*J(p.Add(a, u(aH))) = gv
	gw = *J(p.Add(a, u(bR)))
	*J(p.Add(a, u(bT))) = gw
U:
	ac = aG
	aF = aF + 24
	goto T
m:
	m.G0 = L + 32
	goto a
o:
	m.G0 = N + 32
	goto a
R:
	e = c + i(u(a5)>>1)*24
	if u(aA) < 3073 {
		goto W
	}
	ev = m.G0
	bU = ev - 112
	m.G0 = bU
	ew = Fn29593(m, e, c)
	a = m.M
	bV = Fn29593(m, h, e)
	a = m.M
	if ew != 0 {
		goto X
	}
	if bV == 0 {
		goto e
	}
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = gy
	bW = e + 16
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 8)))
	bX = f + -8
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8)))
	*J(p.Add(a, u(bW))) = gA
	*J(p.Add(a, v(u(h))+8)) = gx
	*J(p.Add(a, u(bX))) = gz
	ex = Fn29593(m, e, c)
	a = m.M
	if ex == 0 {
		goto e
	}
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	bY = e + 8
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = gC
	bZ = 16
	b0 = c + bZ
	gD = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8)))
	b1 = e + bZ
	gE = *J(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 8)))
	*J(p.Add(a, u(b0))) = gE
	*J(p.Add(a, u(bY))) = gB
	*J(p.Add(a, u(b1))) = gD
e:
	m.G0 = bU + 112
	al = c + 24
	o = e + -24
	ez = m.G0
	b9 = ez - 112
	m.G0 = b9
	eA = Fn29593(m, o, al)
	a = m.M
	ca = Fn29593(m, y, o)
	a = m.M
	if eA != 0 {
		goto Y
	}
	if ca == 0 {
		goto f
	}
	gR = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	gS = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = gS
	cb = e + -8
	gT = *J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8)))
	cc = f + -32
	gU = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	*J(p.Add(a, u(cb))) = gU
	*J(p.Add(a, v(u(y))+8)) = gR
	*J(p.Add(a, u(cc))) = gT
	eB = Fn29593(m, o, al)
	a = m.M
	if eB == 0 {
		goto f
	}
	gV = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	cd = e + -16
	gW = *J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8)))
	*J(p.Add(a, v(u(al))+8)) = gW
	ce = c + 40
	gX = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8)))
	cf = e + -8
	gY = *J(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 8)))
	*J(p.Add(a, u(ce))) = gY
	*J(p.Add(a, u(cd))) = gV
	*J(p.Add(a, u(cf))) = gX
f:
	m.G0 = b9 + 112
	an = c + 48
	k = e + 24
	eD = m.G0
	cn = eD - 112
	m.G0 = cn
	eE = Fn29593(m, k, an)
	a = m.M
	co = Fn29593(m, x, k)
	a = m.M
	if eE != 0 {
		goto Z
	}
	if co == 0 {
		goto g
	}
	hb = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	hc = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, v(u(k))+8)) = hc
	cp = e + 40
	hd = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	cq = f + -56
	he = *J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8)))
	*J(p.Add(a, u(cp))) = he
	*J(p.Add(a, v(u(x))+8)) = hb
	*J(p.Add(a, u(cq))) = hd
	eF = Fn29593(m, k, an)
	a = m.M
	if eF == 0 {
		goto g
	}
	hf = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	cr = e + 32
	hg = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	*J(p.Add(a, v(u(an))+8)) = hg
	cs = c + 64
	hh = *J(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 8)))
	ct = e + 40
	hi = *J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8)))
	*J(p.Add(a, u(cs))) = hi
	*J(p.Add(a, u(cr))) = hf
	*J(p.Add(a, u(ct))) = hh
g:
	m.G0 = cn + 112
	eH = m.G0
	cB = eH - 112
	m.G0 = cB
	eI = Fn29593(m, e, o)
	a = m.M
	cC = Fn29593(m, k, e)
	a = m.M
	if eI != 0 {
		goto aa
	}
	if cC == 0 {
		goto h
	}
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = hw
	cD = e + 16
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 8)))
	cE = e + 40
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8)))
	*J(p.Add(a, u(cD))) = hy
	*J(p.Add(a, v(u(k))+8)) = hv
	*J(p.Add(a, u(cE))) = hx
	eJ = Fn29593(m, e, o)
	a = m.M
	if eJ == 0 {
		goto h
	}
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	cF = e + 8
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 8)))
	*J(p.Add(a, v(u(o))+8)) = hA
	cG = e + -8
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 8)))
	cH = e + 16
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 8)))
	*J(p.Add(a, u(cG))) = hC
	*J(p.Add(a, u(cF))) = hz
	*J(p.Add(a, u(cH))) = hB
h:
	m.G0 = cB + 112
	cP = 16
	cQ = c + cP
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = hQ
	cR = e + cP
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 8)))
	*J(p.Add(a, u(cQ))) = hR
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = hS
	hT = *J(p.Add(a, u(a4)))
	*J(p.Add(a, u(cR))) = hT
	hU = *J(p.Add(a, u(a3)))
	*J(p.Add(a, v(u(e))+8)) = hU
ab:
	c7 = W & 1
	if c7 != 0 {
		goto p
	}
	c8 = c + -24
	eP = m.G0
	E = eP - 16
	m.G0 = E
	fo = *D(p.Add(a, base.MemoryEA(m, v(u(c8)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = fo
	fp = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(E))) = fp
	eQ = Fn29370(m, E+8, E)
	a = m.M
	if eQ == 0 {
		goto ac
	}
	eR = Fn29595(m, c8, c)
	a = m.M
	c9 = eR
ad:
	m.G0 = E + 16
	if c9 != 0 {
		goto p
	}
	eS = m.G0
	l = eS - 48
	m.G0 = l
	da = 16
	ig = *J(p.Add(a, base.MemoryEA(m, v(u(c+da)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+da)), 0, 8))) = ig
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 10841320
	ih = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = ih
	eT = Fn29593(m, l, f+-24)
	a = m.M
	if eT != 0 {
		goto ae
	}
	P = c + 24
af:
	if u(f) <= u(P) {
		ar = P
		goto q
	}
	eU = Fn29593(m, l, P)
	a = m.M
	if eU == 0 {
		P = P + 24
		goto af
	}
	ar = P
q:
	if u(f) <= u(ar) {
		dd = f
		goto ag
	}
	dc = f
ah:
	aJ = dc + -24
	eW = Fn29593(m, l, aJ)
	a = m.M
	if eW != 0 {
		dc = aJ
		goto ah
	}
	dd = aJ
ag:
	de = 8
	df = l + 32
	dg = l + 40
	Q = dd
	q = ar
ai:
	if u(Q) <= u(q) {
		goto aj
	}
	ii = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 8))) = ii
	dh = 16
	di = q + dh
	ij = *J(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 8))) = ij
	dj = Q + dh
	ik = *J(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 8)))
	*J(p.Add(a, u(di))) = ik
	il = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*J(p.Add(a, v(u(q))+8)) = il
	im = *J(p.Add(a, u(dg)))
	*J(p.Add(a, u(dj))) = im
	in = *J(p.Add(a, u(df)))
	*J(p.Add(a, v(u(Q))+8)) = in
	dk = q
ak:
	aK = dk + 24
	eX = Fn29593(m, l, aK)
	a = m.M
	if eX == 0 {
		dk = aK
		goto ak
	}
	dl = Q
al:
	aL = dl + -24
	eY = Fn29593(m, l, aL)
	a = m.M
	if eY != 0 {
		dl = aL
		goto al
	}
	Q = aL
	q = aK
	goto ai
W:
	eL = m.G0
	cS = eL - 112
	m.G0 = cS
	eM = Fn29593(m, c, e)
	a = m.M
	cT = Fn29593(m, h, c)
	a = m.M
	if eM != 0 {
		goto am
	}
	if cT == 0 {
		goto i
	}
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = hW
	cU = c + 16
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 8)))
	cV = f + -8
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 8)))
	*J(p.Add(a, u(cU))) = hY
	*J(p.Add(a, v(u(h))+8)) = hV
	*J(p.Add(a, u(cV))) = hX
	eN = Fn29593(m, c, e)
	a = m.M
	if eN == 0 {
		goto i
	}
	hZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	cW = c + 8
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 8)))
	*J(p.Add(a, v(u(e))+8)) = h0
	cX = 16
	cY = e + cX
	h1 = *J(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 8)))
	cZ = c + cX
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 8)))
	*J(p.Add(a, u(cY))) = h2
	*J(p.Add(a, u(cW))) = hZ
	*J(p.Add(a, u(cZ))) = h1
i:
	m.G0 = cS + 112
	goto ab
X:
	ak = c + 8
	if bV != 0 {
		gF = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
		gG = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		*J(p.Add(a, u(ak))) = gG
		b2 = c + 16
		gH = *J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8)))
		b3 = f + -8
		gI = *J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8)))
		*J(p.Add(a, u(b2))) = gI
		*J(p.Add(a, v(u(h))+8)) = gF
		*J(p.Add(a, u(b3))) = gH
		goto e
	}
	gJ = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	gK = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(ak))) = gK
	d2 = 16
	b4 = c + d2
	gL = *J(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 8)))
	b5 = e + d2
	gM = *J(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 8)))
	*J(p.Add(a, u(b4))) = gM
	*J(p.Add(a, v(u(e))+8)) = gJ
	*J(p.Add(a, u(b5))) = gL
	ey = Fn29593(m, h, e)
	a = m.M
	if ey == 0 {
		goto e
	}
	b6 = e + 8
	gN = *J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8)))
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, u(b6))) = gO
	b7 = e + 16
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8)))
	b8 = f + -8
	gQ = *J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8)))
	*J(p.Add(a, u(b7))) = gQ
	*J(p.Add(a, v(u(h))+8)) = gN
	*J(p.Add(a, u(b8))) = gP
	goto e
Y:
	am = c + 32
	if ca != 0 {
		gZ = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
		g0 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
		*J(p.Add(a, u(am))) = g0
		cg = c + 40
		g1 = *J(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8)))
		ch = f + -32
		g2 = *J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8)))
		*J(p.Add(a, u(cg))) = g2
		*J(p.Add(a, v(u(y))+8)) = gZ
		*J(p.Add(a, u(ch))) = g1
		goto f
	}
	g3 = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, u(am))) = g4
	ci = c + 40
	g5 = *J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8)))
	cj = e + -8
	g6 = *J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	*J(p.Add(a, u(ci))) = g6
	*J(p.Add(a, v(u(o))+8)) = g3
	*J(p.Add(a, u(cj))) = g5
	eC = Fn29593(m, y, o)
	a = m.M
	if eC == 0 {
		goto f
	}
	ck = e + -16
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8)))
	g8 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, u(ck))) = g8
	cl = e + -8
	g9 = *J(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 8)))
	cm = f + -32
	ha = *J(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 8)))
	*J(p.Add(a, u(cl))) = ha
	*J(p.Add(a, v(u(y))+8)) = g7
	*J(p.Add(a, u(cm))) = g9
	goto f
Z:
	ao = c + 56
	if co != 0 {
		hj = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
		hk = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
		*J(p.Add(a, u(ao))) = hk
		cu = c + 64
		hl = *J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8)))
		cv = f + -56
		hm = *J(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8)))
		*J(p.Add(a, u(cu))) = hm
		*J(p.Add(a, v(u(x))+8)) = hj
		*J(p.Add(a, u(cv))) = hl
		goto g
	}
	hn = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	ho = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(ao))) = ho
	cw = c + 64
	hp = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 8)))
	cx = e + 40
	hq = *J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8)))
	*J(p.Add(a, u(cw))) = hq
	*J(p.Add(a, v(u(k))+8)) = hn
	*J(p.Add(a, u(cx))) = hp
	eG = Fn29593(m, x, k)
	a = m.M
	if eG == 0 {
		goto g
	}
	cy = e + 32
	hr = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8)))
	hs = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, u(cy))) = hs
	cz = e + 40
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8)))
	cA = f + -56
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 8)))
	*J(p.Add(a, u(cz))) = hu
	*J(p.Add(a, v(u(x))+8)) = hr
	*J(p.Add(a, u(cA))) = ht
	goto g
aa:
	ap = e + -16
	if cC != 0 {
		hD = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
		hE = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
		*J(p.Add(a, u(ap))) = hE
		cI = e + -8
		hF = *J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8)))
		cJ = e + 40
		hG = *J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8)))
		*J(p.Add(a, u(cI))) = hG
		*J(p.Add(a, v(u(k))+8)) = hD
		*J(p.Add(a, u(cJ))) = hF
		goto h
	}
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(ap))) = hI
	cK = e + -8
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 8)))
	cL = e + 16
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 8)))
	*J(p.Add(a, u(cK))) = hK
	*J(p.Add(a, v(u(e))+8)) = hH
	*J(p.Add(a, u(cL))) = hJ
	eK = Fn29593(m, k, e)
	a = m.M
	if eK == 0 {
		goto h
	}
	cM = e + 8
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 8)))
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(cM))) = hM
	cN = e + 16
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 8)))
	cO = e + 40
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 8)))
	*J(p.Add(a, u(cN))) = hO
	*J(p.Add(a, v(u(k))+8)) = hL
	*J(p.Add(a, u(cO))) = hN
	goto h
am:
	aq = e + 8
	if cT != 0 {
		h3 = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
		h4 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		*J(p.Add(a, u(aq))) = h4
		c0 = e + 16
		h5 = *J(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 8)))
		c1 = f + -8
		h6 = *J(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 8)))
		*J(p.Add(a, u(c0))) = h6
		*J(p.Add(a, v(u(h))+8)) = h3
		*J(p.Add(a, u(c1))) = h5
		goto i
	}
	h7 = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	h8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, u(aq))) = h8
	d3 = 16
	c2 = e + d3
	h9 = *J(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 8)))
	c3 = c + d3
	ia = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 8)))
	*J(p.Add(a, u(c2))) = ia
	*J(p.Add(a, v(u(c))+8)) = h7
	*J(p.Add(a, u(c3))) = h9
	eO = Fn29593(m, h, c)
	a = m.M
	if eO == 0 {
		goto i
	}
	c4 = c + 8
	ib = *J(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 8)))
	ic = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, u(c4))) = ic
	c5 = c + 16
	id = *J(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 8)))
	c6 = f + -8
	ie = *J(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 8)))
	*J(p.Add(a, u(c5))) = ie
	*J(p.Add(a, v(u(h))+8)) = ib
	*J(p.Add(a, u(c6))) = id
	goto i
p:
	goto G
ac:
	fq = *D(p.Add(a, v(u(E))+8))
	fr = *D(p.Add(a, u(E)))
	c9 = base.F64_lt(fq, fr)
	goto ad
an:
	c = q
	W = 0
	ag = ag + 1
	goto u
ae:
	db = c
ao:
	aI = db + 24
	eV = Fn29593(m, l, aI)
	a = m.M
	if eV == 0 {
		db = aI
		goto ao
	}
	ar = aI
	goto q
aj:
	if c == q+-24 {
		goto ap
	}
	io = *J(p.Add(a, base.MemoryEA(m, v(u(q+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+de)), 0, 8))) = io
	ip = *J(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ip
ap:
	iq = *J(p.Add(a, base.MemoryEA(m, v(u(l+de)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+-16)), 0, 8))) = iq
	ir = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 8))) = ir
	m.G0 = l + 48
	goto an
aq:
	av = 0 - ag
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if e5 != 1 {
		goto r
	}
	e6 = m.G0
	S = e6 - 48
	m.G0 = S
	T = 1
	e7 = base.I32_div_s(g-c, i(24))
	switch e7 {
	case 0, 1:
		w = T
		goto b
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	default:
	}
	dC = 48
	dD = c + dC
	e9 = Fn29817(m, c, c+24, dD, l2)
	a = m.M
	dE = S + 8
	aR = c + 72
	aS = dD
	aU = dC
	aW = 0
	F = aR
	dF = aS
	aT = aU
	aV = aW
av:
	if F == g {
		w = 1
		goto b
	}
	fa = Fn29593(m, F, dF)
	a = m.M
	if fa == 0 {
		dL = aV
		goto s
	}
	iI = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 8))) = iI
	d4 = 16
	dG = S + d4
	iJ = *J(p.Add(a, base.MemoryEA(m, v(u(F+d4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 8))) = iJ
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 10841320
	aw = aT
aw:
	ax = c + aw
	dH = ax + 16
	iK = *J(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+40)), 0, 8))) = iK
	dI = ax + 8
	iL = *J(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+32)), 0, 8))) = iL
	if aw == 0 {
		goto ax
	}
	dJ = aw + -24
	fb = Fn29593(m, S, dJ+c)
	a = m.M
	if fb != 0 {
		aw = dJ
		goto aw
	}
ax:
	iM = *J(p.Add(a, u(dG)))
	*J(p.Add(a, u(dH))) = iM
	iN = *J(p.Add(a, u(dE)))
	*J(p.Add(a, u(dI))) = iN
	dK = aV + 1
	if dK != 8 {
		dL = dK
		goto s
	}
	w = base.B2i32(F+24 == g)
b:
	m.G0 = S + 48
	dN = 24
	s = g + dN
	fd = m.G0
	U = fd - 48
	m.G0 = U
	V = 1
	fe = base.I32_div_s(f-s, dN)
	switch fe {
	case 0, 1:
		H = V
		goto c
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	default:
	}
	dR = 48
	dS = g + 72
	fg = Fn29817(m, s, g+dR, dS, l2)
	a = m.M
	dT = U + 8
	aX = g + 96
	aY = dS
	a0 = dR
	a2 = 0
	G = aX
	dU = aY
	aZ = a0
	a1 = a2
aC:
	if G == f {
		H = 1
		goto c
	}
	fh = Fn29593(m, G, dU)
	a = m.M
	if fh == 0 {
		d0 = a1
		goto t
	}
	iS = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 8))) = iS
	d5 = 16
	dV = U + d5
	iT = *J(p.Add(a, base.MemoryEA(m, v(u(G+d5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 8))) = iT
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 10841320
	ay = aZ
aD:
	az = s + ay
	dW = az + 16
	iU = *J(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+40)), 0, 8))) = iU
	dX = az + 8
	iV = *J(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+32)), 0, 8))) = iV
	if ay == 0 {
		goto aE
	}
	dY = ay + -24
	fi = Fn29593(m, U, dY+s)
	a = m.M
	if fi != 0 {
		ay = dY
		goto aD
	}
aE:
	iW = *J(p.Add(a, u(dV)))
	*J(p.Add(a, u(dW))) = iW
	iX = *J(p.Add(a, u(dT)))
	*J(p.Add(a, u(dX))) = iX
	dZ = a1 + 1
	if dZ != 8 {
		d0 = dZ
		goto t
	}
	H = base.B2i32(G+24 == f)
c:
	m.G0 = U + 48
	if H == 0 {
		goto aF
	}
	if w == 0 {
		ad = c
		f = g
		ae = av
		af = W
		goto k
	}
	goto a
I:
	at = f
aG:
	if u(at) <= u(as) {
		au = at
		goto n
	}
	aO = at + -24
	e2 = Fn29593(m, aO, n)
	a = m.M
	if e2 == 0 {
		at = aO
		goto aG
	}
	au = aO
	goto n
L:
	dy = r + -24
	if c == dy {
		goto aH
	}
	iA = *J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+do)), 0, 8))) = iA
	iB = *J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = iB
aH:
	iC = *J(p.Add(a, base.MemoryEA(m, v(u(n+do)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8))) = iC
	iD = *J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8))) = iD
	*B(p.Add(a, base.MemoryEA(m, v(u(dm)), 4, 1))) = b(base.B2i32(u(au) <= u(as)))
	*I(p.Add(a, u(dm))) = dy
	m.G0 = n + 48
	goto aq
r:
	Fn29816(m, c, g, l2, av, c7)
	a = m.M
	ad = g + 24
	ae = av
	af = 0
	goto k
as:
	fc = Fn29817(m, c, c+24, g+-24, l2)
	a = m.M
	w = T
	goto b
au:
	Fn29819(m, c, c+24, c+48, c+72, g+-24, l2)
	a = m.M
	w = T
	goto b
at:
	Fn29818(m, c, c+24, c+48, g+-24, l2)
	a = m.M
	w = T
	goto b
ar:
	e8 = Fn29593(m, g+-24, c)
	a = m.M
	if e8 == 0 {
		w = T
		goto b
	}
	iE = *J(p.Add(a, v(u(c))+8))
	dz = g + -16
	iF = *J(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = iF
	dA = c + 16
	iG = *J(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 8)))
	dB = g + -8
	iH = *J(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 8)))
	*J(p.Add(a, u(dA))) = iH
	*J(p.Add(a, u(dz))) = iE
	*J(p.Add(a, u(dB))) = iG
	w = T
	goto b
s:
	dM = 24
	aR = F + dM
	aS = F
	aU = aT + dM
	aW = dL
	F = aR
	dF = aS
	aT = aU
	aV = aW
	goto av
aF:
	if w == 0 {
		goto r
	}
	ad = s
	ae = av
	af = W
	goto k
az:
	fj = Fn29817(m, s, g+48, f+-24, l2)
	a = m.M
	H = V
	goto c
aB:
	Fn29819(m, s, g+48, g+72, g+96, f+-24, l2)
	a = m.M
	H = V
	goto c
aA:
	Fn29818(m, s, g+48, g+72, f+-24, l2)
	a = m.M
	H = V
	goto c
ay:
	ff = Fn29593(m, f+-24, s)
	a = m.M
	if ff == 0 {
		H = V
		goto c
	}
	iO = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	dO = f + -16
	iP = *J(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 8)))
	*J(p.Add(a, v(u(s))+8)) = iP
	dP = g + 40
	iQ = *J(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 8)))
	dQ = f + -8
	iR = *J(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 8)))
	*J(p.Add(a, u(dP))) = iR
	*J(p.Add(a, u(dO))) = iO
	*J(p.Add(a, u(dQ))) = iQ
	H = V
	goto c
t:
	d1 = 24
	aX = G + d1
	aY = G
	a0 = aZ + d1
	a2 = d0
	G = aX
	dU = aY
	aZ = a0
	a1 = a2
	goto aC
}
func Fn30395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, d, r, s, h, c, k, l, t, b, f, n, q, w, O, P i
	var x, y, z, A, Q, R, S, T, U, V, W, X, e, Y, Z, C i
	var aa, ab, D, ac, ad, ae, af, E, F, G, ag, ah, H, ai, aj, ak i
	var al, am, o, g, an, K, ao, L, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	_, _, _, _, _, _, _ = Q, W, Y, aa, ac, ae, ag
	N = m.G0
	d = N - 32
	m.G0 = d
	r = d + 16
	s = d + 24
	h = l0
	c = l1
	k = l3
	l = l4
c:
	t = c + -24
	b = h
	f = l
	n = 1 - k
f:
	q = c - b
	w = base.I32_div_s(q, i(24))
	switch w {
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
	if 575 < q {
		goto k
	}
	if f&1 == 0 {
		goto l
	}
	Fn30399(m, b, c, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
m:
	Fn30403(m, d+12, b, c, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0 - n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if an != 1 {
		goto d
	}
	K = Fn30404(m, b, g, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = g + 24
	ap = Fn30404(m, L, c, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto n
	}
	if K == 0 {
		h = b
		c = g
		k = o
		l = f
		goto c
	}
	goto b
j:
	Fn30398(m, b, b+24, b+48, b+72, c+-24, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	Fn30397(m, b, b+24, b+48, c+-24, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	Q = Fn30396(m, b, b+24, c+-24, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	O = Fn30381(m, c+-24, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	x = d + 24
	y = b + 16
	as = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = at
	z = c + -16
	A = c + -8
	au = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(y))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = av
	aw = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(A))) = aw
	ax = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, u(z))) = ax
	goto b
a:
	return
k:
	if n != 1 {
		goto o
	}
	W = Fn30401(m, b, c, c, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	Fn30400(m, b, c, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
o:
	e = b + i(u(w)>>1)*24
	if u(q) < 3073 {
		goto p
	}
	Y = Fn30396(m, b, e, t, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = e + -24
	aa = Fn30396(m, b+24, C, c+-48, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = e + 24
	ac = Fn30396(m, b+48, D, c+-72, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn30396(m, C, e, D, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = 16
	F = b + E
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = az
	G = e + E
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(F))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = aB
	aC = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(G))) = aC
	aD = *J(p.Add(a, u(r)))
	*J(p.Add(a, v(u(e))+8)) = aD
q:
	H = f & 1
	if H != 0 {
		goto e
	}
	ai = Fn30381(m, b+-24, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto e
	}
	ak = Fn30402(m, b, c, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = ak
	f = 0
	n = n + 1
	goto f
p:
	ag = Fn30396(m, e, b, t, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
e:
	goto m
d:
	Fn30395(m, b, g, l2, o, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = g + 24
	k = o
	l = 0
	goto c
n:
	if K == 0 {
		goto d
	}
	h = L
	k = o
	l = f
	goto c
}
func Fn38124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38125(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38125(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38125(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38125(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38125(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38127(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38125(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38125(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38125(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38125(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38126(m, a, F, G, l2)
	c = m.M
	bh = Fn38125(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38125(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38125(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38125(m, l2, j, a)
	c = m.M
	aG = Fn38125(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38125(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -132
	aF = a + 36
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38135(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38125(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38136(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38125(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38125(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38125(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38125(m, l2, d, a)
	c = m.M
	aL = Fn38125(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38125(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38125(m, l2, f, D)
	c = m.M
	aM = Fn38125(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38125(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38125(m, l2, g, E)
	c = m.M
	aN = Fn38125(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38125(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38125(m, l2, d, f)
	c = m.M
	aO = Fn38125(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38125(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -132
	aS = a + 36
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38125(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38125(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38125(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38125(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38125(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38125(m, l2, a, d)
	c = m.M
	aP = Fn38125(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38125(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38125(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38125(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38125(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38125(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38125(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38135(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38125(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38134(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38134(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38125(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38124(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a6, x, X, e, Y, Z, y, z, h, a, Q, aa, ak, aE, R, a7 i
	var al, a8, a9, ba, bb, bc, aF, j, A, bd, k, be, aG, bf, bg, F i
	var G, am, bh, C, bi, bj, bk, bl, H, J, K, an, bm, w, bn, bo i
	var bp, bq, br, S, ao, ap, ab, bs, ac, aH, aI, aJ, bt, aK, bu, T i
	var aq, ar, ad, bv, N, bw, bx, d, by, l, bz, aL, bA, bB, D, f i
	var bC, n, bD, aM, bE, bF, E, g, bG, o, bH, aN, bI, bJ, bK, q i
	var bL, aO, bM, bN, bO, r, bP, aP, bQ, bR, aQ, as, bS, at, bT, bU i
	var bV, bW, bX, aR, bY, s, bZ, O, b0, aS, au, b1, ae, aT, av, b2 i
	var aU, U, L, aV, aW, aw, b3, aX, ax, b4, ay, aY, b5, t, aZ, az i
	var af, b6, a0, aA, b7, ag, aB, b8, ah, P, V, a1, a2, aC, b9, a3 i
	var aD, ca, ai, aj, W, cb, a4, a5, cc i
	_, _ = bi, bx
	a6 = m.G0
	x = a6 - 176
	m.G0 = x
	X = l0
	e = l1
	Y = l3
	Z = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = X
	Q = Z
	aa = 1 - Y
q:
	ak = e - a
	aE = base.I32_div_s(ak, i(168))
	switch aE {
	case 0, 1:
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
	if 4031 < ak {
		goto v
	}
	if Q&1 == 0 {
		goto w
	}
	br = m.G0
	S = br - 176
	m.G0 = S
	if a == e {
		goto k
	}
	ao = 0
	ap = a
x:
	ab = ap + 168
	if ab == e {
		goto k
	}
	bs = Fn38145(m, l2, ab, ap)
	c = m.M
	if bs == 0 {
		goto y
	}
	base.MemoryCopy(m, S+8, ab, i(168))
	ac = ao
z:
	aH = a + ac
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ac != 0 {
		goto A
	}
	aK = a
B:
	base.MemoryCopy(m, aK, S+8, i(164))
y:
	ao = ao + 168
	ap = ab
	goto x
C:
	m.G0 = x + 176
	return
a:
	goto C
D:
	aY = x + 8
	b5 = m.G0
	t = b5 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	aZ = 0
E:
	az = aZ + 168
	af = az + a
	b6 = Fn38145(m, l2, af, t)
	c = m.M
	if b6 != 0 {
		aZ = az
		goto E
	}
	if az == 168 {
		goto F
	}
	a0 = e
G:
	aA = a0 + -168
	b7 = Fn38145(m, l2, aA, t)
	c = m.M
	if b7 == 0 {
		a0 = aA
		goto G
	}
	ah = aA
l:
	P = af
	V = ah
H:
	if u(V) <= u(P) {
		goto I
	}
	a1 = 168
	base.MemoryCopy(m, t+a1, P, a1)
	base.MemoryCopy(m, P, V, i(164))
	base.MemoryCopy(m, V, t+168, i(164))
	a2 = P
J:
	aC = a2 + 168
	b9 = Fn38145(m, l2, aC, t)
	c = m.M
	if b9 != 0 {
		a2 = aC
		goto J
	}
	a3 = V
K:
	aD = a3 + -168
	ca = Fn38145(m, l2, aD, t)
	c = m.M
	if ca == 0 {
		a3 = aD
		goto K
	}
	P = aC
	V = aD
	goto H
u:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bm = m.G0
	w = bm - 176
	m.G0 = w
	Fn38147(m, a, H, J, K, l2)
	c = m.M
	bn = Fn38145(m, l2, an, K)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bo = Fn38145(m, l2, K, J)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bp = Fn38145(m, l2, J, H)
	c = m.M
	if bp == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bq = Fn38145(m, l2, H, a)
	c = m.M
	if bq == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
t:
	F = a + 168
	G = a + 336
	am = e + -168
	bh = m.G0
	C = bh - 176
	m.G0 = C
	bi = Fn38146(m, a, F, G, l2)
	c = m.M
	bj = Fn38145(m, l2, am, G)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bk = Fn38145(m, l2, G, F)
	c = m.M
	if bk == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bl = Fn38145(m, l2, F, a)
	c = m.M
	if bl == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
s:
	j = a + 168
	A = e + -168
	bd = m.G0
	k = bd - 176
	m.G0 = k
	be = Fn38145(m, l2, j, a)
	c = m.M
	aG = Fn38145(m, l2, A, j)
	c = m.M
	if be != 0 {
		goto L
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bf = Fn38145(m, l2, j, a)
	c = m.M
	if bf == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
r:
	R = e + -168
	a7 = m.G0
	al = a7 - 16
	m.G0 = al
	a8 = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 104, 4)))
	a9 = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if a8 != a9 {
		goto M
	}
	ba = Fn38155(m, al+15, R, a)
	c = m.M
	aF = ba
N:
	m.G0 = al + 16
	if aF == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, R, i(164))
	base.MemoryCopy(m, R, x+8, i(164))
	goto a
M:
	bb = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 160, 4)))
	bc = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aF = base.B2i32(bb < bc)
	goto N
L:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	bg = Fn38145(m, l2, A, j)
	c = m.M
	if bg == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
v:
	if aa != 1 {
		goto O
	}
	if a == e {
		goto P
	}
	bx = Fn38156(m, a, e, e, l2)
	c = m.M
P:
	goto a
w:
	bu = m.G0
	T = bu - 176
	m.G0 = T
	if a == e {
		goto m
	}
	aq = a
	ar = a + -168
Q:
	ad = aq + 168
	if ad == e {
		goto m
	}
	bv = Fn38145(m, l2, ad, aq)
	c = m.M
	if bv == 0 {
		goto R
	}
	base.MemoryCopy(m, T+8, ad, i(168))
	N = ar
S:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bw = Fn38145(m, l2, T+8, N)
	c = m.M
	if bw != 0 {
		N = N + -168
		goto S
	}
	base.MemoryCopy(m, N+168, T+8, i(164))
R:
	aq = ad
	ar = ar + 168
	goto Q
k:
	m.G0 = S + 176
	goto a
T:
	aK = aJ + 168
	goto B
A:
	aI = ac + -168
	aJ = aI + a
	bt = Fn38145(m, l2, S+8, aJ)
	c = m.M
	if bt != 0 {
		ac = aI
		goto z
	}
	goto T
m:
	m.G0 = T + 176
	goto a
O:
	d = a + i(u(aE)>>1)*168
	if u(ak) < 21505 {
		goto U
	}
	by = m.G0
	l = by - 176
	m.G0 = l
	bz = Fn38145(m, l2, d, a)
	c = m.M
	aL = Fn38145(m, l2, h, d)
	c = m.M
	if bz != 0 {
		goto V
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	bA = Fn38145(m, l2, d, a)
	c = m.M
	if bA == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bC = m.G0
	n = bC - 176
	m.G0 = n
	bD = Fn38145(m, l2, f, D)
	c = m.M
	aM = Fn38145(m, l2, z, f)
	c = m.M
	if bD != 0 {
		goto W
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bE = Fn38145(m, l2, f, D)
	c = m.M
	if bE == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bG = m.G0
	o = bG - 176
	m.G0 = o
	bH = Fn38145(m, l2, g, E)
	c = m.M
	aN = Fn38145(m, l2, y, g)
	c = m.M
	if bH != 0 {
		goto X
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bI = Fn38145(m, l2, g, E)
	c = m.M
	if bI == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bK = m.G0
	q = bK - 176
	m.G0 = q
	bL = Fn38145(m, l2, d, f)
	c = m.M
	aO = Fn38145(m, l2, g, d)
	c = m.M
	if bL != 0 {
		goto Y
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bM = Fn38145(m, l2, d, f)
	c = m.M
	if bM == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
Z:
	aQ = Q & 1
	if aQ != 0 {
		goto n
	}
	as = a + -168
	bS = m.G0
	at = bS - 16
	m.G0 = at
	bT = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 104, 4)))
	bU = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if bT != bU {
		goto aa
	}
	bV = Fn38155(m, at+15, as, a)
	c = m.M
	aR = bV
ab:
	m.G0 = at + 16
	if aR != 0 {
		goto n
	}
	bY = m.G0
	s = bY - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bZ = Fn38145(m, l2, s, e+-168)
	c = m.M
	if bZ != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ae = O
		goto o
	}
	b0 = Fn38145(m, l2, s, O)
	c = m.M
	if b0 == 0 {
		O = O + 168
		goto ad
	}
	ae = O
o:
	if u(e) <= u(ae) {
		aU = e
		goto ae
	}
	aT = e
af:
	av = aT + -168
	b2 = Fn38145(m, l2, s, av)
	c = m.M
	if b2 != 0 {
		aT = av
		goto af
	}
	aU = av
ae:
	U = aU
	L = ae
ag:
	if u(U) <= u(L) {
		goto ah
	}
	aV = 168
	base.MemoryCopy(m, s+aV, L, aV)
	base.MemoryCopy(m, L, U, i(164))
	base.MemoryCopy(m, U, s+168, i(164))
	aW = L
ai:
	aw = aW + 168
	b3 = Fn38145(m, l2, s, aw)
	c = m.M
	if b3 == 0 {
		aW = aw
		goto ai
	}
	aX = U
aj:
	ax = aX + -168
	b4 = Fn38145(m, l2, s, ax)
	c = m.M
	if b4 != 0 {
		aX = ax
		goto aj
	}
	U = ax
	L = aw
	goto ag
U:
	bO = m.G0
	r = bO - 176
	m.G0 = r
	bP = Fn38145(m, l2, a, d)
	c = m.M
	aP = Fn38145(m, l2, h, a)
	c = m.M
	if bP != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bQ = Fn38145(m, l2, a, d)
	c = m.M
	if bQ == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto Z
V:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bB = Fn38145(m, l2, h, d)
	c = m.M
	if bB == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
W:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bF = Fn38145(m, l2, z, f)
	c = m.M
	if bF == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
X:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bJ = Fn38145(m, l2, y, g)
	c = m.M
	if bJ == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Y:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bN = Fn38145(m, l2, g, d)
	c = m.M
	if bN == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bR = Fn38145(m, l2, h, a)
	c = m.M
	if bR == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
n:
	goto D
aa:
	bW = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 160, 4)))
	bX = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aR = base.B2i32(bW < bX)
	goto ab
al:
	a = L
	Q = 0
	aa = aa + 1
	goto q
ac:
	aS = a
am:
	au = aS + 168
	b1 = Fn38145(m, l2, s, au)
	c = m.M
	if b1 == 0 {
		aS = au
		goto am
	}
	ae = au
	goto o
ah:
	ay = L + -168
	if a == ay {
		goto an
	}
	base.MemoryCopy(m, a, ay, i(164))
an:
	base.MemoryCopy(m, ay, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	aj = 0 - aa
	W = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	cb = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if cb != 1 {
		goto p
	}
	a4 = Fn38154(m, a, W, l2)
	c = m.M
	a5 = W + 168
	cc = Fn38154(m, a5, e, l2)
	c = m.M
	if cc == 0 {
		goto ap
	}
	if a4 == 0 {
		X = a
		e = W
		Y = aj
		Z = Q
		goto i
	}
	goto a
F:
	ag = e
aq:
	if u(ag) <= u(af) {
		ah = ag
		goto l
	}
	aB = ag + -168
	b8 = Fn38145(m, l2, aB, t)
	c = m.M
	if b8 == 0 {
		ag = aB
		goto aq
	}
	ah = aB
	goto l
I:
	ai = P + -168
	if a == ai {
		goto ar
	}
	base.MemoryCopy(m, a, ai, i(164))
ar:
	base.MemoryCopy(m, ai, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aY)), 4, 1))) = b(base.B2i32(u(ah) <= u(af)))
	*I(p.Add(c, u(aY))) = ai
	m.G0 = t + 336
	goto ao
p:
	Fn38144(m, a, W, l2, aj, aQ)
	c = m.M
	X = W + 168
	Y = aj
	Z = 0
	goto i
ap:
	if a4 == 0 {
		goto p
	}
	X = a5
	Y = aj
	Z = Q
	goto i
}
func Fn38198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38199(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38199(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38199(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38199(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38199(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38201(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38199(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38199(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38199(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38199(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38200(m, a, F, G, l2)
	c = m.M
	bh = Fn38199(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38199(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38199(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38199(m, l2, j, a)
	c = m.M
	aG = Fn38199(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38199(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -68
	aF = a + 100
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38209(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38199(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38210(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38199(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38199(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38199(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38199(m, l2, d, a)
	c = m.M
	aL = Fn38199(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38199(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38199(m, l2, f, D)
	c = m.M
	aM = Fn38199(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38199(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38199(m, l2, g, E)
	c = m.M
	aN = Fn38199(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38199(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38199(m, l2, d, f)
	c = m.M
	aO = Fn38199(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38199(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -68
	aS = a + 100
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38199(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38199(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38199(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38199(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38199(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38199(m, l2, a, d)
	c = m.M
	aP = Fn38199(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38199(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38199(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38199(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38199(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38199(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38199(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38209(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38199(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38208(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38208(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38199(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38198(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38432(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38432(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38432(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38432(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38432(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38434(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38432(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38432(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38432(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38432(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38433(m, a, F, G, l2)
	c = m.M
	bh = Fn38432(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38432(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38432(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38432(m, l2, j, a)
	c = m.M
	aG = Fn38432(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38432(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -132
	aF = a + 36
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38442(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38432(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38443(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38432(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38432(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38432(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38432(m, l2, d, a)
	c = m.M
	aL = Fn38432(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38432(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38432(m, l2, f, D)
	c = m.M
	aM = Fn38432(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38432(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38432(m, l2, g, E)
	c = m.M
	aN = Fn38432(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38432(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38432(m, l2, d, f)
	c = m.M
	aO = Fn38432(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38432(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -132
	aS = a + 36
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38432(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38432(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38432(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38432(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38432(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38432(m, l2, a, d)
	c = m.M
	aP = Fn38432(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38432(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38432(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38432(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38432(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38432(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38432(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38442(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38432(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38441(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38441(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38432(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38431(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a6, x, X, e, Y, Z, y, z, h, a, Q, aa, ak, aE, R, a7 i
	var al, a8, a9, ba, bb, bc, aF, j, A, bd, k, be, aG, bf, bg, F i
	var G, am, bh, C, bi, bj, bk, bl, H, J, K, an, bm, w, bn, bo i
	var bp, bq, br, S, ao, ap, ab, bs, ac, aH, aI, aJ, bt, aK, bu, T i
	var aq, ar, ad, bv, N, bw, bx, d, by, l, bz, aL, bA, bB, D, f i
	var bC, n, bD, aM, bE, bF, E, g, bG, o, bH, aN, bI, bJ, bK, q i
	var bL, aO, bM, bN, bO, r, bP, aP, bQ, bR, aQ, as, bS, at, bT, bU i
	var bV, bW, bX, aR, bY, s, bZ, O, b0, aS, au, b1, ae, aT, av, b2 i
	var aU, U, L, aV, aW, aw, b3, aX, ax, b4, ay, aY, b5, t, aZ, az i
	var af, b6, a0, aA, b7, ag, aB, b8, ah, P, V, a1, a2, aC, b9, a3 i
	var aD, ca, ai, aj, W, cb, a4, a5, cc i
	_, _ = bi, bx
	a6 = m.G0
	x = a6 - 176
	m.G0 = x
	X = l0
	e = l1
	Y = l3
	Z = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = X
	Q = Z
	aa = 1 - Y
q:
	ak = e - a
	aE = base.I32_div_s(ak, i(168))
	switch aE {
	case 0, 1:
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
	if 4031 < ak {
		goto v
	}
	if Q&1 == 0 {
		goto w
	}
	br = m.G0
	S = br - 176
	m.G0 = S
	if a == e {
		goto k
	}
	ao = 0
	ap = a
x:
	ab = ap + 168
	if ab == e {
		goto k
	}
	bs = Fn38452(m, l2, ab, ap)
	c = m.M
	if bs == 0 {
		goto y
	}
	base.MemoryCopy(m, S+8, ab, i(168))
	ac = ao
z:
	aH = a + ac
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ac != 0 {
		goto A
	}
	aK = a
B:
	base.MemoryCopy(m, aK, S+8, i(164))
y:
	ao = ao + 168
	ap = ab
	goto x
C:
	m.G0 = x + 176
	return
a:
	goto C
D:
	aY = x + 8
	b5 = m.G0
	t = b5 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	aZ = 0
E:
	az = aZ + 168
	af = az + a
	b6 = Fn38452(m, l2, af, t)
	c = m.M
	if b6 != 0 {
		aZ = az
		goto E
	}
	if az == 168 {
		goto F
	}
	a0 = e
G:
	aA = a0 + -168
	b7 = Fn38452(m, l2, aA, t)
	c = m.M
	if b7 == 0 {
		a0 = aA
		goto G
	}
	ah = aA
l:
	P = af
	V = ah
H:
	if u(V) <= u(P) {
		goto I
	}
	a1 = 168
	base.MemoryCopy(m, t+a1, P, a1)
	base.MemoryCopy(m, P, V, i(164))
	base.MemoryCopy(m, V, t+168, i(164))
	a2 = P
J:
	aC = a2 + 168
	b9 = Fn38452(m, l2, aC, t)
	c = m.M
	if b9 != 0 {
		a2 = aC
		goto J
	}
	a3 = V
K:
	aD = a3 + -168
	ca = Fn38452(m, l2, aD, t)
	c = m.M
	if ca == 0 {
		a3 = aD
		goto K
	}
	P = aC
	V = aD
	goto H
u:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bm = m.G0
	w = bm - 176
	m.G0 = w
	Fn38454(m, a, H, J, K, l2)
	c = m.M
	bn = Fn38452(m, l2, an, K)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bo = Fn38452(m, l2, K, J)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bp = Fn38452(m, l2, J, H)
	c = m.M
	if bp == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bq = Fn38452(m, l2, H, a)
	c = m.M
	if bq == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
t:
	F = a + 168
	G = a + 336
	am = e + -168
	bh = m.G0
	C = bh - 176
	m.G0 = C
	bi = Fn38453(m, a, F, G, l2)
	c = m.M
	bj = Fn38452(m, l2, am, G)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bk = Fn38452(m, l2, G, F)
	c = m.M
	if bk == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bl = Fn38452(m, l2, F, a)
	c = m.M
	if bl == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
s:
	j = a + 168
	A = e + -168
	bd = m.G0
	k = bd - 176
	m.G0 = k
	be = Fn38452(m, l2, j, a)
	c = m.M
	aG = Fn38452(m, l2, A, j)
	c = m.M
	if be != 0 {
		goto L
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bf = Fn38452(m, l2, j, a)
	c = m.M
	if bf == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
r:
	R = e + -168
	a7 = m.G0
	al = a7 - 16
	m.G0 = al
	a8 = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 104, 4)))
	a9 = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if a8 != a9 {
		goto M
	}
	ba = Fn38462(m, al+15, R, a)
	c = m.M
	aF = ba
N:
	m.G0 = al + 16
	if aF == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, R, i(164))
	base.MemoryCopy(m, R, x+8, i(164))
	goto a
M:
	bb = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 160, 4)))
	bc = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aF = base.B2i32(bb < bc)
	goto N
L:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	bg = Fn38452(m, l2, A, j)
	c = m.M
	if bg == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
v:
	if aa != 1 {
		goto O
	}
	if a == e {
		goto P
	}
	bx = Fn38463(m, a, e, e, l2)
	c = m.M
P:
	goto a
w:
	bu = m.G0
	T = bu - 176
	m.G0 = T
	if a == e {
		goto m
	}
	aq = a
	ar = a + -168
Q:
	ad = aq + 168
	if ad == e {
		goto m
	}
	bv = Fn38452(m, l2, ad, aq)
	c = m.M
	if bv == 0 {
		goto R
	}
	base.MemoryCopy(m, T+8, ad, i(168))
	N = ar
S:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bw = Fn38452(m, l2, T+8, N)
	c = m.M
	if bw != 0 {
		N = N + -168
		goto S
	}
	base.MemoryCopy(m, N+168, T+8, i(164))
R:
	aq = ad
	ar = ar + 168
	goto Q
k:
	m.G0 = S + 176
	goto a
T:
	aK = aJ + 168
	goto B
A:
	aI = ac + -168
	aJ = aI + a
	bt = Fn38452(m, l2, S+8, aJ)
	c = m.M
	if bt != 0 {
		ac = aI
		goto z
	}
	goto T
m:
	m.G0 = T + 176
	goto a
O:
	d = a + i(u(aE)>>1)*168
	if u(ak) < 21505 {
		goto U
	}
	by = m.G0
	l = by - 176
	m.G0 = l
	bz = Fn38452(m, l2, d, a)
	c = m.M
	aL = Fn38452(m, l2, h, d)
	c = m.M
	if bz != 0 {
		goto V
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	bA = Fn38452(m, l2, d, a)
	c = m.M
	if bA == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bC = m.G0
	n = bC - 176
	m.G0 = n
	bD = Fn38452(m, l2, f, D)
	c = m.M
	aM = Fn38452(m, l2, z, f)
	c = m.M
	if bD != 0 {
		goto W
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bE = Fn38452(m, l2, f, D)
	c = m.M
	if bE == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bG = m.G0
	o = bG - 176
	m.G0 = o
	bH = Fn38452(m, l2, g, E)
	c = m.M
	aN = Fn38452(m, l2, y, g)
	c = m.M
	if bH != 0 {
		goto X
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bI = Fn38452(m, l2, g, E)
	c = m.M
	if bI == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bK = m.G0
	q = bK - 176
	m.G0 = q
	bL = Fn38452(m, l2, d, f)
	c = m.M
	aO = Fn38452(m, l2, g, d)
	c = m.M
	if bL != 0 {
		goto Y
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bM = Fn38452(m, l2, d, f)
	c = m.M
	if bM == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
Z:
	aQ = Q & 1
	if aQ != 0 {
		goto n
	}
	as = a + -168
	bS = m.G0
	at = bS - 16
	m.G0 = at
	bT = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 104, 4)))
	bU = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if bT != bU {
		goto aa
	}
	bV = Fn38462(m, at+15, as, a)
	c = m.M
	aR = bV
ab:
	m.G0 = at + 16
	if aR != 0 {
		goto n
	}
	bY = m.G0
	s = bY - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bZ = Fn38452(m, l2, s, e+-168)
	c = m.M
	if bZ != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ae = O
		goto o
	}
	b0 = Fn38452(m, l2, s, O)
	c = m.M
	if b0 == 0 {
		O = O + 168
		goto ad
	}
	ae = O
o:
	if u(e) <= u(ae) {
		aU = e
		goto ae
	}
	aT = e
af:
	av = aT + -168
	b2 = Fn38452(m, l2, s, av)
	c = m.M
	if b2 != 0 {
		aT = av
		goto af
	}
	aU = av
ae:
	U = aU
	L = ae
ag:
	if u(U) <= u(L) {
		goto ah
	}
	aV = 168
	base.MemoryCopy(m, s+aV, L, aV)
	base.MemoryCopy(m, L, U, i(164))
	base.MemoryCopy(m, U, s+168, i(164))
	aW = L
ai:
	aw = aW + 168
	b3 = Fn38452(m, l2, s, aw)
	c = m.M
	if b3 == 0 {
		aW = aw
		goto ai
	}
	aX = U
aj:
	ax = aX + -168
	b4 = Fn38452(m, l2, s, ax)
	c = m.M
	if b4 != 0 {
		aX = ax
		goto aj
	}
	U = ax
	L = aw
	goto ag
U:
	bO = m.G0
	r = bO - 176
	m.G0 = r
	bP = Fn38452(m, l2, a, d)
	c = m.M
	aP = Fn38452(m, l2, h, a)
	c = m.M
	if bP != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bQ = Fn38452(m, l2, a, d)
	c = m.M
	if bQ == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto Z
V:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bB = Fn38452(m, l2, h, d)
	c = m.M
	if bB == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
W:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bF = Fn38452(m, l2, z, f)
	c = m.M
	if bF == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
X:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bJ = Fn38452(m, l2, y, g)
	c = m.M
	if bJ == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Y:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bN = Fn38452(m, l2, g, d)
	c = m.M
	if bN == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bR = Fn38452(m, l2, h, a)
	c = m.M
	if bR == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
n:
	goto D
aa:
	bW = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 160, 4)))
	bX = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aR = base.B2i32(bW < bX)
	goto ab
al:
	a = L
	Q = 0
	aa = aa + 1
	goto q
ac:
	aS = a
am:
	au = aS + 168
	b1 = Fn38452(m, l2, s, au)
	c = m.M
	if b1 == 0 {
		aS = au
		goto am
	}
	ae = au
	goto o
ah:
	ay = L + -168
	if a == ay {
		goto an
	}
	base.MemoryCopy(m, a, ay, i(164))
an:
	base.MemoryCopy(m, ay, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	aj = 0 - aa
	W = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	cb = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if cb != 1 {
		goto p
	}
	a4 = Fn38461(m, a, W, l2)
	c = m.M
	a5 = W + 168
	cc = Fn38461(m, a5, e, l2)
	c = m.M
	if cc == 0 {
		goto ap
	}
	if a4 == 0 {
		X = a
		e = W
		Y = aj
		Z = Q
		goto i
	}
	goto a
F:
	ag = e
aq:
	if u(ag) <= u(af) {
		ah = ag
		goto l
	}
	aB = ag + -168
	b8 = Fn38452(m, l2, aB, t)
	c = m.M
	if b8 == 0 {
		ag = aB
		goto aq
	}
	ah = aB
	goto l
I:
	ai = P + -168
	if a == ai {
		goto ar
	}
	base.MemoryCopy(m, a, ai, i(164))
ar:
	base.MemoryCopy(m, ai, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aY)), 4, 1))) = b(base.B2i32(u(ah) <= u(af)))
	*I(p.Add(c, u(aY))) = ai
	m.G0 = t + 336
	goto ao
p:
	Fn38451(m, a, W, l2, aj, aQ)
	c = m.M
	X = W + 168
	Y = aj
	Z = 0
	goto i
ap:
	if a4 == 0 {
		goto p
	}
	X = a5
	Y = aj
	Z = Q
	goto i
}
func Fn38500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38501(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38501(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38501(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38501(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38501(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38503(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38501(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38501(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38501(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38501(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38502(m, a, F, G, l2)
	c = m.M
	bh = Fn38501(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38501(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38501(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38501(m, l2, j, a)
	c = m.M
	aG = Fn38501(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38501(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -68
	aF = a + 100
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38511(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38501(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38512(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38501(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38501(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38501(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38501(m, l2, d, a)
	c = m.M
	aL = Fn38501(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38501(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38501(m, l2, f, D)
	c = m.M
	aM = Fn38501(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38501(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38501(m, l2, g, E)
	c = m.M
	aN = Fn38501(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38501(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38501(m, l2, d, f)
	c = m.M
	aO = Fn38501(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38501(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -68
	aS = a + 100
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38501(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38501(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38501(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38501(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38501(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38501(m, l2, a, d)
	c = m.M
	aP = Fn38501(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38501(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38501(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38501(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38501(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38501(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38501(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38511(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38501(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38510(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38510(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38501(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38500(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38717(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38717(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38717(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38717(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38717(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38719(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38717(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38717(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38717(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38717(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38718(m, a, F, G, l2)
	c = m.M
	bh = Fn38717(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38717(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38717(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38717(m, l2, j, a)
	c = m.M
	aG = Fn38717(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38717(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -132
	aF = a + 36
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38727(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38717(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38728(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38717(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38717(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38717(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38717(m, l2, d, a)
	c = m.M
	aL = Fn38717(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38717(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38717(m, l2, f, D)
	c = m.M
	aM = Fn38717(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38717(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38717(m, l2, g, E)
	c = m.M
	aN = Fn38717(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38717(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38717(m, l2, d, f)
	c = m.M
	aO = Fn38717(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38717(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -132
	aS = a + 36
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38717(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38717(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38717(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38717(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38717(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38717(m, l2, a, d)
	c = m.M
	aP = Fn38717(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38717(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38717(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38717(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38717(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38717(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38717(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38727(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38717(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38726(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38726(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38717(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38716(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a6, x, X, e, Y, Z, y, z, h, a, Q, aa, ak, aE, R, a7 i
	var al, a8, a9, ba, bb, bc, aF, j, A, bd, k, be, aG, bf, bg, F i
	var G, am, bh, C, bi, bj, bk, bl, H, J, K, an, bm, w, bn, bo i
	var bp, bq, br, S, ao, ap, ab, bs, ac, aH, aI, aJ, bt, aK, bu, T i
	var aq, ar, ad, bv, N, bw, bx, d, by, l, bz, aL, bA, bB, D, f i
	var bC, n, bD, aM, bE, bF, E, g, bG, o, bH, aN, bI, bJ, bK, q i
	var bL, aO, bM, bN, bO, r, bP, aP, bQ, bR, aQ, as, bS, at, bT, bU i
	var bV, bW, bX, aR, bY, s, bZ, O, b0, aS, au, b1, ae, aT, av, b2 i
	var aU, U, L, aV, aW, aw, b3, aX, ax, b4, ay, aY, b5, t, aZ, az i
	var af, b6, a0, aA, b7, ag, aB, b8, ah, P, V, a1, a2, aC, b9, a3 i
	var aD, ca, ai, aj, W, cb, a4, a5, cc i
	_, _ = bi, bx
	a6 = m.G0
	x = a6 - 176
	m.G0 = x
	X = l0
	e = l1
	Y = l3
	Z = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = X
	Q = Z
	aa = 1 - Y
q:
	ak = e - a
	aE = base.I32_div_s(ak, i(168))
	switch aE {
	case 0, 1:
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
	if 4031 < ak {
		goto v
	}
	if Q&1 == 0 {
		goto w
	}
	br = m.G0
	S = br - 176
	m.G0 = S
	if a == e {
		goto k
	}
	ao = 0
	ap = a
x:
	ab = ap + 168
	if ab == e {
		goto k
	}
	bs = Fn38737(m, l2, ab, ap)
	c = m.M
	if bs == 0 {
		goto y
	}
	base.MemoryCopy(m, S+8, ab, i(168))
	ac = ao
z:
	aH = a + ac
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ac != 0 {
		goto A
	}
	aK = a
B:
	base.MemoryCopy(m, aK, S+8, i(164))
y:
	ao = ao + 168
	ap = ab
	goto x
C:
	m.G0 = x + 176
	return
a:
	goto C
D:
	aY = x + 8
	b5 = m.G0
	t = b5 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	aZ = 0
E:
	az = aZ + 168
	af = az + a
	b6 = Fn38737(m, l2, af, t)
	c = m.M
	if b6 != 0 {
		aZ = az
		goto E
	}
	if az == 168 {
		goto F
	}
	a0 = e
G:
	aA = a0 + -168
	b7 = Fn38737(m, l2, aA, t)
	c = m.M
	if b7 == 0 {
		a0 = aA
		goto G
	}
	ah = aA
l:
	P = af
	V = ah
H:
	if u(V) <= u(P) {
		goto I
	}
	a1 = 168
	base.MemoryCopy(m, t+a1, P, a1)
	base.MemoryCopy(m, P, V, i(164))
	base.MemoryCopy(m, V, t+168, i(164))
	a2 = P
J:
	aC = a2 + 168
	b9 = Fn38737(m, l2, aC, t)
	c = m.M
	if b9 != 0 {
		a2 = aC
		goto J
	}
	a3 = V
K:
	aD = a3 + -168
	ca = Fn38737(m, l2, aD, t)
	c = m.M
	if ca == 0 {
		a3 = aD
		goto K
	}
	P = aC
	V = aD
	goto H
u:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bm = m.G0
	w = bm - 176
	m.G0 = w
	Fn38739(m, a, H, J, K, l2)
	c = m.M
	bn = Fn38737(m, l2, an, K)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bo = Fn38737(m, l2, K, J)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bp = Fn38737(m, l2, J, H)
	c = m.M
	if bp == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bq = Fn38737(m, l2, H, a)
	c = m.M
	if bq == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
t:
	F = a + 168
	G = a + 336
	am = e + -168
	bh = m.G0
	C = bh - 176
	m.G0 = C
	bi = Fn38738(m, a, F, G, l2)
	c = m.M
	bj = Fn38737(m, l2, am, G)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bk = Fn38737(m, l2, G, F)
	c = m.M
	if bk == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bl = Fn38737(m, l2, F, a)
	c = m.M
	if bl == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
s:
	j = a + 168
	A = e + -168
	bd = m.G0
	k = bd - 176
	m.G0 = k
	be = Fn38737(m, l2, j, a)
	c = m.M
	aG = Fn38737(m, l2, A, j)
	c = m.M
	if be != 0 {
		goto L
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bf = Fn38737(m, l2, j, a)
	c = m.M
	if bf == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
r:
	R = e + -168
	a7 = m.G0
	al = a7 - 16
	m.G0 = al
	a8 = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 104, 4)))
	a9 = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if a8 != a9 {
		goto M
	}
	ba = Fn38747(m, al+15, R, a)
	c = m.M
	aF = ba
N:
	m.G0 = al + 16
	if aF == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, R, i(164))
	base.MemoryCopy(m, R, x+8, i(164))
	goto a
M:
	bb = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 160, 4)))
	bc = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aF = base.B2i32(bb < bc)
	goto N
L:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	bg = Fn38737(m, l2, A, j)
	c = m.M
	if bg == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
v:
	if aa != 1 {
		goto O
	}
	if a == e {
		goto P
	}
	bx = Fn38748(m, a, e, e, l2)
	c = m.M
P:
	goto a
w:
	bu = m.G0
	T = bu - 176
	m.G0 = T
	if a == e {
		goto m
	}
	aq = a
	ar = a + -168
Q:
	ad = aq + 168
	if ad == e {
		goto m
	}
	bv = Fn38737(m, l2, ad, aq)
	c = m.M
	if bv == 0 {
		goto R
	}
	base.MemoryCopy(m, T+8, ad, i(168))
	N = ar
S:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bw = Fn38737(m, l2, T+8, N)
	c = m.M
	if bw != 0 {
		N = N + -168
		goto S
	}
	base.MemoryCopy(m, N+168, T+8, i(164))
R:
	aq = ad
	ar = ar + 168
	goto Q
k:
	m.G0 = S + 176
	goto a
T:
	aK = aJ + 168
	goto B
A:
	aI = ac + -168
	aJ = aI + a
	bt = Fn38737(m, l2, S+8, aJ)
	c = m.M
	if bt != 0 {
		ac = aI
		goto z
	}
	goto T
m:
	m.G0 = T + 176
	goto a
O:
	d = a + i(u(aE)>>1)*168
	if u(ak) < 21505 {
		goto U
	}
	by = m.G0
	l = by - 176
	m.G0 = l
	bz = Fn38737(m, l2, d, a)
	c = m.M
	aL = Fn38737(m, l2, h, d)
	c = m.M
	if bz != 0 {
		goto V
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	bA = Fn38737(m, l2, d, a)
	c = m.M
	if bA == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bC = m.G0
	n = bC - 176
	m.G0 = n
	bD = Fn38737(m, l2, f, D)
	c = m.M
	aM = Fn38737(m, l2, z, f)
	c = m.M
	if bD != 0 {
		goto W
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bE = Fn38737(m, l2, f, D)
	c = m.M
	if bE == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bG = m.G0
	o = bG - 176
	m.G0 = o
	bH = Fn38737(m, l2, g, E)
	c = m.M
	aN = Fn38737(m, l2, y, g)
	c = m.M
	if bH != 0 {
		goto X
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bI = Fn38737(m, l2, g, E)
	c = m.M
	if bI == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bK = m.G0
	q = bK - 176
	m.G0 = q
	bL = Fn38737(m, l2, d, f)
	c = m.M
	aO = Fn38737(m, l2, g, d)
	c = m.M
	if bL != 0 {
		goto Y
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bM = Fn38737(m, l2, d, f)
	c = m.M
	if bM == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
Z:
	aQ = Q & 1
	if aQ != 0 {
		goto n
	}
	as = a + -168
	bS = m.G0
	at = bS - 16
	m.G0 = at
	bT = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 104, 4)))
	bU = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if bT != bU {
		goto aa
	}
	bV = Fn38747(m, at+15, as, a)
	c = m.M
	aR = bV
ab:
	m.G0 = at + 16
	if aR != 0 {
		goto n
	}
	bY = m.G0
	s = bY - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bZ = Fn38737(m, l2, s, e+-168)
	c = m.M
	if bZ != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ae = O
		goto o
	}
	b0 = Fn38737(m, l2, s, O)
	c = m.M
	if b0 == 0 {
		O = O + 168
		goto ad
	}
	ae = O
o:
	if u(e) <= u(ae) {
		aU = e
		goto ae
	}
	aT = e
af:
	av = aT + -168
	b2 = Fn38737(m, l2, s, av)
	c = m.M
	if b2 != 0 {
		aT = av
		goto af
	}
	aU = av
ae:
	U = aU
	L = ae
ag:
	if u(U) <= u(L) {
		goto ah
	}
	aV = 168
	base.MemoryCopy(m, s+aV, L, aV)
	base.MemoryCopy(m, L, U, i(164))
	base.MemoryCopy(m, U, s+168, i(164))
	aW = L
ai:
	aw = aW + 168
	b3 = Fn38737(m, l2, s, aw)
	c = m.M
	if b3 == 0 {
		aW = aw
		goto ai
	}
	aX = U
aj:
	ax = aX + -168
	b4 = Fn38737(m, l2, s, ax)
	c = m.M
	if b4 != 0 {
		aX = ax
		goto aj
	}
	U = ax
	L = aw
	goto ag
U:
	bO = m.G0
	r = bO - 176
	m.G0 = r
	bP = Fn38737(m, l2, a, d)
	c = m.M
	aP = Fn38737(m, l2, h, a)
	c = m.M
	if bP != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bQ = Fn38737(m, l2, a, d)
	c = m.M
	if bQ == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto Z
V:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bB = Fn38737(m, l2, h, d)
	c = m.M
	if bB == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
W:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bF = Fn38737(m, l2, z, f)
	c = m.M
	if bF == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
X:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bJ = Fn38737(m, l2, y, g)
	c = m.M
	if bJ == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Y:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bN = Fn38737(m, l2, g, d)
	c = m.M
	if bN == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bR = Fn38737(m, l2, h, a)
	c = m.M
	if bR == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
n:
	goto D
aa:
	bW = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 160, 4)))
	bX = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aR = base.B2i32(bW < bX)
	goto ab
al:
	a = L
	Q = 0
	aa = aa + 1
	goto q
ac:
	aS = a
am:
	au = aS + 168
	b1 = Fn38737(m, l2, s, au)
	c = m.M
	if b1 == 0 {
		aS = au
		goto am
	}
	ae = au
	goto o
ah:
	ay = L + -168
	if a == ay {
		goto an
	}
	base.MemoryCopy(m, a, ay, i(164))
an:
	base.MemoryCopy(m, ay, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	aj = 0 - aa
	W = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	cb = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if cb != 1 {
		goto p
	}
	a4 = Fn38746(m, a, W, l2)
	c = m.M
	a5 = W + 168
	cc = Fn38746(m, a5, e, l2)
	c = m.M
	if cc == 0 {
		goto ap
	}
	if a4 == 0 {
		X = a
		e = W
		Y = aj
		Z = Q
		goto i
	}
	goto a
F:
	ag = e
aq:
	if u(ag) <= u(af) {
		ah = ag
		goto l
	}
	aB = ag + -168
	b8 = Fn38737(m, l2, aB, t)
	c = m.M
	if b8 == 0 {
		ag = aB
		goto aq
	}
	ah = aB
	goto l
I:
	ai = P + -168
	if a == ai {
		goto ar
	}
	base.MemoryCopy(m, a, ai, i(164))
ar:
	base.MemoryCopy(m, ai, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aY)), 4, 1))) = b(base.B2i32(u(ah) <= u(af)))
	*I(p.Add(c, u(aY))) = ai
	m.G0 = t + 336
	goto ao
p:
	Fn38736(m, a, W, l2, aj, aQ)
	c = m.M
	X = W + 168
	Y = aj
	Z = 0
	goto i
ap:
	if a4 == 0 {
		goto p
	}
	X = a5
	Y = aj
	Z = Q
	goto i
}
func Fn38778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38779(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38779(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38779(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38779(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38779(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38781(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38779(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38779(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38779(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38779(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38780(m, a, F, G, l2)
	c = m.M
	bh = Fn38779(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38779(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38779(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38779(m, l2, j, a)
	c = m.M
	aG = Fn38779(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38779(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -68
	aF = a + 100
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38789(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38779(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38790(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38779(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38779(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38779(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38779(m, l2, d, a)
	c = m.M
	aL = Fn38779(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38779(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38779(m, l2, f, D)
	c = m.M
	aM = Fn38779(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38779(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38779(m, l2, g, E)
	c = m.M
	aN = Fn38779(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38779(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38779(m, l2, d, f)
	c = m.M
	aO = Fn38779(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38779(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -68
	aS = a + 100
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38779(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38779(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38779(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38779(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38779(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38779(m, l2, a, d)
	c = m.M
	aP = Fn38779(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38779(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38779(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38779(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38779(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38779(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38779(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38789(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38779(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38788(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38788(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38779(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38778(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn38960(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn38960(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn38960(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn38960(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn38960(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn38962(m, a, H, J, K, l2)
	c = m.M
	bl = Fn38960(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn38960(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn38960(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn38960(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn38961(m, a, F, G, l2)
	c = m.M
	bh = Fn38960(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn38960(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn38960(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn38960(m, l2, j, a)
	c = m.M
	aG = Fn38960(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn38960(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -132
	aF = a + 36
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn38970(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn38960(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn38971(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn38960(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn38960(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn38960(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn38960(m, l2, d, a)
	c = m.M
	aL = Fn38960(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn38960(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn38960(m, l2, f, D)
	c = m.M
	aM = Fn38960(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn38960(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn38960(m, l2, g, E)
	c = m.M
	aN = Fn38960(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn38960(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn38960(m, l2, d, f)
	c = m.M
	aO = Fn38960(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn38960(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -132
	aS = a + 36
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn38960(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn38960(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn38960(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn38960(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn38960(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn38960(m, l2, a, d)
	c = m.M
	aP = Fn38960(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn38960(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn38960(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn38960(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn38960(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn38960(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn38960(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn38970(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn38960(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn38969(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn38969(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn38960(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn38959(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn38979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a6, x, X, e, Y, Z, y, z, h, a, Q, aa, ak, aE, R, a7 i
	var al, a8, a9, ba, bb, bc, aF, j, A, bd, k, be, aG, bf, bg, F i
	var G, am, bh, C, bi, bj, bk, bl, H, J, K, an, bm, w, bn, bo i
	var bp, bq, br, S, ao, ap, ab, bs, ac, aH, aI, aJ, bt, aK, bu, T i
	var aq, ar, ad, bv, N, bw, bx, d, by, l, bz, aL, bA, bB, D, f i
	var bC, n, bD, aM, bE, bF, E, g, bG, o, bH, aN, bI, bJ, bK, q i
	var bL, aO, bM, bN, bO, r, bP, aP, bQ, bR, aQ, as, bS, at, bT, bU i
	var bV, bW, bX, aR, bY, s, bZ, O, b0, aS, au, b1, ae, aT, av, b2 i
	var aU, U, L, aV, aW, aw, b3, aX, ax, b4, ay, aY, b5, t, aZ, az i
	var af, b6, a0, aA, b7, ag, aB, b8, ah, P, V, a1, a2, aC, b9, a3 i
	var aD, ca, ai, aj, W, cb, a4, a5, cc i
	_, _ = bi, bx
	a6 = m.G0
	x = a6 - 176
	m.G0 = x
	X = l0
	e = l1
	Y = l3
	Z = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = X
	Q = Z
	aa = 1 - Y
q:
	ak = e - a
	aE = base.I32_div_s(ak, i(168))
	switch aE {
	case 0, 1:
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
	if 4031 < ak {
		goto v
	}
	if Q&1 == 0 {
		goto w
	}
	br = m.G0
	S = br - 176
	m.G0 = S
	if a == e {
		goto k
	}
	ao = 0
	ap = a
x:
	ab = ap + 168
	if ab == e {
		goto k
	}
	bs = Fn38980(m, l2, ab, ap)
	c = m.M
	if bs == 0 {
		goto y
	}
	base.MemoryCopy(m, S+8, ab, i(168))
	ac = ao
z:
	aH = a + ac
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ac != 0 {
		goto A
	}
	aK = a
B:
	base.MemoryCopy(m, aK, S+8, i(164))
y:
	ao = ao + 168
	ap = ab
	goto x
C:
	m.G0 = x + 176
	return
a:
	goto C
D:
	aY = x + 8
	b5 = m.G0
	t = b5 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	aZ = 0
E:
	az = aZ + 168
	af = az + a
	b6 = Fn38980(m, l2, af, t)
	c = m.M
	if b6 != 0 {
		aZ = az
		goto E
	}
	if az == 168 {
		goto F
	}
	a0 = e
G:
	aA = a0 + -168
	b7 = Fn38980(m, l2, aA, t)
	c = m.M
	if b7 == 0 {
		a0 = aA
		goto G
	}
	ah = aA
l:
	P = af
	V = ah
H:
	if u(V) <= u(P) {
		goto I
	}
	a1 = 168
	base.MemoryCopy(m, t+a1, P, a1)
	base.MemoryCopy(m, P, V, i(164))
	base.MemoryCopy(m, V, t+168, i(164))
	a2 = P
J:
	aC = a2 + 168
	b9 = Fn38980(m, l2, aC, t)
	c = m.M
	if b9 != 0 {
		a2 = aC
		goto J
	}
	a3 = V
K:
	aD = a3 + -168
	ca = Fn38980(m, l2, aD, t)
	c = m.M
	if ca == 0 {
		a3 = aD
		goto K
	}
	P = aC
	V = aD
	goto H
u:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bm = m.G0
	w = bm - 176
	m.G0 = w
	Fn38982(m, a, H, J, K, l2)
	c = m.M
	bn = Fn38980(m, l2, an, K)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bo = Fn38980(m, l2, K, J)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bp = Fn38980(m, l2, J, H)
	c = m.M
	if bp == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bq = Fn38980(m, l2, H, a)
	c = m.M
	if bq == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
t:
	F = a + 168
	G = a + 336
	am = e + -168
	bh = m.G0
	C = bh - 176
	m.G0 = C
	bi = Fn38981(m, a, F, G, l2)
	c = m.M
	bj = Fn38980(m, l2, am, G)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bk = Fn38980(m, l2, G, F)
	c = m.M
	if bk == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bl = Fn38980(m, l2, F, a)
	c = m.M
	if bl == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
s:
	j = a + 168
	A = e + -168
	bd = m.G0
	k = bd - 176
	m.G0 = k
	be = Fn38980(m, l2, j, a)
	c = m.M
	aG = Fn38980(m, l2, A, j)
	c = m.M
	if be != 0 {
		goto L
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bf = Fn38980(m, l2, j, a)
	c = m.M
	if bf == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
r:
	R = e + -168
	a7 = m.G0
	al = a7 - 16
	m.G0 = al
	a8 = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 104, 4)))
	a9 = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if a8 != a9 {
		goto M
	}
	ba = Fn38990(m, al+15, R, a)
	c = m.M
	aF = ba
N:
	m.G0 = al + 16
	if aF == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, R, i(164))
	base.MemoryCopy(m, R, x+8, i(164))
	goto a
M:
	bb = *I(p.Add(c, base.MemoryEA(m, v(u(R)), 160, 4)))
	bc = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aF = base.B2i32(bb < bc)
	goto N
L:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	bg = Fn38980(m, l2, A, j)
	c = m.M
	if bg == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
v:
	if aa != 1 {
		goto O
	}
	if a == e {
		goto P
	}
	bx = Fn38991(m, a, e, e, l2)
	c = m.M
P:
	goto a
w:
	bu = m.G0
	T = bu - 176
	m.G0 = T
	if a == e {
		goto m
	}
	aq = a
	ar = a + -168
Q:
	ad = aq + 168
	if ad == e {
		goto m
	}
	bv = Fn38980(m, l2, ad, aq)
	c = m.M
	if bv == 0 {
		goto R
	}
	base.MemoryCopy(m, T+8, ad, i(168))
	N = ar
S:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bw = Fn38980(m, l2, T+8, N)
	c = m.M
	if bw != 0 {
		N = N + -168
		goto S
	}
	base.MemoryCopy(m, N+168, T+8, i(164))
R:
	aq = ad
	ar = ar + 168
	goto Q
k:
	m.G0 = S + 176
	goto a
T:
	aK = aJ + 168
	goto B
A:
	aI = ac + -168
	aJ = aI + a
	bt = Fn38980(m, l2, S+8, aJ)
	c = m.M
	if bt != 0 {
		ac = aI
		goto z
	}
	goto T
m:
	m.G0 = T + 176
	goto a
O:
	d = a + i(u(aE)>>1)*168
	if u(ak) < 21505 {
		goto U
	}
	by = m.G0
	l = by - 176
	m.G0 = l
	bz = Fn38980(m, l2, d, a)
	c = m.M
	aL = Fn38980(m, l2, h, d)
	c = m.M
	if bz != 0 {
		goto V
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	bA = Fn38980(m, l2, d, a)
	c = m.M
	if bA == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bC = m.G0
	n = bC - 176
	m.G0 = n
	bD = Fn38980(m, l2, f, D)
	c = m.M
	aM = Fn38980(m, l2, z, f)
	c = m.M
	if bD != 0 {
		goto W
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bE = Fn38980(m, l2, f, D)
	c = m.M
	if bE == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bG = m.G0
	o = bG - 176
	m.G0 = o
	bH = Fn38980(m, l2, g, E)
	c = m.M
	aN = Fn38980(m, l2, y, g)
	c = m.M
	if bH != 0 {
		goto X
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bI = Fn38980(m, l2, g, E)
	c = m.M
	if bI == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bK = m.G0
	q = bK - 176
	m.G0 = q
	bL = Fn38980(m, l2, d, f)
	c = m.M
	aO = Fn38980(m, l2, g, d)
	c = m.M
	if bL != 0 {
		goto Y
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bM = Fn38980(m, l2, d, f)
	c = m.M
	if bM == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
Z:
	aQ = Q & 1
	if aQ != 0 {
		goto n
	}
	as = a + -168
	bS = m.G0
	at = bS - 16
	m.G0 = at
	bT = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 104, 4)))
	bU = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 4)))
	if bT != bU {
		goto aa
	}
	bV = Fn38990(m, at+15, as, a)
	c = m.M
	aR = bV
ab:
	m.G0 = at + 16
	if aR != 0 {
		goto n
	}
	bY = m.G0
	s = bY - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bZ = Fn38980(m, l2, s, e+-168)
	c = m.M
	if bZ != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ae = O
		goto o
	}
	b0 = Fn38980(m, l2, s, O)
	c = m.M
	if b0 == 0 {
		O = O + 168
		goto ad
	}
	ae = O
o:
	if u(e) <= u(ae) {
		aU = e
		goto ae
	}
	aT = e
af:
	av = aT + -168
	b2 = Fn38980(m, l2, s, av)
	c = m.M
	if b2 != 0 {
		aT = av
		goto af
	}
	aU = av
ae:
	U = aU
	L = ae
ag:
	if u(U) <= u(L) {
		goto ah
	}
	aV = 168
	base.MemoryCopy(m, s+aV, L, aV)
	base.MemoryCopy(m, L, U, i(164))
	base.MemoryCopy(m, U, s+168, i(164))
	aW = L
ai:
	aw = aW + 168
	b3 = Fn38980(m, l2, s, aw)
	c = m.M
	if b3 == 0 {
		aW = aw
		goto ai
	}
	aX = U
aj:
	ax = aX + -168
	b4 = Fn38980(m, l2, s, ax)
	c = m.M
	if b4 != 0 {
		aX = ax
		goto aj
	}
	U = ax
	L = aw
	goto ag
U:
	bO = m.G0
	r = bO - 176
	m.G0 = r
	bP = Fn38980(m, l2, a, d)
	c = m.M
	aP = Fn38980(m, l2, h, a)
	c = m.M
	if bP != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bQ = Fn38980(m, l2, a, d)
	c = m.M
	if bQ == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto Z
V:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bB = Fn38980(m, l2, h, d)
	c = m.M
	if bB == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
W:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bF = Fn38980(m, l2, z, f)
	c = m.M
	if bF == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
X:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bJ = Fn38980(m, l2, y, g)
	c = m.M
	if bJ == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Y:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bN = Fn38980(m, l2, g, d)
	c = m.M
	if bN == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bR = Fn38980(m, l2, h, a)
	c = m.M
	if bR == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
n:
	goto D
aa:
	bW = *I(p.Add(c, base.MemoryEA(m, v(u(as)), 160, 4)))
	bX = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4)))
	aR = base.B2i32(bW < bX)
	goto ab
al:
	a = L
	Q = 0
	aa = aa + 1
	goto q
ac:
	aS = a
am:
	au = aS + 168
	b1 = Fn38980(m, l2, s, au)
	c = m.M
	if b1 == 0 {
		aS = au
		goto am
	}
	ae = au
	goto o
ah:
	ay = L + -168
	if a == ay {
		goto an
	}
	base.MemoryCopy(m, a, ay, i(164))
an:
	base.MemoryCopy(m, ay, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	aj = 0 - aa
	W = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	cb = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if cb != 1 {
		goto p
	}
	a4 = Fn38989(m, a, W, l2)
	c = m.M
	a5 = W + 168
	cc = Fn38989(m, a5, e, l2)
	c = m.M
	if cc == 0 {
		goto ap
	}
	if a4 == 0 {
		X = a
		e = W
		Y = aj
		Z = Q
		goto i
	}
	goto a
F:
	ag = e
aq:
	if u(ag) <= u(af) {
		ah = ag
		goto l
	}
	aB = ag + -168
	b8 = Fn38980(m, l2, aB, t)
	c = m.M
	if b8 == 0 {
		ag = aB
		goto aq
	}
	ah = aB
	goto l
I:
	ai = P + -168
	if a == ai {
		goto ar
	}
	base.MemoryCopy(m, a, ai, i(164))
ar:
	base.MemoryCopy(m, ai, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aY)), 4, 1))) = b(base.B2i32(u(ah) <= u(af)))
	*I(p.Add(c, u(aY))) = ai
	m.G0 = t + 336
	goto ao
p:
	Fn38979(m, a, W, l2, aj, aQ)
	c = m.M
	X = W + 168
	Y = aj
	Z = 0
	goto i
ap:
	if a4 == 0 {
		goto p
	}
	X = a5
	Y = aj
	Z = Q
	goto i
}
func Fn39021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var a7, x, W, e, X, Y, y, z, h, a, Q, Z, aj, aD, ak, aE i
	var aF, a8, a9, ba, al, j, A, bb, k, bc, aG, bd, be, F, G, am i
	var bf, C, bg, bh, bi, bj, H, J, K, an, bk, w, bl, bm, bn, bo i
	var bp, R, ao, ap, aa, bq, ab, aH, aI, aJ, br, aK, bs, S, aq, ar i
	var ac, bt, N, bu, bv, d, bw, l, bx, aL, by, bz, D, f, bA, n i
	var bB, aM, bC, bD, E, g, bE, o, bF, aN, bG, bH, bI, q, bJ, aO i
	var bK, bL, bM, r, bN, aP, bO, bP, aQ, aR, aS, bQ, bR, bS, as, bT i
	var s, bU, O, bV, aT, at, bW, ad, aU, au, bX, aV, T, L, aW, aX i
	var av, bY, aY, aw, bZ, ax, aZ, b0, t, a0, ay, ae, b1, a1, az, b2 i
	var af, aA, b3, ag, P, U, a2, a3, aB, b4, a4, aC, b5, ah, ai, V i
	var b6, a5, a6, b7 i
	_, _ = bg, bv
	a7 = m.G0
	x = a7 - 176
	m.G0 = x
	W = l0
	e = l1
	X = l3
	Y = l4
i:
	y = e + -504
	z = e + -336
	h = e + -168
	a = W
	Q = Y
	Z = 1 - X
s:
	aj = e - a
	aD = base.I32_div_s(aj, i(168))
	switch aD {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 4031 < aj {
		goto x
	}
	if Q&1 == 0 {
		goto y
	}
	bp = m.G0
	R = bp - 176
	m.G0 = R
	if a == e {
		goto k
	}
	ao = 0
	ap = a
z:
	aa = ap + 168
	if aa == e {
		goto k
	}
	bq = Fn39022(m, l2, aa, ap)
	c = m.M
	if bq == 0 {
		goto A
	}
	base.MemoryCopy(m, R+8, aa, i(168))
	ab = ao
B:
	aH = a + ab
	base.MemoryCopy(m, aH+168, aH, i(164))
	if ab != 0 {
		goto C
	}
	aK = a
D:
	base.MemoryCopy(m, aK, R+8, i(164))
A:
	ao = ao + 168
	ap = aa
	goto z
E:
	m.G0 = x + 176
	return
a:
	goto E
F:
	aZ = x + 8
	b0 = m.G0
	t = b0 - 336
	m.G0 = t
	base.MemoryCopy(m, t, a, i(168))
	a0 = 0
G:
	ay = a0 + 168
	ae = ay + a
	b1 = Fn39022(m, l2, ae, t)
	c = m.M
	if b1 != 0 {
		a0 = ay
		goto G
	}
	if ay == 168 {
		goto H
	}
	a1 = e
I:
	az = a1 + -168
	b2 = Fn39022(m, l2, az, t)
	c = m.M
	if b2 == 0 {
		a1 = az
		goto I
	}
	ag = az
l:
	P = ae
	U = ag
J:
	if u(U) <= u(P) {
		goto K
	}
	a2 = 168
	base.MemoryCopy(m, t+a2, P, a2)
	base.MemoryCopy(m, P, U, i(164))
	base.MemoryCopy(m, U, t+168, i(164))
	a3 = P
L:
	aB = a3 + 168
	b4 = Fn39022(m, l2, aB, t)
	c = m.M
	if b4 != 0 {
		a3 = aB
		goto L
	}
	a4 = U
M:
	aC = a4 + -168
	b5 = Fn39022(m, l2, aC, t)
	c = m.M
	if b5 == 0 {
		a4 = aC
		goto M
	}
	P = aB
	U = aC
	goto J
w:
	H = a + 168
	J = a + 336
	K = a + 504
	an = e + -168
	bk = m.G0
	w = bk - 176
	m.G0 = w
	Fn39024(m, a, H, J, K, l2)
	c = m.M
	bl = Fn39022(m, l2, an, K)
	c = m.M
	if bl == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, K, i(168))
	base.MemoryCopy(m, K, an, i(164))
	base.MemoryCopy(m, an, w+8, i(164))
	bm = Fn39022(m, l2, K, J)
	c = m.M
	if bm == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, J, i(168))
	base.MemoryCopy(m, J, K, i(164))
	base.MemoryCopy(m, K, w+8, i(164))
	bn = Fn39022(m, l2, J, H)
	c = m.M
	if bn == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, H, i(168))
	base.MemoryCopy(m, H, J, i(164))
	base.MemoryCopy(m, J, w+8, i(164))
	bo = Fn39022(m, l2, H, a)
	c = m.M
	if bo == 0 {
		goto h
	}
	base.MemoryCopy(m, w+8, a, i(168))
	base.MemoryCopy(m, a, H, i(164))
	base.MemoryCopy(m, H, w+8, i(164))
h:
	m.G0 = w + 176
	goto a
v:
	F = a + 168
	G = a + 336
	am = e + -168
	bf = m.G0
	C = bf - 176
	m.G0 = C
	bg = Fn39023(m, a, F, G, l2)
	c = m.M
	bh = Fn39022(m, l2, am, G)
	c = m.M
	if bh == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, G, i(168))
	base.MemoryCopy(m, G, am, i(164))
	base.MemoryCopy(m, am, C+8, i(164))
	bi = Fn39022(m, l2, G, F)
	c = m.M
	if bi == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, F, i(168))
	base.MemoryCopy(m, F, G, i(164))
	base.MemoryCopy(m, G, C+8, i(164))
	bj = Fn39022(m, l2, F, a)
	c = m.M
	if bj == 0 {
		goto j
	}
	base.MemoryCopy(m, C+8, a, i(168))
	base.MemoryCopy(m, a, F, i(164))
	base.MemoryCopy(m, F, C+8, i(164))
j:
	m.G0 = C + 176
	goto a
u:
	j = a + 168
	A = e + -168
	bb = m.G0
	k = bb - 176
	m.G0 = k
	bc = Fn39022(m, l2, j, a)
	c = m.M
	aG = Fn39022(m, l2, A, j)
	c = m.M
	if bc != 0 {
		goto N
	}
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	bd = Fn39022(m, l2, j, a)
	c = m.M
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
b:
	m.G0 = k + 176
	goto a
t:
	ak = e + -168
	aE = e + -68
	aF = a + 100
	a8 = Fn29683(m, aE, aF)
	c = m.M
	if a8 == 0 {
		goto O
	}
	al = 1
m:
	if al == 0 {
		goto a
	}
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, ak, i(164))
	base.MemoryCopy(m, ak, x+8, i(164))
	goto a
O:
	a9 = Fn29684(m, aE, aF)
	c = m.M
	if a9 == 0 {
		al = 0
		goto m
	}
	ba = Fn39032(m, ak, a)
	c = m.M
	al = ba
	goto m
N:
	if aG != 0 {
		base.MemoryCopy(m, k+8, a, i(168))
		base.MemoryCopy(m, a, A, i(164))
		base.MemoryCopy(m, A, k+8, i(164))
		goto b
	}
	base.MemoryCopy(m, k+8, a, i(168))
	base.MemoryCopy(m, a, j, i(164))
	base.MemoryCopy(m, j, k+8, i(164))
	be = Fn39022(m, l2, A, j)
	c = m.M
	if be == 0 {
		goto b
	}
	base.MemoryCopy(m, k+8, j, i(168))
	base.MemoryCopy(m, j, A, i(164))
	base.MemoryCopy(m, A, k+8, i(164))
	goto b
x:
	if Z != 1 {
		goto P
	}
	if a == e {
		goto Q
	}
	bv = Fn39033(m, a, e, e, l2)
	c = m.M
Q:
	goto a
y:
	bs = m.G0
	S = bs - 176
	m.G0 = S
	if a == e {
		goto n
	}
	aq = a
	ar = a + -168
R:
	ac = aq + 168
	if ac == e {
		goto n
	}
	bt = Fn39022(m, l2, ac, aq)
	c = m.M
	if bt == 0 {
		goto S
	}
	base.MemoryCopy(m, S+8, ac, i(168))
	N = ar
T:
	base.MemoryCopy(m, N+336, N+168, i(164))
	bu = Fn39022(m, l2, S+8, N)
	c = m.M
	if bu != 0 {
		N = N + -168
		goto T
	}
	base.MemoryCopy(m, N+168, S+8, i(164))
S:
	aq = ac
	ar = ar + 168
	goto R
k:
	m.G0 = R + 176
	goto a
U:
	aK = aJ + 168
	goto D
C:
	aI = ab + -168
	aJ = aI + a
	br = Fn39022(m, l2, R+8, aJ)
	c = m.M
	if br != 0 {
		ab = aI
		goto B
	}
	goto U
n:
	m.G0 = S + 176
	goto a
P:
	d = a + i(u(aD)>>1)*168
	if u(aj) < 21505 {
		goto V
	}
	bw = m.G0
	l = bw - 176
	m.G0 = l
	bx = Fn39022(m, l2, d, a)
	c = m.M
	aL = Fn39022(m, l2, h, d)
	c = m.M
	if bx != 0 {
		goto W
	}
	if aL == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	by = Fn39022(m, l2, d, a)
	c = m.M
	if by == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
c:
	m.G0 = l + 176
	D = a + 168
	f = d + -168
	bA = m.G0
	n = bA - 176
	m.G0 = n
	bB = Fn39022(m, l2, f, D)
	c = m.M
	aM = Fn39022(m, l2, z, f)
	c = m.M
	if bB != 0 {
		goto X
	}
	if aM == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	bC = Fn39022(m, l2, f, D)
	c = m.M
	if bC == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
d:
	m.G0 = n + 176
	E = a + 336
	g = d + 168
	bE = m.G0
	o = bE - 176
	m.G0 = o
	bF = Fn39022(m, l2, g, E)
	c = m.M
	aN = Fn39022(m, l2, y, g)
	c = m.M
	if bF != 0 {
		goto Y
	}
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	bG = Fn39022(m, l2, g, E)
	c = m.M
	if bG == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
e:
	m.G0 = o + 176
	bI = m.G0
	q = bI - 176
	m.G0 = q
	bJ = Fn39022(m, l2, d, f)
	c = m.M
	aO = Fn39022(m, l2, g, d)
	c = m.M
	if bJ != 0 {
		goto Z
	}
	if aO == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	bK = Fn39022(m, l2, d, f)
	c = m.M
	if bK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
f:
	m.G0 = q + 176
	base.MemoryCopy(m, x+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, x+8, i(164))
aa:
	aQ = Q & 1
	if aQ != 0 {
		goto o
	}
	aR = a + -68
	aS = a + 100
	bQ = Fn29683(m, aR, aS)
	c = m.M
	if bQ == 0 {
		goto ab
	}
	as = 1
p:
	if as != 0 {
		goto o
	}
	bT = m.G0
	s = bT - 336
	m.G0 = s
	base.MemoryCopy(m, s, a, i(168))
	bU = Fn39022(m, l2, s, e+-168)
	c = m.M
	if bU != 0 {
		goto ac
	}
	O = a + 168
ad:
	if u(e) <= u(O) {
		ad = O
		goto q
	}
	bV = Fn39022(m, l2, s, O)
	c = m.M
	if bV == 0 {
		O = O + 168
		goto ad
	}
	ad = O
q:
	if u(e) <= u(ad) {
		aV = e
		goto ae
	}
	aU = e
af:
	au = aU + -168
	bX = Fn39022(m, l2, s, au)
	c = m.M
	if bX != 0 {
		aU = au
		goto af
	}
	aV = au
ae:
	T = aV
	L = ad
ag:
	if u(T) <= u(L) {
		goto ah
	}
	aW = 168
	base.MemoryCopy(m, s+aW, L, aW)
	base.MemoryCopy(m, L, T, i(164))
	base.MemoryCopy(m, T, s+168, i(164))
	aX = L
ai:
	av = aX + 168
	bY = Fn39022(m, l2, s, av)
	c = m.M
	if bY == 0 {
		aX = av
		goto ai
	}
	aY = T
aj:
	aw = aY + -168
	bZ = Fn39022(m, l2, s, aw)
	c = m.M
	if bZ != 0 {
		aY = aw
		goto aj
	}
	T = aw
	L = av
	goto ag
V:
	bM = m.G0
	r = bM - 176
	m.G0 = r
	bN = Fn39022(m, l2, a, d)
	c = m.M
	aP = Fn39022(m, l2, h, a)
	c = m.M
	if bN != 0 {
		goto ak
	}
	if aP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	bO = Fn39022(m, l2, a, d)
	c = m.M
	if bO == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
g:
	m.G0 = r + 176
	goto aa
W:
	if aL != 0 {
		base.MemoryCopy(m, l+8, a, i(168))
		base.MemoryCopy(m, a, h, i(164))
		base.MemoryCopy(m, h, l+8, i(164))
		goto c
	}
	base.MemoryCopy(m, l+8, a, i(168))
	base.MemoryCopy(m, a, d, i(164))
	base.MemoryCopy(m, d, l+8, i(164))
	bz = Fn39022(m, l2, h, d)
	c = m.M
	if bz == 0 {
		goto c
	}
	base.MemoryCopy(m, l+8, d, i(168))
	base.MemoryCopy(m, d, h, i(164))
	base.MemoryCopy(m, h, l+8, i(164))
	goto c
X:
	if aM != 0 {
		base.MemoryCopy(m, n+8, D, i(168))
		base.MemoryCopy(m, D, z, i(164))
		base.MemoryCopy(m, z, n+8, i(164))
		goto d
	}
	base.MemoryCopy(m, n+8, D, i(168))
	base.MemoryCopy(m, D, f, i(164))
	base.MemoryCopy(m, f, n+8, i(164))
	bD = Fn39022(m, l2, z, f)
	c = m.M
	if bD == 0 {
		goto d
	}
	base.MemoryCopy(m, n+8, f, i(168))
	base.MemoryCopy(m, f, z, i(164))
	base.MemoryCopy(m, z, n+8, i(164))
	goto d
Y:
	if aN != 0 {
		base.MemoryCopy(m, o+8, E, i(168))
		base.MemoryCopy(m, E, y, i(164))
		base.MemoryCopy(m, y, o+8, i(164))
		goto e
	}
	base.MemoryCopy(m, o+8, E, i(168))
	base.MemoryCopy(m, E, g, i(164))
	base.MemoryCopy(m, g, o+8, i(164))
	bH = Fn39022(m, l2, y, g)
	c = m.M
	if bH == 0 {
		goto e
	}
	base.MemoryCopy(m, o+8, g, i(168))
	base.MemoryCopy(m, g, y, i(164))
	base.MemoryCopy(m, y, o+8, i(164))
	goto e
Z:
	if aO != 0 {
		base.MemoryCopy(m, q+8, f, i(168))
		base.MemoryCopy(m, f, g, i(164))
		base.MemoryCopy(m, g, q+8, i(164))
		goto f
	}
	base.MemoryCopy(m, q+8, f, i(168))
	base.MemoryCopy(m, f, d, i(164))
	base.MemoryCopy(m, d, q+8, i(164))
	bL = Fn39022(m, l2, g, d)
	c = m.M
	if bL == 0 {
		goto f
	}
	base.MemoryCopy(m, q+8, d, i(168))
	base.MemoryCopy(m, d, g, i(164))
	base.MemoryCopy(m, g, q+8, i(164))
	goto f
ak:
	if aP != 0 {
		base.MemoryCopy(m, r+8, d, i(168))
		base.MemoryCopy(m, d, h, i(164))
		base.MemoryCopy(m, h, r+8, i(164))
		goto g
	}
	base.MemoryCopy(m, r+8, d, i(168))
	base.MemoryCopy(m, d, a, i(164))
	base.MemoryCopy(m, a, r+8, i(164))
	bP = Fn39022(m, l2, h, a)
	c = m.M
	if bP == 0 {
		goto g
	}
	base.MemoryCopy(m, r+8, a, i(168))
	base.MemoryCopy(m, a, h, i(164))
	base.MemoryCopy(m, h, r+8, i(164))
	goto g
o:
	goto F
ab:
	bR = Fn29684(m, aR, aS)
	c = m.M
	if bR == 0 {
		as = 0
		goto p
	}
	bS = Fn39032(m, a+-168, a)
	c = m.M
	as = bS
	goto p
al:
	a = L
	Q = 0
	Z = Z + 1
	goto s
ac:
	aT = a
am:
	at = aT + 168
	bW = Fn39022(m, l2, s, at)
	c = m.M
	if bW == 0 {
		aT = at
		goto am
	}
	ad = at
	goto q
ah:
	ax = L + -168
	if a == ax {
		goto an
	}
	base.MemoryCopy(m, a, ax, i(164))
an:
	base.MemoryCopy(m, ax, s, i(164))
	m.G0 = s + 336
	goto al
ao:
	ai = 0 - Z
	V = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 8, 4)))
	b6 = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 12, 1))))
	if b6 != 1 {
		goto r
	}
	a5 = Fn39031(m, a, V, l2)
	c = m.M
	a6 = V + 168
	b7 = Fn39031(m, a6, e, l2)
	c = m.M
	if b7 == 0 {
		goto ap
	}
	if a5 == 0 {
		W = a
		e = V
		X = ai
		Y = Q
		goto i
	}
	goto a
H:
	af = e
aq:
	if u(af) <= u(ae) {
		ag = af
		goto l
	}
	aA = af + -168
	b3 = Fn39022(m, l2, aA, t)
	c = m.M
	if b3 == 0 {
		af = aA
		goto aq
	}
	ag = aA
	goto l
K:
	ah = P + -168
	if a == ah {
		goto ar
	}
	base.MemoryCopy(m, a, ah, i(164))
ar:
	base.MemoryCopy(m, ah, t, i(164))
	*B(p.Add(c, base.MemoryEA(m, v(u(aZ)), 4, 1))) = b(base.B2i32(u(ag) <= u(ae)))
	*I(p.Add(c, u(aZ))) = ah
	m.G0 = t + 336
	goto ao
r:
	Fn39021(m, a, V, l2, ai, aQ)
	c = m.M
	W = V + 168
	X = ai
	Y = 0
	goto i
ap:
	if a5 == 0 {
		goto r
	}
	W = a6
	X = ai
	Y = Q
	goto i
}
func Fn40442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.M
	var O, a, P, Q, R, S, s, T, U, V, W, t, X, c, k, Y i
	var l, w, Z, x, aa, ab, ac, n, y, ad, ae, af, ag, z, ah, ai i
	var e, o, aj, f, A, ak, C, E, F, al, am, an, G, q, ao, ap i
	var aq, g, H, h, K i
	var ar, L, as, at, N d
	var r, au, av, aw j
	_, _ = Y, aj
	O = m.G0
	a = O - 272
	m.G0 = a
	base.MemoryCopy(m, a+112, l0, i(48))
	base.MemoryCopy(m, a+176, l1, i(48))
	P = Fn40752(m, a+112, a+176)
	b = m.M
	if P^1 == 0 {
		goto b
	}
	Fn40751(m, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 4)))
	S = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 4)))
	if R != S {
		goto b
	}
	s = *I(p.Add(b, v(u(a))+144))
	T = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 4)))
	if s != T {
		goto b
	}
	U = *I(p.Add(b, v(u(a))+148))
	if s == U {
		goto e
	}
	V = *I(p.Add(b, v(u(a))+152))
	W = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 4)))
	if V != W {
		goto b
	}
e:
	t = a + 176
	X = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = *I(p.Add(b, u(l0)))
	k = *I(p.Add(b, v(u(l0))+8))
	Y = base.B2i32(c == k)
	if c == k {
		goto f
	}
	l = c
g:
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 4))) = l
	if c == k {
		goto h
	}
	w = l0 + 4
i:
	Z = i(*B(p.Add(b, base.MemoryEA(m, v(u(w)), 0, 1))))
	if Z&1 != 0 {
		goto j
	}
	x = 24
k:
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 4, 4))) = l + x
	ar = Fn40833(m, a+176, l2, l3)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	N = ar
l:
	m.G0 = a + 272
	return N
b:
	Fn40440(m, a+176, l2)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn40441(m, a+112, l2)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 8))) = r
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 264, 8))) = r
	au = *J(p.Add(b, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+240)), 0, 8))) = au
	n = 0
	*I(p.Add(b, v(u(a))+256)) = n
	*J(p.Add(b, v(u(a))+248)) = r
	av = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, v(u(a))+232)) = av
	*I(p.Add(b, v(u(a))+164)) = n
	*I(p.Add(b, v(u(a))+224)) = n
	base.MemoryCopy(m, a+56, l0, i(48))
	base.MemoryCopy(m, a+8, l1, i(48))
	y = a + 232
	ad = Fn40832(m, a+56, a+8, a+164, a+224, y, y)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+256)) = ad
	af = *I(p.Add(b, v(u(a))+164))
	*I(p.Add(b, v(u(a))+248)) = af
	ag = *I(p.Add(b, v(u(a))+224))
	*I(p.Add(b, v(u(a))+252)) = ag
	*J(p.Add(b, v(u(a))+224)) = 0
	z = 1
m:
	ah = Fn40752(m, a+176, a+112)
	b = m.M
	if ah^1 == 0 {
		goto d
	}
	ai = *I(p.Add(b, v(u(a))+216))
	e = *I(p.Add(b, v(u(a))+176))
	o = *I(p.Add(b, v(u(a))+184))
	aj = base.B2i32(e == o)
	if e == o {
		goto n
	}
	f = e
o:
	*I(p.Add(b, v(u(a))+164)) = f
	if e == o {
		goto p
	}
	A = a + 176 | 4
q:
	ak = i(*B(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 1))))
	C = 1
	*I(p.Add(b, v(u(a))+172)) = C
	if ak&C != 0 {
		goto r
	}
	E = 24
s:
	F = f + E
	*I(p.Add(b, v(u(a))+168)) = F
	Fn40758(m, a+232, a+164, a+224)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+168)) = F
	*I(p.Add(b, v(u(a))+164)) = f
	L = Fn40759(m, a+224, a+164, l3)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	as = *D(p.Add(b, v(u(a))+104))
	if (z|base.F64_lt(L, as))&1 == 0 {
		goto t
	}
	*D(p.Add(b, v(u(a))+104)) = L
	an = m.G0
	G = 16
	q = an - G
	m.G0 = q
	ao = Fn29441(m, a+104, a+264, q+15)
	b = m.M
	m.G0 = q + G
	if ao != 0 {
		goto d
	}
t:
	Fn40751(m, a+176)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	z = 0
	goto m
a:
	return d(0)
f:
	l = X
	goto g
h:
	w = l0 + 44
	goto i
j:
	x = 0
	goto k
d:
	h = a + 232
	K = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 24, 4)))
	if K == 0 {
		goto u
	}
	Fn40786(m, K, h)
	b = m.M
	*I(p.Add(b, v(u(h))+24)) = 0
u:
	*J(p.Add(b, v(u(h))+16)) = 0
	at = *D(p.Add(b, v(u(a))+104))
	N = at
	goto l
c:
	aq = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = a + 232
	H = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 24, 4)))
	if H == 0 {
		goto v
	}
	Fn40786(m, H, g)
	b = m.M
	*I(p.Add(b, v(u(g))+24)) = 0
v:
	*J(p.Add(b, v(u(g))+16)) = 0
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
n:
	f = ai
	goto o
p:
	A = a + 220
	goto q
r:
	E = 0
	goto s
}
func Fn42120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, x, ac, aE, aF, y, ad, aG, H, z i
	var h, aH, ae, an, I, K, k, ao, ap, aI, aJ, A, af, aK, aL, B i
	var ag, aM, aN, C, ah, aO, aP, E, ai, aQ, aR, F, aj, aS, aT, G i
	var ak, aU i
	var e, aV, L, N, aW, aX, aY, aZ, l, a0, O, P, a1, a2, a3, a4 d
	var n, a5, a6, a7, a8, a9, ba, bb, al, aq, ar, bc, bd, be, bf, as d
	var bg, c, at, bh, Q, R, bi, bj, bk, bl, o, bm, bn, S, T, bo d
	var bp, bq, br, q, bs, au, bt, f, bu, U, V, bv, bw, bx, by, r d
	var bz, bA, W, X, bB, bC, bD, bE, s, bF, av, bG, g, bH, Y, Z d
	var bI, bJ, bK, bL, t, bM, bN, aa, ab, bO, bP, bQ, bR, w, bS, am d
	var aw, bT, bU, ax d
	var bV, bW j
	ay = m.G0
	b = ay - 96
	m.G0 = b
	az = base.AtomicLoad32_8u(m, i(0), i(18372896))
	if az&1 != 0 {
		goto j
	}
	aA = Fn8947(m, 18372896)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto i
	}
	if aA == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372888, 8))) = 4599676419421066581
	Fn8949(m, 18372896)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto i
	}
j:
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aD = m.G0
	x = aD - 16
	m.G0 = x
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto m
	}
	if u(ac) < 1045430272 {
		l = e
		goto a
	}
	aV = Fn11985(m, e, d(0), 0)
	a = m.M
	l = aV
a:
	m.G0 = x + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = l
	aF = m.G0
	y = aF - 16
	m.G0 = y
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto n
	}
	if u(ad) < 1044816030 {
		n = d(1)
		goto b
	}
	a0 = Fn11982(m, e, d(0))
	a = m.M
	n = a0
b:
	m.G0 = y + 16
	*D(p.Add(a, v(u(b))+80)) = n
	H = -216
	z = b + 32
o:
	if H == 0 {
		goto p
	}
	a5 = *D(p.Add(a, u(l3)))
	h = l0 + H
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(h+512)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(a5, a6)
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(h+520)), 0, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(a7, a8)
	Fn42117(m, b+16, b+8, h+528, h+536, b+80, b+88, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto i
	}
	ae = z + 8
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = bV
	bW = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = bW
	a9 = *D(p.Add(a, u(z)))
	if base.F64_eq(a9, d(0)) != 0 {
		goto q
	}
	ba = *D(p.Add(a, u(ae)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(h+552)), 0, 8)))
	al = base.F64_sub(ba, bb)
	if base.F64_le(base.F64_abs(al), d(3.141592653589793)) != 0 {
		ar = al
		goto r
	}
	aq = base.F64_add(al, d(3.141592653589793))
	ar = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(aq, d(6.283185307179586))), d(-6.283185307179586)), aq), d(-3.141592653589793))
r:
	*D(p.Add(a, u(ae))) = ar
	H = H + 72
	z = z + 16
	goto o
i:
	return
m:
	if !(u(ac) < 2146435072) {
		l = base.F64_sub(e, e)
		goto a
	}
	aE = Fn11984(m, e, x)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	N = *D(p.Add(a, u(x)))
	switch aE & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	aW = Fn11985(m, N, L, 1)
	a = m.M
	l = aW
	goto a
u:
	aZ = Fn11982(m, N, L)
	a = m.M
	l = base.F64_neg(aZ)
	goto a
t:
	aY = Fn11985(m, N, L, 1)
	a = m.M
	l = base.F64_neg(aY)
	goto a
s:
	aX = Fn11982(m, N, L)
	a = m.M
	l = aX
	goto a
n:
	if !(u(ad) < 2146435072) {
		n = base.F64_sub(e, e)
		goto b
	}
	aG = Fn11984(m, e, y)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = *D(p.Add(a, u(y)))
	switch aG & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	a1 = Fn11982(m, P, O)
	a = m.M
	n = a1
	goto b
x:
	a4 = Fn11985(m, P, O, 1)
	a = m.M
	n = a4
	goto b
w:
	a3 = Fn11982(m, P, O)
	a = m.M
	n = base.F64_neg(a3)
	goto b
v:
	a2 = Fn11985(m, P, O, 1)
	a = m.M
	n = base.F64_neg(a2)
	goto b
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ax
	m.G0 = b + 96
	return
p:
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = be
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bf
	an = 0
	I = an
	K = an
	k = b + 32
y:
	if K == 216 {
		goto z
	}
	ao = I + 1
	if I == 2 {
		goto A
	}
	ap = ao
B:
	as = Fn42118(m, l0+328+K, k, b+32+ap<<4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto i
	}
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	if base.F64_lt(bg, d(0)) != 0 {
		goto C
	}
	c = as
D:
	switch I {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	av = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8)))
	g = base.F64_sub(bG, c)
	aR = m.G0
	F = aR - 16
	m.G0 = F
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto G
	}
	if u(aj) < 1044816030 {
		t = d(1)
		goto c
	}
	bH = Fn11982(m, g, d(0))
	a = m.M
	t = bH
c:
	m.G0 = F + 16
	bM = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_add(base.F64_mul(av, t), bM)
	aT = m.G0
	G = aT - 16
	m.G0 = G
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		goto H
	}
	if u(ak) < 1045430272 {
		w = g
		goto d
	}
	bN = Fn11985(m, g, d(0), 0)
	a = m.M
	w = bN
d:
	m.G0 = G + 16
	bS = *D(p.Add(a, u(l5)))
	am = base.F64_add(base.F64_mul(av, w), bS)
l:
	*D(p.Add(a, u(l5))) = am
	I = ao
	K = K + 72
	k = k + 16
	goto y
q:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(h+560)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bc
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(h+568)), 0, 8)))
	ax = bd
	goto k
z:
	aw = *D(p.Add(a, base.MemoryEA(m, 0, 18372888, 8)))
	bT = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_mul(aw, bT)
	bU = *D(p.Add(a, u(l5)))
	ax = base.F64_mul(aw, bU)
	goto k
A:
	ap = 0
	goto B
C:
	c = base.F64_neg(as)
	goto D
F:
	au = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8)))
	f = base.F64_sub(bt, c)
	aN = m.G0
	C = aN - 16
	m.G0 = C
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		goto I
	}
	if u(ah) < 1044816030 {
		r = d(1)
		goto e
	}
	bu = Fn11982(m, f, d(0))
	a = m.M
	r = bu
e:
	m.G0 = C + 16
	bz = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_sub(bz, base.F64_mul(au, r))
	aP = m.G0
	E = aP - 16
	m.G0 = E
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto J
	}
	if u(ai) < 1045430272 {
		s = f
		goto f
	}
	bA = Fn11985(m, f, d(0), 0)
	a = m.M
	s = bA
f:
	m.G0 = E + 16
	bF = *D(p.Add(a, u(l5)))
	am = base.F64_sub(bF, base.F64_mul(au, s))
	goto l
E:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aJ = m.G0
	A = aJ - 16
	m.G0 = A
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto K
	}
	if u(af) < 1044816030 {
		o = d(1)
		goto g
	}
	bh = Fn11982(m, c, d(0))
	a = m.M
	o = bh
g:
	m.G0 = A + 16
	bm = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_add(base.F64_mul(at, o), bm)
	aL = m.G0
	B = aL - 16
	m.G0 = B
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto L
	}
	if u(ag) < 1045430272 {
		q = c
		goto h
	}
	bn = Fn11985(m, c, d(0), 0)
	a = m.M
	q = bn
h:
	m.G0 = B + 16
	bs = *D(p.Add(a, u(l5)))
	am = base.F64_sub(bs, base.F64_mul(at, q))
	goto l
K:
	if !(u(af) < 2146435072) {
		o = base.F64_sub(c, c)
		goto g
	}
	aK = Fn11984(m, c, A)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	R = *D(p.Add(a, u(A)))
	switch aK & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bi = Fn11982(m, R, Q)
	a = m.M
	o = bi
	goto g
O:
	bl = Fn11985(m, R, Q, 1)
	a = m.M
	o = bl
	goto g
N:
	bk = Fn11982(m, R, Q)
	a = m.M
	o = base.F64_neg(bk)
	goto g
M:
	bj = Fn11985(m, R, Q, 1)
	a = m.M
	o = base.F64_neg(bj)
	goto g
L:
	if !(u(ag) < 2146435072) {
		q = base.F64_sub(c, c)
		goto h
	}
	aM = Fn11984(m, c, B)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	T = *D(p.Add(a, u(B)))
	switch aM & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	bo = Fn11985(m, T, S, 1)
	a = m.M
	q = bo
	goto h
R:
	br = Fn11982(m, T, S)
	a = m.M
	q = base.F64_neg(br)
	goto h
Q:
	bq = Fn11985(m, T, S, 1)
	a = m.M
	q = base.F64_neg(bq)
	goto h
P:
	bp = Fn11982(m, T, S)
	a = m.M
	q = bp
	goto h
I:
	if !(u(ah) < 2146435072) {
		r = base.F64_sub(f, f)
		goto e
	}
	aO = Fn11984(m, f, C)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	V = *D(p.Add(a, u(C)))
	switch aO & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	bv = Fn11982(m, V, U)
	a = m.M
	r = bv
	goto e
U:
	by = Fn11985(m, V, U, 1)
	a = m.M
	r = by
	goto e
T:
	bx = Fn11982(m, V, U)
	a = m.M
	r = base.F64_neg(bx)
	goto e
S:
	bw = Fn11985(m, V, U, 1)
	a = m.M
	r = base.F64_neg(bw)
	goto e
J:
	if !(u(ai) < 2146435072) {
		s = base.F64_sub(f, f)
		goto f
	}
	aQ = Fn11984(m, f, E)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	X = *D(p.Add(a, u(E)))
	switch aQ & 3 {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	}
	bB = Fn11985(m, X, W, 1)
	a = m.M
	s = bB
	goto f
X:
	bE = Fn11982(m, X, W)
	a = m.M
	s = base.F64_neg(bE)
	goto f
W:
	bD = Fn11985(m, X, W, 1)
	a = m.M
	s = base.F64_neg(bD)
	goto f
V:
	bC = Fn11982(m, X, W)
	a = m.M
	s = bC
	goto f
G:
	if !(u(aj) < 2146435072) {
		t = base.F64_sub(g, g)
		goto c
	}
	aS = Fn11984(m, g, F)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	Z = *D(p.Add(a, u(F)))
	switch aS & 3 {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	}
	bI = Fn11982(m, Z, Y)
	a = m.M
	t = bI
	goto c
aa:
	bL = Fn11985(m, Z, Y, 1)
	a = m.M
	t = bL
	goto c
Z:
	bK = Fn11982(m, Z, Y)
	a = m.M
	t = base.F64_neg(bK)
	goto c
Y:
	bJ = Fn11985(m, Z, Y, 1)
	a = m.M
	t = base.F64_neg(bJ)
	goto c
H:
	if !(u(ak) < 2146435072) {
		w = base.F64_sub(g, g)
		goto d
	}
	aU = Fn11984(m, g, G)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ab = *D(p.Add(a, u(G)))
	switch aU & 3 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	}
	bO = Fn11985(m, ab, aa, 1)
	a = m.M
	w = bO
	goto d
ad:
	bR = Fn11982(m, ab, aa)
	a = m.M
	w = base.F64_neg(bR)
	goto d
ac:
	bQ = Fn11985(m, ab, aa, 1)
	a = m.M
	w = base.F64_neg(bQ)
	goto d
ab:
	bP = Fn11982(m, ab, aa)
	a = m.M
	w = bP
	goto d
}
func Fn42214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, q, E, c, F, G, H, K, L, g, N, O, P, Q, R i
	var e, T, U, V, W, X, Y, Z, aa, ab, ac, f, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, r, h, ao, ap, aq, ar, as, s, t i
	var k, w, x, y, at, au, av, aw i
	var ax, z, ay, l, A, B, n, o d
	var az, aA, aB, aC, aD, aE j
	_, _, _, _, _ = Q, R, ar, as, av
	C = m.G0
	b = C - 48
	m.G0 = b
	q = Fn9012(m, 504)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	c = Fn41958(m, q, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10914596
	G = base.AtomicLoad32_8u(m, i(0), i(18373040))
	if G&1 != 0 {
		goto c
	}
	H = Fn8947(m, 18373040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373032, 8))) = 4614256656552045848
	Fn8949(m, 18373040)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
c:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if base.F64_ne(ax, d(0)) != 0 {
		goto e
	}
	g = Fn41819(m, b+28, -34)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = 408021893458
	*I(p.Add(a, v(u(b))+16)) = 566480
	*I(p.Add(a, v(u(b))+12)) = 246263
	Fn41820(m, g, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, u(c))) = 10914228
	m.G0 = b + 48
	return c
b:
	aw = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, q, 504)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
d:
	return 0
a:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	av = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
e:
	e = Fn9646(m, b+28, 328661)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn41898(m, l1, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	if U != 0 {
		goto j
	}
	z = d(0)
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = z
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aa {
		goto l
	}
	ab = *I(p.Add(a, u(e)))
	ac = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
l:
	*J(p.Add(a, v(u(c))+88)) = 4692333547057315840
	f = Fn9646(m, b+28, 393044)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn42215(m, l1, f, b+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto m
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ak {
		goto n
	}
	al = *I(p.Add(a, u(f)))
	am = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
n:
	if ae == 0 {
		goto o
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	r = an + -1
	if 59 < u(r) {
		goto p
	}
	ay = *D(p.Add(a, base.MemoryEA(m, 0, 18373032, 8)))
	y = r
	o = ay
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 4607178815920315512
	*J(p.Add(a, v(u(c))+80)) = 0
	*D(p.Add(a, v(u(c))+72)) = base.F64_sub(base.F64_div(base.F64_mul(o, base.F64_add(base.F64_convert_i32_u(y), d(0.5))), d(30)), o)
	Fn42203(m, c+8, c+296)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
f:
	P = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	Q = Fn8971(m, g+8)
	a = m.M
	R = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto r
	}
	Y = *I(p.Add(a, u(e)))
	Z = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
j:
	z = d(1e+07)
	goto k
m:
	ag = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ah {
		goto s
	}
	ai = *I(p.Add(a, u(f)))
	aj = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
o:
	l = *D(p.Add(a, v(u(c))+72))
	if base.F64_le(base.F64_abs(l), d(3.141592653589793)) != 0 {
		B = l
		goto t
	}
	A = base.F64_add(l, d(3.141592653589793))
	B = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(A, d(6.283185307179586))), d(-6.283185307179586)), A), d(-3.141592653589793))
t:
	s = 0
	n = *D(p.Add(a, base.MemoryEA(m, 0, 18373032, 8)))
	t = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_mul(base.F64_add(B, n), d(30)), n)))
	if s < t {
		goto u
	}
	k = s
v:
	w = 59
	if k < w {
		goto w
	}
	x = w
x:
	y = x
	o = n
	goto q
p:
	h = Fn41819(m, b+28, -35)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+20)) = 399431958876
	*I(p.Add(a, v(u(b))+16)) = 566480
	*I(p.Add(a, v(u(b))+12)) = 246263
	Fn41820(m, h, b+12)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto g
	}
	aq = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10891920
	ar = Fn8971(m, h+8)
	a = m.M
	as = Fn8959(m, h)
	a = m.M
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
u:
	k = t
	goto v
w:
	x = k
	goto x
}
func Fn44808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, Z, b, k, aa, c, ab, ac, ad, C, l, D, n, ae, E, o i
	var q, af, F, r, s, t, G, ag, ah, ai, e, f, aj, H, ak, al i
	var am, an, ao, ap, aq, K, g, L, N, O, w, ar, P, Q, R, S i
	var d, as, T, at, au, U, x, V, y, W, av, aw, X, z, A, ax i
	var Y, ay, h, az i
	var aA, aB j
	_, _ = al, ap
	B = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = B
	if l3 == B {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if k == 0 {
		goto c
	}
	if u(k) < 1073741824 {
		goto e
	}
	Fn44809(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return
d:
	goto b
a:
	ay = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9018(m, h, az-h)
	a = m.M
g:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	return
c:
	F = l2 + 12
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if r != 0 {
		goto i
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+4))
	if t == s {
		goto j
	}
	G = 62 - base.I32_clz((t-s)>>2)<<1
k:
	Fn44812(m, s, t, G, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+4))
	ai = *I(p.Add(a, u(b)))
	e = ai
l:
	if e != ah {
		goto m
	}
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = f
	aj = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, f, aj-f)
	a = m.M
	goto d
e:
	c = Fn44810(m, b+12, k, 0, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ad = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, u(b)))
	l = ad - C
	D = ac - l
	if l == 0 {
		goto n
	}
	base.MemoryCopy(m, D, C, l)
n:
	n = *I(p.Add(a, u(b)))
	*I(p.Add(a, v(u(c))+4)) = n
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*I(p.Add(a, v(u(c))+8)) = n
	ae = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(c))+12)) = ae
	*I(p.Add(a, u(c))) = n
	*I(p.Add(a, u(b))) = D
	*J(p.Add(a, v(u(b))+4)) = aA
	E = *I(p.Add(a, v(u(c))+4))
	o = *I(p.Add(a, v(u(c))+8))
	if E == o {
		goto o
	}
	*I(p.Add(a, v(u(c))+8)) = o + (E-o+3)&-4
o:
	q = *I(p.Add(a, u(c)))
	if q == 0 {
		goto p
	}
	af = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, q, af-q)
	a = m.M
p:
	goto c
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, v(u(b))+8))
	if u(L) <= u(g) {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = K
	Y = g + 4
r:
	*I(p.Add(a, v(u(b))+4)) = Y
	F = r
	goto h
j:
	G = 0
	goto k
m:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = *I(p.Add(a, v(u(l1))+4))
	if ak == 0 {
		goto s
	}
	al = Fn9813(m, l1, 44)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
s:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ap = Fn28764(m, l1, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = e + 4
	goto l
q:
	N = *I(p.Add(a, u(b)))
	O = (g - N) >> 2
	w = O + 1
	if u(w) < 1073741824 {
		goto t
	}
	Fn44809(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
t:
	P = L - N
	Q = P >> 1
	if u(w) < u(Q) {
		goto u
	}
	R = w
v:
	if u(P) < 2147483644 {
		goto w
	}
	S = 1073741823
x:
	d = Fn44810(m, b+12, S, O, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = K
	at = *I(p.Add(a, v(u(b))+16))
	au = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, u(b)))
	x = au - U
	V = at - x
	if x == 0 {
		goto y
	}
	base.MemoryCopy(m, V, U, x)
y:
	y = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	W = T + 4
	*I(p.Add(a, v(u(b))+4)) = W
	*I(p.Add(a, v(u(b))+16)) = y
	*I(p.Add(a, u(b))) = V
	*I(p.Add(a, v(u(b))+20)) = y
	av = *I(p.Add(a, v(u(b))+8))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, v(u(b))+8)) = aw
	*I(p.Add(a, v(u(b))+24)) = av
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if X == z {
		goto z
	}
	*I(p.Add(a, v(u(d))+8)) = z + (X-z+3)&-4
z:
	A = *I(p.Add(a, u(d)))
	if A == 0 {
		goto A
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9018(m, A, ax-A)
	a = m.M
A:
	Y = W
	goto r
u:
	R = Q
	goto v
w:
	S = R
	goto x
}
func Fn45241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, Z, l, e, d, A, aa, g, ab, ac, C, D, o, q, ad, w i
	var ae, E, r, c, af, ag, x, ah, G, ai, H, J, K, aj, ak, al i
	var L, N, O, am, an, h, ao, n, s, P, Q, y, ap, aq, R, t i
	var S, ar, z, as, T, at, au, U, V i
	var W, X f
	var av j
	_ = at
	Y = 0
	Z = m.G0
	l = Z - 16
	m.G0 = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18381580, 4)))
	if d != 0 {
		goto i
	}
	r = Y
a:
	c = Fn52206(m, 16, 1040)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if c == 0 {
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = 0
	*I(p.Add(a, u(l3))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	*I(p.Add(a, u(c))) = x
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 18381592
	W = *F(p.Add(a, base.MemoryEA(m, 0, 18381600, 4)))
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))) = b(G)
	ai = *I(p.Add(a, k[30]))
	X = base.F32_convert_i32_u(ai + G)
	if d == x {
		goto k
	}
	if base.F32_lt(base.F32_mul(W, base.F32_convert_i32_u(d)), X) == 0 {
		n = d
		s = r
		goto c
	}
k:
	H = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	J = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(X, W)))
	if u(J) < u(H) {
		goto l
	}
	K = J
m:
	Fn45264(m, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto n
	}
	h = *I(p.Add(a, k[31]))
	if h&(h+-1) != 0 {
		goto o
	}
	n = h
	s = (h + -1) & e
c:
	P = *I(p.Add(a, k[32]))
	Q = P + s<<2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if y != 0 {
		goto p
	}
	ap = 0
	aq = *I(p.Add(a, k[33]))
	*I(p.Add(a, u(c))) = aq
	*I(p.Add(a, k[33])) = c
	*I(p.Add(a, u(Q))) = 18381588
	R = *I(p.Add(a, u(c)))
	if R == ap {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	S = n + -1
	if n&S != 0 {
		goto q
	}
	z = t & S
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(P+z<<2)), 0, 4))) = c
d:
	T = 1
	at = 0
	au = *I(p.Add(a, k[30]))
	*I(p.Add(a, k[30])) = au + T
	U = c
	V = T
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(V)
	*I(p.Add(a, u(l0))) = U
	m.G0 = l + 16
	return
i:
	A = base.I32_popcnt(d)
	if 1 < u(A) {
		goto s
	}
	g = (d + -1) & e
f:
	ab = 0
	ac = *I(p.Add(a, k[32]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g<<2)), 0, 4)))
	if C == ab {
		r = g
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		r = g
		goto a
	}
	o = D
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == e {
		goto u
	}
	if 1 < u(A) {
		goto v
	}
	w = q & (d + -1)
g:
	if w != g {
		r = g
		goto a
	}
w:
	E = *I(p.Add(a, u(o)))
	if E != 0 {
		o = E
		goto t
	}
	r = g
	goto a
s:
	if u(e) < u(d) {
		g = e
		goto f
	}
	aa = base.I32_rem_u_s(e, d)
	g = aa
	goto f
u:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if ae != e {
		goto w
	}
	U = o
	V = 0
	goto r
v:
	if u(q) < u(d) {
		w = q
		goto g
	}
	ad = base.I32_rem_u_s(q, d)
	w = ad
	goto g
j:
	O = Fn9036(m, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 9706628
	Fn9040(m, O, 9706744, 3542)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
n:
	ak = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 0
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+8)), 4, 1))))
	if al != 1 {
		goto x
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	N = 0
	*I(p.Add(a, v(u(c))+12)) = N
	if L == N {
		goto h
	}
	Fn9058(m, L)
	a = m.M
h:
	Fn9058(m, c)
	a = m.M
y:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
l:
	K = H
	goto m
x:
	if c == 0 {
		goto y
	}
	goto h
o:
	if !(u(h) <= u(e)) {
		n = h
		s = e
		goto c
	}
	ao = base.I32_rem_u_s(e, h)
	n = h
	s = ao
	goto c
p:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(c))) = as
	*I(p.Add(a, u(y))) = c
	goto d
q:
	if u(t) < u(n) {
		z = t
		goto e
	}
	ar = base.I32_rem_u_s(t, n)
	z = ar
	goto e
}
func Fn45602(m *base.Module, l0 int32) {
	var aj u
	a := m.M
	var ak, f, P, al, am, Q, R, c, an, T, ao, q, ap, aq, V, d i
	var ar, as, r, W, at, s, X, e, Y, t, au, av, aw, Z, g, ax i
	var w, x, ay, az, y, aa, l, ab, z, ac, A, aA, C, D, aB, E i
	var F, aC, aD, ad, aE, aF, aG, aH, aI, ae, G, af, H, K, aJ, aK i
	var aL, L, aM, aN, aO, aP, aQ, aR, aS, n, ag, aT, o, h, aU, ah i
	var N, ai, O, aV, aW i
	var aX j
	_, _, _, _, _ = al, aE, aH, aK, aW
	ak = m.G0
	f = ak - 32
	m.G0 = f
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	al = Fn9563(m, P+4, 0)
	a = m.M
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(am)
	Q = *I(p.Add(a, u(l0)))
	R = l0 + 4
	if Q == R {
		goto d
	}
	c = Q
i:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	T = c + 16
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if ao < 0 {
		goto j
	}
	q = T
k:
	ap = Fn9471(m, q, 230721)
	a = m.M
	if ap != 0 {
		goto l
	}
	V = 1
m:
	if V == 0 {
		goto n
	}
	d = Fn9626(m, f+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	W = Fn64572(m, as, 65536, r, r)
	a = m.M
	if W == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
o:
	at = *I(p.Add(a, u(d)))
	s = 0
	X = Fn64572(m, at, 2, s, s)
	a = m.M
	if X == s {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 11031
p:
	e = 27
q:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[34]))), 0, 1))))
	if Y == 47 {
		goto e
	}
	if Y == 92 {
		goto e
	}
	e = e + -1
	goto q
d:
	ag = *I(p.Add(a, v(u(l0))+24))
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(aT)
	o = ag + 4
r:
	aj++
	if aj&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ah = 0
	N = h & 2147483647
	if N == 1 {
		goto s
	}
	ai = h + -1
t:
	if N == 2147483647 {
		goto u
	}
	O = ai
v:
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(h), base.Ui32(O)))
	if h != aV {
		goto r
	}
	if O != 0 {
		goto f
	}
	if aU != 0 {
		goto w
	}
	if -1 < h {
		goto f
	}
w:
	aW = Fn9368(m, o, N)
	a = m.M
f:
	m.G0 = f + 32
	return
b:
	if n != R {
		c = n
		goto i
	}
	goto d
x:
	aK = Fn9629(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if L == 0 {
		goto y
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	m.T0[aN].(func(*base.Module, i))(m, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
y:
	*I(p.Add(a, v(u(c))+28)) = 0
	aP = Fn45610(m, l0, c)
	a = m.M
	aQ = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aQ {
		goto z
	}
	aR = *I(p.Add(a, v(u(c))+16))
	aS = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
z:
	Fn9018(m, c, 32)
	a = m.M
	n = aP
	goto b
n:
	ae = *I(p.Add(a, v(u(c))+4))
	if ae == 0 {
		goto A
	}
	G = ae
B:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if af != 0 {
		G = af
		goto B
	}
	n = G
	goto b
j:
	q = an
	goto k
l:
	aq = Fn9471(m, q, 20821)
	a = m.M
	V = base.B2i32(aq == 0)
	goto m
a:
	return
e:
	t = 0
	if e == 22 {
		goto C
	}
	if e != 16 {
		g = t
		goto c
	}
C:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[35]))), 0, 1))))
	if au != 112 {
		g = t
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[36]))), 0, 1))))
	if av != 108 {
		g = t
		goto c
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[37]))), 0, 1))))
	if aw == 95 {
		goto D
	}
	Z = 0
E:
	g = Z
c:
	if g == 0 {
		goto g
	}
	ax = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, ax, 512, w, w)
	a = m.M
	if x == w {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	ay = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = ay
g:
	az = *I(p.Add(a, u(d)))
	y = 0
	aa = Fn64572(m, az, 128, y, y)
	a = m.M
	if aa == y {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 299
F:
	l = 27
G:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[34]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	z = -1
	ac = l + z
	if ac != z {
		l = ac
		goto G
	}
	A = z
H:
	aA = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aA, 64, C, C)
	a = m.M
	if D == C {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 26 - A
	*I(p.Add(a, u(D))) = A + 507412
I:
	aB = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, aB, 256, E, E)
	a = m.M
	if F == E {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 33
	*I(p.Add(a, u(F))) = 118842
J:
	aC = *I(p.Add(a, v(u(c))+16))
	aD = i(*S(p.Add(a, v(u(c))+27)))
	if aD < 0 {
		goto K
	}
	ad = T
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ad
	aE = Fn9627(m, d, 11031, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto M
	}
	goto x
D:
	Z = 305676
	goto E
M:
	aG = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
h:
	A = l
	goto H
K:
	ad = aC
	goto L
A:
	H = c
N:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != aJ {
		H = K
		goto N
	}
	n = K
	goto b
s:
	ai = ah
	goto t
u:
	O = ah
	goto v
}
func Fn45689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, r, ae, af, g, l, ag, ah, h, ai, aj, ak, s, al, t i
	var c, n, k, w, d, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, x, aB, y, z, A, o, f, aC, aD, aE, aF, aG i
	var q, aH, aI, aJ, aK, aL, aM, aN, aO, aP, C, aQ, D, E, aR, aS i
	var aT, aU, aV, F, G, H, K, L, aW, aX, N, O, P, Q, R, aY i
	var T, U, V, W, X, aZ, Y, Z, aa, ab, ac, a0, e i
	var a1, a2, a3 j
	ad = m.G0
	b = ad - 48
	m.G0 = b
	r = 1
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 1))))
	if ae != 0 {
		e = r
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+888))
	if af != 0 {
		goto g
	}
	e = 0
a:
	m.G0 = b + 48
	return e
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 1652, 4)))
	if ah != 2 {
		goto h
	}
	if l == g {
		e = r
		goto a
	}
	h = l
i:
	ai = *I(p.Add(a, v(u(l0))+888))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	s = Fn15667(m, ai, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if s != 0 {
		goto j
	}
	t = h + 12
	if t != g {
		h = t
		goto i
	}
j:
	e = s ^ 1
	goto a
h:
	c = l
k:
	n = base.B2i32(c == g)
	if c == g {
		e = n
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	w = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 84, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if ao != 32 {
		goto l
	}
	aq = *I(p.Add(a, v(u(l0))+888))
	ar = Fn15667(m, aq, w, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if ar == 0 {
		goto d
	}
	e = n
	goto a
c:
	return 0
d:
	c = c + 12
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	at = *I(p.Add(a, u(d)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 84, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 30 {
		goto m
	}
	x = 140
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 364, 4)))
	z = d + x
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if u(y) < u(A) {
		goto o
	}
	o = A
p:
	if o == 0 {
		goto e
	}
	f = 0
q:
	aC = *I(p.Add(a, u(z)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+i(u(f)>>3))), 0, 1))))
	if i(u(aD)>>(uint(f&7)%32))&1 == 0 {
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+f<<2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 4)))
	q = Fn9646(m, b+36, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Fn25868(m, b+20, q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto r
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < aN {
		goto f
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aP = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
f:
	C = f + 1
	if C != o {
		f = C
		goto q
	}
e:
	*I(p.Add(a, v(u(b))+16)) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	aQ = *I(p.Add(a, v(u(l0))+888))
	D = *I(p.Add(a, v(u(b))+20))
	E = *I(p.Add(a, v(u(b))+24))
	aR = base.I32_div_s(E-D, i(12))
	Fn22263(m, b+8, D, E, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = Fn15668(m, aQ, w, k, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = b + 8
	T = b + 36
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if V == 0 {
		goto t
	}
	Fn14958(m, U, V)
	a = m.M
	W = *I(p.Add(a, u(T)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Fn9018(m, X, aZ-X)
	a = m.M
t:
	*I(p.Add(a, v(u(b))+36)) = b + 20
	Y = b + 36
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aa == 0 {
		goto u
	}
	Fn14958(m, Z, aa)
	a = m.M
	ab = *I(p.Add(a, u(Y)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	Fn9018(m, ac, a0-ac)
	a = m.M
u:
	if aT == 0 {
		e = n
		goto a
	}
	goto d
b:
	aX = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = b + 20
	N = b + 32
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if P == 0 {
		goto v
	}
	Fn14958(m, O, P)
	a = m.M
	Q = *I(p.Add(a, u(N)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	Fn9018(m, R, aY-R)
	a = m.M
v:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
m:
	ax = *I(p.Add(a, u(d)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 84, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 31 {
		goto e
	}
	x = 204
	goto n
o:
	o = y
	goto p
r:
	aJ = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < aK {
		goto w
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aM = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
s:
	aV = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = b + 8
	F = b + 36
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		goto x
	}
	Fn14958(m, G, H)
	a = m.M
	K = *I(p.Add(a, u(F)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9018(m, L, aW-L)
	a = m.M
x:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
}
func Fn46725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, e, l, f, L, N, g, O, P, n, Q, o, R, T, q i
	var U, V, r, W, X, Y, Z, aa, ab, d, s, ac, ad, t, ae, af i
	var ag, ah, w, ai, aj, x, ak, al, am, an, ao, ap, aq, y, ar, as i
	var z, at, au, h, av, aw, ax, A, ay, az, B, aA, aB, k, aC, aD i
	var aE, C, D, aF, E, aG, aH, F, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, G, aS, aT, aU, aV, aW, aX, aY, aZ, a0, c i
	var a1, H, a2 j
	_, _ = aX, aZ
	K = m.G0
	b = K - 1296
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1292, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(b))+1288)) = 0
	l = 1
	f = l0 + 32
	L = Fn46840(m, e, f, b+1288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = l
		goto b
	}
	g = *I(p.Add(a, v(u(b))+1288))
	if g != 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if P < 0 {
		goto e
	}
	n = f
f:
	*I(p.Add(a, u(b))) = n
	Fn52178(m, 3609, 0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 1296
	return c
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-148)), 0, 4)))
	q = o + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	r = g + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	a1 = m.T0[X].(func(*base.Module, i) j)(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i, j))(m, q, a1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+1284)) = 0
	d = 1
	s = *I(p.Add(a, v(u(b))+1288))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-48)), 0, 4)))
	t = s + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+28))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-48)), 0, 4)))
	x = w + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn46957(m, e, ag, am, b+1284)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		c = d
		goto b
	}
	aq = *I(p.Add(a, v(u(b))+1284))
	if aq == 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(b))+1288))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+-48)), 0, 4)))
	z = y + as
	at = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	h = m.T0[au].(func(*base.Module, i) i)(m, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	ax = *I(p.Add(a, u(h)))
	A = *I(p.Add(a, v(u(l0))+28))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-48)), 0, 4)))
	B = A + az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	k = m.T0[aB].(func(*base.Module, i) i)(m, B)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if aw < 0 {
		goto h
	}
	C = h
i:
	*I(p.Add(a, v(u(b))+16)) = C
	if aE < 0 {
		goto j
	}
	D = k
k:
	*I(p.Add(a, v(u(b))+20)) = D
	Fn52178(m, 3610, 0, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = d
	goto b
e:
	n = O
	goto f
g:
	E = *I(p.Add(a, v(u(l0))+28))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+-48)), 0, 4)))
	F = E + aH
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn46741(m, f, aK)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		c = d
		goto b
	}
	aO = *I(p.Add(a, v(u(l0))+28))
	aP = Fn46962(m, e, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		c = d
		goto b
	}
	Fn46724(m, b+80, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+60)) = H
	*I(p.Add(a, v(u(b))+56)) = l1
	G = Fn18582(m, l1, b+80, 0, b+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	if G != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+52)) = b + 80
	*I(p.Add(a, v(u(b))+48)) = 0
	*I(p.Add(a, v(u(b))+44)) = b + 48
	*I(p.Add(a, v(u(b))+40)) = b + 52
	*I(p.Add(a, v(u(b))+36)) = b + 1292
	Fn46726(m, l1, b+36)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(b))+1292))
	Fn23920(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
l:
	aZ = Fn18578(m, b+56)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = G
	goto b
h:
	C = ax
	goto i
j:
	D = aD
	goto k
c:
	aW = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = Fn18578(m, b+56)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
}
func Fn51977(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, k, R, S, c, T, U, V, t, W, g, X, Y, Z, f, aa i
	var ab, w, x, ac, ad, e, ae, y, h, z, A, C, d, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, D, l, o, E, aq, ar, q, r i
	var F, as, s, at, G, H, K, L, N, au, O, av, n i
	var aw, ax, ay, az, P, aA, aB, aC, aD, aE j
	_ = ao
	Q = m.G0
	k = Q - 48
	m.G0 = k
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	c = Fn13828(m, 80, S, 9685386)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	V = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, u(l0)))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(W)
	*I(p.Add(a, u(c))) = 10229060
	g = 0
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, v(u(c))+24)) = 137438953472
	*I(p.Add(a, v(u(c))+20)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = ax
	ay = *J(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = az
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = P
	*I(p.Add(a, v(u(c))+60)) = U
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if X == g {
		x = g
		goto f
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	f = Fn13828(m, 24, Z, 9685386)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9941168
	ab = *I(p.Add(a, v(u(l0))+32))
	w = *I(p.Add(a, u(l0)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8)))
	*I(p.Add(a, u(f))) = 10229200
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = aB
	x = f
f:
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	e = Fn13828(m, 36, ad, 9685386)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 0 {
		n = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9941168
	y = *I(p.Add(a, u(l0)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = aD
	*I(p.Add(a, u(e))) = 10229116
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = 0
	*I(p.Add(a, v(u(e))+24)) = x
	*I(p.Add(a, v(u(e))+20)) = c
	h = 0
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 76, 4)))
	d = Fn20689(m, k, z, C, h, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8964, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 72, 4)))
	if ai == 3 {
		l = h
		goto d
	}
	aj = Fn10178(m, e, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	if aj != 0 {
		l = h
		goto d
	}
	al = Fn20694(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	if al != 0 {
		goto g
	}
	D = C
h:
	l = D
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if o == E {
		goto i
	}
	aq = *I(p.Add(a, v(u(d))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	q = o * 40
	r = o
j:
	F = base.I32_div_u_s(r, i(25))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq+ar<<2+F<<2)), 0, 4)))
	s = as + (q - F*1000)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 4)))
	G = 1
	H = i(u(at) >> (uint(G) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4))) = H
	K = r + G
	if E != K {
		q = q + 40
		r = K
		goto j
	}
i:
	L = *I(p.Add(a, u(d)))
	N = 0
	*I(p.Add(a, u(d))) = N
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	O = i(u(au) >> 1)
	*I(p.Add(a, v(u(d))+24)) = O
	*I(p.Add(a, v(u(d))+20)) = O
	if L == N {
		n = l
		goto b
	}
	Fn20692(m, d, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = l
b:
	m.G0 = k + 48
	return n
c:
	n = 0
	goto b
a:
	return 0
e:
	an = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	ao = Fn20728(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
g:
	D = 0
	goto h
}
func Fn52135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, bN, c, bO, bP, bQ, aJ, V, d, e, W, bR, C, X, Y, Z i
	var aK, aL, aM, aN, aO, aP, D, aQ, bS, bT, j, bU, aR, aS, aa, ab i
	var aT, aU, ac, ad, aV, ae, af, ag, aW, aX, q, n, E, aY, ah, aZ i
	var a0, a1, a2, ai, F, a3, x, aj, G, ak, a4, a5, al, a6, J, K i
	var a7, bV, am, bW, r, a8, bX, bY, bZ, L, b0, N, a9, an, ba, bb i
	var bc, bd, ao, O, be, y, ap, P, aq, bf, bg, ar, bh, as, bi, b1 i
	var bj, l, s, b2, at, au, b3, b4, av, aw, bk, bl, bm, bn, bo, bp i
	var z, t, b5, bq, ax, ay, br, az, aA, bs, aB, aC, bt, w, o, Q i
	var bu, aD, bv, bw, bx, by, aE, R, bz, A, aF, S, aG, bA, bB, aH i
	var bC, T, U, b6, b7, b8, bD, bE, bF, bG, bH, bI, b9, ca, cb, cc i
	var f, g, bJ, aI, bK, cd, ce, bL i
	_, _ = bM, ce
	bM = 0
	bN = m.G0
	c = bN - 528
	m.G0 = c
	bO = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378232, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+526)), 0, 1))) = b(bO)
	bP = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 523, 1))) = b(bP)
	bQ = i(*H(p.Add(a, k[38])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 2))) = h(bQ)
	aJ = c | 1
	V = l1
	d = c
	e = c
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(W)
	if W == 47 {
		goto q
	}
	if W != 0 {
		f = d
		g = e
		goto a
	}
	bK = d
r:
	cd = 0
	*B(p.Add(a, v(u(c))+511)) = b(cd)
	ce = Fn9465(m, l0, c)
	a = m.M
	m.G0 = c + 528
	return bK - c
s:
	bK = aI
	goto r
a:
	bJ = 1
	aI = f + bJ
	if u(aI) < u(c+512) {
		V = V + bJ
		d = aI
		e = g
		goto p
	}
	goto s
q:
	bR = 47
	*B(p.Add(a, u(d))) = b(bR)
	C = d - e
	if u(C) < 4 {
		goto t
	}
	X = d + -3
	Y = X
	Z = c + 523
	aK = 3
u:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aL != aM {
		goto v
	}
	aN = 1
	aO = aK + -1
	if aO != 0 {
		Y = Y + aN
		Z = Z + aN
		aK = aO
		goto u
	}
	aP = 0
w:
	if aP != 0 {
		goto i
	}
	if X != e {
		goto x
	}
	f = X
	g = e
	goto a
d:
	if u(d) <= u(aJ) {
		f = d
		g = e
		goto a
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if ca != 126 {
		f = d
		g = e
		goto a
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))))
	if cb != 47 {
		f = d
		g = e
		goto a
	}
	cc = 12158
	*H(p.Add(a, u(c))) = h(cc)
	f = aJ
	g = c
	goto a
j:
	if bH != 46 {
		goto d
	}
	bI = d + -2
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	if b9 != 47 {
		goto d
	}
	f = bI
	g = e
	goto a
y:
	if C == 1 {
		goto d
	}
	bH = bE
	goto j
z:
	bF = d + -1
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if bG != 47 {
		bH = bG
		goto j
	}
	f = bF
	g = e
	goto a
i:
	if C < 1 {
		goto d
	}
	bD = d + -1
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	if bE != 47 {
		goto y
	}
	f = bD
	g = e
	goto a
t:
	if C != 2 {
		goto i
	}
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+524)), 0, 2))))
	if b7 != b8 {
		goto z
	}
	f = d
	g = d
	goto a
v:
	aP = aL - aM
	goto w
x:
	D = d + -4
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aQ != 126 {
		r = D
		a8 = aQ
		goto A
	}
	if D == e {
		goto B
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-5)), 0, 1))))
	if bS != 47 {
		l = D
		goto e
	}
B:
	bT = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	if j == bT {
		f = d
		g = e
		goto a
	}
	if (j^c)&3 == 0 {
		goto C
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	x = c
	aj = j
	G = bU
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(G)
	if G&255 != 0 {
		goto D
	}
	K = x
l:
	a7 = K + -1
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	if bV == 47 {
		goto E
	}
	am = a7
F:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	r = am
	a8 = bW
A:
	if a8&255 != 46 {
		l = r
		goto e
	}
	if r == e {
		goto G
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+-1)), 0, 1))))
	if bX != 47 {
		l = r
		goto e
	}
G:
	bY = Fn52194(m, 18399648, 512, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto H
	}
	if bY == 0 {
		goto I
	}
	f = r + 4
	g = e
	goto a
e:
	if u(l) < u(e) {
		au = l
		goto J
	}
	s = l
K:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if b2 == 47 {
		goto L
	}
	at = s + -1
	if u(e) <= u(at) {
		s = at
		goto K
	}
	au = at
J:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))))
	if b3 == 126 {
		goto h
	}
	f = au
	g = e
	goto a
f:
	K = J
	goto l
C:
	if j&3 == 0 {
		q = c
		n = j
		goto b
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, u(c))) = b(aR)
	if aR != 0 {
		goto M
	}
	K = c
	goto l
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aY = -2139062144
	if (16843008-E|E)&aY != aY {
		x = q
		aj = n
		G = E
		goto k
	}
	ah = q
	aZ = n
	a0 = E
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = a0
	a1 = 4
	a2 = ah + a1
	ai = aZ + a1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a3 = -2139062144
	if (16843008-F|F)&a3 == a3 {
		ah = a2
		aZ = ai
		a0 = F
		goto N
	}
	x = a2
	aj = ai
	G = F
	goto k
M:
	aS = 1
	aa = c + aS
	ab = j + aS
	if ab&3 == 0 {
		q = aa
		n = ab
		goto b
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aT)
	if aT == 0 {
		J = aa
		goto f
	}
	aU = 2
	ac = c + aU
	ad = j + aU
	if ad&3 == 0 {
		q = ac
		n = ad
		goto b
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(aV)
	if aV == 0 {
		J = ac
		goto f
	}
	ae = 3
	af = c + ae
	ag = j + ae
	if ag&ae == 0 {
		q = af
		n = ag
		goto b
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(aW)
	if aW == 0 {
		J = af
		goto f
	}
	aX = 4
	q = c + aX
	n = j + aX
	goto b
D:
	ak = aj + 1
	a4 = x
O:
	a5 = 1
	al = a4 + a5
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(a6)
	if a6 != 0 {
		ak = ak + a5
		a4 = al
		goto O
	}
	J = al
	goto f
E:
	am = K + -2
	goto F
I:
	L = 18399648
	if (L^c)&3 == 0 {
		goto P
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, 18399648, 0, 1))))
	y = c
	ap = L
	P = b0
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(P)
	if P&255 != 0 {
		goto Q
	}
	as = y
R:
	bi = as + -1
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	if b1 == 47 {
		goto S
	}
	bj = bi
T:
	l = bj
	goto e
H:
	return 0
U:
	as = ar
	goto R
P:
	N = *I(p.Add(a, base.MemoryEA(m, 18399648, 0, 4)))
	a9 = -2139062144
	if (16843008-N|N)&a9 != a9 {
		y = c
		ap = L
		P = N
		goto m
	}
	an = c
	ba = L
	bb = N
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bb
	bc = 4
	bd = an + bc
	ao = ba + bc
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	be = -2139062144
	if (16843008-O|O)&be == be {
		an = bd
		ba = ao
		bb = O
		goto V
	}
	y = bd
	ap = ao
	P = O
	goto m
Q:
	aq = ap + 1
	bf = y
W:
	bg = 1
	ar = bf + bg
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bh)
	if bh != 0 {
		aq = aq + bg
		bf = ar
		goto W
	}
	goto U
S:
	bj = as + -2
	goto T
h:
	z = l + 1
	t = c + 523
	if (t^z)&3 == 0 {
		goto X
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	A = z
	aF = t
	S = b5
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(S)
	if S&255 != 0 {
		goto Y
	}
	U = A
o:
	b6 = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(b6)
	f = U
	g = e
	goto a
L:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+1)), 0, 1))))
	if b4 == 126 {
		goto h
	}
	av = s
	aw = c + 523
	bk = 3
Z:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if bl != bm {
		goto aa
	}
	bn = 1
	bo = bk + -1
	if bo != 0 {
		av = av + bn
		aw = aw + bn
		bk = bo
		goto Z
	}
	bp = 0
ab:
	if bp != 0 {
		f = s
		g = e
		goto a
	}
	goto h
aa:
	bp = bl - bm
	goto ab
g:
	U = T
	goto o
X:
	if t&3 == 0 {
		w = z
		o = t
		goto c
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bq)
	if bq != 0 {
		goto ac
	}
	U = z
	goto o
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bu = -2139062144
	if (16843008-Q|Q)&bu != bu {
		A = w
		aF = o
		S = Q
		goto n
	}
	aD = w
	bv = o
	bw = Q
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = bw
	bx = 4
	by = aD + bx
	aE = bv + bx
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bz = -2139062144
	if (16843008-R|R)&bz == bz {
		aD = by
		bv = aE
		bw = R
		goto ad
	}
	A = by
	aF = aE
	S = R
	goto n
ac:
	ax = l + 2
	ay = c + 524
	if ay&3 == 0 {
		w = ax
		o = ay
		goto c
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(br)
	if br == 0 {
		T = ax
		goto g
	}
	bL = 3
	az = l + bL
	aA = c + 525
	if aA&bL == 0 {
		w = az
		o = aA
		goto c
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bs)
	if bs == 0 {
		T = az
		goto g
	}
	aB = l + 4
	aC = c + 526
	if aC&3 == 0 {
		w = aB
		o = aC
		goto c
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(bt)
	if bt == 0 {
		T = aB
		goto g
	}
	w = l + 5
	o = c + 527
	goto c
Y:
	aG = aF + 1
	bA = A
ae:
	bB = 1
	aH = bA + bB
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))) = b(bC)
	if bC != 0 {
		aG = aG + bB
		bA = aH
		goto ae
	}
	T = aH
	goto g
}
func Fn53473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, c, E, F, G, K, q, e, af, t, ag, L, l, ah, ai, N i
	var aj, ak, al, am, d, y, n, O, P, an, ao, ap, Q, R, aq, ar i
	var as, at, au, av, r, aw, w, z, A, S, T, ax, V, W, s, ay i
	var az, x, C, D, X, Y, aA, Z, aB, aa, ab, aC, aD, aE, ac, aF i
	var aG, aH, aI, aJ, aK, f, aL, aM, ad, aN i
	var o, g, aO j
	_, _, _, _, _, _, _, _ = ah, ak, an, aq, aD, aH, aJ, aL
	ae = m.G0
	c = ae - 1552
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if E == F {
		goto e
	}
	G = c + 868
	K = c + 324
	q = E
	e = 0
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	t = Fn53374(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	L = c + 312
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = o
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = l
	*I(p.Add(a, u(L))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4))) = l
	*J(p.Add(a, v(u(c))+836)) = o
	*I(p.Add(a, v(u(c))+308)) = K
	ah = 316
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(316), 4)))))
	N = 1
	aj = ai + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(316), 4))), u(aj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+864)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+856)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+848)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1388, 4))) = l
	*J(p.Add(a, v(u(c))+1380)) = o
	*I(p.Add(a, v(u(c))+856)) = G
	*I(p.Add(a, v(u(c))+852)) = G
	ak = 860
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(860), 4)))))
	am = al + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(860), 4))), u(am))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1396, 4))) = l
	*B(p.Add(a, v(u(c))+1394)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1408, 4))) = l
	d = c + 304
	y = 1
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	O = c + 856
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(y)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = g
	P = c + 868
	*I(p.Add(a, v(u(d))+548)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c+864)), 0, 4))) = n
	*I(p.Add(a, u(O))) = P
	an = 556
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ap = ao + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ap))
	*J(p.Add(a, u(d))) = g
	Q = c + 312
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = n
	R = c + 324
	*I(p.Add(a, v(u(d))+4)) = R
	*I(p.Add(a, u(Q))) = R
	aq = 12
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	as = ar + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(as))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	base.MemoryFill(m, c+1440, i(0), i(111))
	at = Fn53283(m, t, c+1440, c+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	Fn57561(m, c+304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	if at == 0 {
		goto g
	}
	r = *I(p.Add(a, u(q)))
	if r == 0 {
		f = e
		goto a
	}
	if u(r+50800016) < 50800000 {
		f = e
		goto a
	}
	aw = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if w == aw {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	A = *I(p.Add(a, u(w)))
	if z != A {
		goto i
	}
	V = 0
j:
	if V != 0 {
		f = e
		goto a
	}
h:
	if u(r+51200015) < 399999 {
		f = e
		goto a
	}
	W = *I(p.Add(a, k[39]))
	if r == W {
		f = e
		goto a
	}
	s = *I(p.Add(a, u(q)))
	if u(s+50800016) < 50800000 {
		goto c
	}
	if s == 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	if ay&2048 != 0 {
		goto c
	}
	az = 0
	x = *I(p.Add(a, k[40]))
	if x == az {
		aa = W
		goto k
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	D = *I(p.Add(a, u(x)))
	if C != D {
		goto l
	}
	Z = 0
m:
	if Z != 0 {
		goto c
	}
	aB = *I(p.Add(a, k[39]))
	aa = aB
k:
	if u(s+51200015) < 399999 {
		goto c
	}
	if s == aa {
		goto c
	}
	ab = Fn53384(m, c+152, 3, 13769, t+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 11150376
	aD = Fn59015(m, ab)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	f = e
a:
	aL = Fn53157(m, c+304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	ad = q + 4
	if ad != F {
		q = ad
		e = f
		goto f
	}
	if f != 0 {
		goto n
	}
e:
	m.G0 = c + 1552
	return
n:
	Fn58989(m, 1084973, 512239, 9136)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 11150376
	aJ = Fn59015(m, ac)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	f = e
	goto a
g:
	f = e + 1
	goto a
d:
	aG = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = Fn53157(m, c+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
i:
	S = Fn9494(m, A, r, (z-A)>>2)
	a = m.M
	if S != 0 {
		goto p
	}
	T = z
q:
	ax = *I(p.Add(a, v(u(w))+4))
	V = base.B2i32(T != ax)
	goto j
p:
	T = S
	goto q
c:
	ac = Fn53384(m, c, 3, 13770, t+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	goto o
l:
	X = Fn9494(m, D, s, (C-D)>>2)
	a = m.M
	if X != 0 {
		goto r
	}
	Y = C
s:
	aA = *I(p.Add(a, v(u(x))+4))
	Z = base.B2i32(Y != aA)
	goto m
r:
	Y = X
	goto s
}
func Fn53762(m *base.Module, l0 int32) {
	a := m.M
	var G, b, H, K, L, c, N, g, O, n, P, Q, R, o, S, T i
	var V, q, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, s, h, t, e, d, f, w, x, y, z, A, C, D, l, ay j
	var az, E, F, aA j
	_, _, _, _, _, _ = ae, ah, al, am, at, av
	G = m.G0
	b = G - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 5387
	*I(p.Add(a, v(u(b))+64)) = 513838
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	ax = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+48)) = ax
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	c = L + K*9120
	Fn52839(m, c+32, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *J(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4)))
	Fn52871(m, b+72, g+16, b+95)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = b + 16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	t = 0
	e = 4294967295
	d = 32
	f = s&e*1048577 + j(v(s)>>(uint(d)%64)) ^ 1653893711
	w = j(v(f) >> (uint(d) % 64))
	x = j(v(h) >> (uint(d) % 64))
	y = f & e
	z = h & e
	A = y * z
	C = j(v(A)>>(uint(d)%64)) + y*x
	D = C&e + w*z
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = t*h + t*f + w*x + j(v(C)>>(uint(d)%64)) + j(v(D)>>(uint(d)%64))
	*J(p.Add(a, u(n))) = D<<(uint(d)%64) | A&e
	l = *J(p.Add(a, v(u(b))+72))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	Q = *I(p.Add(a, v(u(g))+44))
	*I(p.Add(a, v(u(b))+76)) = 5391
	*I(p.Add(a, v(u(b))+72)) = 513838
	ay = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+40)) = ay
	az = *J(p.Add(a, v(u(b))+24))
	E = f - l*az
	if v(E) < v(l) {
		goto d
	}
	F = l
e:
	Fn58611(m, P+(Q+-1)&base.I32_wrap_i64(E-F)*72, 0, b+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l0))+21)))
	if u(o+-1) < 2 {
		goto f
	}
	if o != 0 {
		goto g
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	F = 0
	goto e
c:
	*I(p.Add(a, v(u(b))+60)) = 5393
	*I(p.Add(a, v(u(b))+56)) = 513838
	aA = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+8)) = aA
	Fn53641(m, q, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	base.AtomicStore32_8(m, l0, i(20), X)
	if H&255 != 5 {
		goto b
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if Y != 0 {
		goto h
	}
	Z = 0
	base.AtomicStore32_8(m, l0, i(117), Z)
h:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if aa == 0 {
		goto i
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if ab != -268435456 {
		goto j
	}
i:
	r = 536870912
	ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(r)))
	if ac+r <= 0 {
		goto k
	}
	ad = base.AtomicLoad32_8u(m, l0, i(116))
	if ad != 1 {
		goto b
	}
	ae = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = ai + 1
b:
	Fn53667(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(ao))
	ap = base.AtomicLoad32_8u(m, c, i(60))
	if ap != 1 {
		goto l
	}
	aq = 0
	base.AtomicStore32_8(m, c, i(60), aq)
	ar = *I(p.Add(a, v(u(c))+36))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = au + 1
l:
	av = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(260), 4))), base.Ui32(i(1))))
	m.G0 = b + 96
	return
g:
	q = l0 + 240
	goto c
f:
	T = *I(p.Add(a, k[42]))
	V = i(*B(p.Add(a, v(u(l0))+23)))
	q = T + V*9120 + 192
	goto c
k:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if aj == -536870912 {
		goto m
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if ak != -805306368 {
		goto n
	}
m:
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(i(536870912))))
	goto b
n:
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(i(1))))
	goto b
}
func Fn53832(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var ar, E, d, F, as, G, H, K, e, L, at, N, O, f, P, au j
	var Q, R, S, T, g, av, V, W, aw, X, h, Y, ax, Z, aa, ab j
	var ac, k, ay, ad, ae, l, az, n, aA, aB, o, aC, af, ag, q, ah j
	var aD, ai, aj, ak, al, r, aE, am, an, s j
	var t, w, aF, aG, aH, x, y, z, A, ao, b, c, ap, aq, C, D i
	if u(l1) < 15 {
		goto b
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	E = 0
	d = E
	t = 14870720
	F = E
c:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(l2)>>(uint(d)%64)))&255<<6)), 0, 8)))
	G = as ^ F
	H = d + 8
	if H != 64 {
		d = H
		t = t + 8
		F = G
		goto c
	}
	K = 0
	e = K
	L = K
	w = 14870720
d:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(w+base.I32_wrap_i64(j(v(G^ar)>>(uint(e)%64)))&255<<6)), 0, 8)))
	N = at ^ L
	O = e + 8
	if O != 64 {
		e = O
		L = N
		w = w + 8
		goto d
	}
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i) i)(m, l0+8, l1+-8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	f = 0
	x = 14870720
	P = 0
f:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(x+base.I32_wrap_i64(j(v(N)>>(uint(f)%64)))&255<<6)), 0, 8)))
	Q = au ^ P
	R = f + 8
	if R != 64 {
		f = R
		x = x + 8
		P = Q
		goto f
	}
	S = 0
	T = S
	g = S
	y = 14870720
g:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(Q^base.I64_extend_i32_u(aG))>>(uint(g)%64)))&255<<6)), 0, 8)))
	V = av ^ T
	W = g + 8
	if W != 64 {
		T = V
		g = W
		y = y + 8
		goto g
	}
	s = V
a:
	return s
b:
	if u(l1) < 8 {
		l = l2
		b = 0
		goto h
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	X = 0
	h = X
	z = 14870720
	Y = X
i:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(z+base.I32_wrap_i64(j(v(l2)>>(uint(h)%64)))&255<<6)), 0, 8)))
	Z = ax ^ Y
	aa = h + 8
	if aa != 64 {
		h = aa
		z = z + 8
		Y = Z
		goto i
	}
	ab = 0
	ac = ab
	k = ab
	A = 14870720
j:
	ao = 8
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(A+base.I32_wrap_i64(j(v(Z^aw)>>(uint(k)%64)))&255<<6)), 0, 8)))
	ad = ay ^ ac
	ae = k + 8
	if ae != 64 {
		ac = ad
		k = ae
		A = A + ao
		goto j
	}
	l = ad
	b = ao
h:
	if l1&7 == 0 {
		s = l
		goto a
	}
	if l1&4 != 0 {
		goto k
	}
	n = 0
	c = b
l:
	if l1&2 == 0 {
		o = n
		aq = c
		goto m
	}
	ap = l0 + c
	aA = j(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 1, 1))))
	o = aA<<8 | aB<<16 | n
	aq = c + 2
m:
	if l1&1 == 0 {
		af = o
		goto n
	}
	aC = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 0, 1))))
	af = o | aC
n:
	ag = 0
	q = ag
	C = 14870720
	ah = ag
o:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(C+base.I32_wrap_i64(j(v(l)>>(uint(q)%64)))&255<<6)), 0, 8)))
	ai = aD ^ ah
	aj = q + 8
	if aj != 64 {
		q = aj
		C = C + 8
		ah = ai
		goto o
	}
	ak = 0
	al = ak
	r = ak
	D = 14870720
p:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(D+base.I32_wrap_i64(j(v(ai^af)>>(uint(r)%64)))&255<<6)), 0, 8)))
	am = aE ^ al
	an = r + 8
	if an != 64 {
		al = am
		r = an
		D = D + 8
		goto p
	}
	s = am
	goto a
e:
	return 0
k:
	az = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))))
	n = az << 24
	c = b | 4
	goto l
}
func Fn54389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, aa, b, e, t, ab, f, ac, w, x, y, ad, c, ae, af, ag i
	var z, A, ah, ai, aj, ak, C, al, am, h, D, E, F, l, G, H i
	var K, an, ao, ap, n, L, N, O, P, aq, d, ar, as, at, au, av i
	var aw, ax, ay, az, q, aA, aB, aC, aD, r, Q, R, aE, aF, o, aG i
	var T, U, V, W, X, Y, aH, aI, g, Z, aJ i
	var aK j
	_ = aG
	s = 0
	aa = m.G0
	b = aa - 432
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4))) = s
	*I(p.Add(a, v(u(b))+12)) = 4564
	*I(p.Add(a, v(u(b))+8)) = 507200
	*I(p.Add(a, v(u(b))+16)) = 100
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = *I(p.Add(a, v(u(l0))+8))
	ab = *I(p.Add(a, u(l0)))
	aK = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aK
	f = Fn59087(m, t, ab, b+16, -1, b, b+428)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if w&1073741824 != 0 {
		goto c
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ad = *I(p.Add(a, v(u(l0))+8))
	c = (x - y) & ad
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 41, 1))))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	if ag < x {
		goto e
	}
	z = -125
f:
	A = 8
	ah = *I(p.Add(a, v(u(f))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f+A+ah<<2)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	ak = i(*B(p.Add(a, v(u(c))+46)))
	C = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	am = base.I32_div_u_s(al&63*y, i(100))
	if u(ae<<8|af+z-(ai&268435455+w&1073741823+aj+ak<<(uint(A)%32))) < u(am) {
		goto d
	}
	h = *I(p.Add(a, v(u(c))+12))
	D = 24
	E = 65280
	F = 8
	if h<<(uint(D)%32)|h&E<<(uint(F)%32)|(i(u(h)>>(uint(F)%32))&E|i(u(h)>>(uint(D)%32))) != -1 {
		goto g
	}
	l = *I(p.Add(a, v(u(c))+8))
	G = 24
	H = 65280
	K = 8
	if l<<(uint(G)%32)|l&H<<(uint(K)%32)|(i(u(l)>>(uint(K)%32))&H|i(u(l)>>(uint(G)%32))) == -1 {
		goto d
	}
g:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if 1 < u(an<<8|ao) {
		goto h
	}
d:
	ap = *I(p.Add(a, v(u(C))+28))
	n = *I(p.Add(a, v(u(c))+4))
	L = 24
	N = 65280
	O = 8
	if ap != n<<(uint(L)%32)|n&N<<(uint(O)%32)|(i(u(n)>>(uint(O)%32))&N|i(u(n)>>(uint(L)%32))) {
		goto c
	}
h:
	P = l0 + 4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	Fn56985(m, e, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn53848(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if aq == 0 {
		goto i
	}
	at = *I(p.Add(a, u(l0)))
	Fn57713(m, P, at, f, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = 1
b:
	Z = *I(p.Add(a, v(u(b))+428))
	if Z == 0 {
		goto j
	}
	Fn54355(m, Z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	m.G0 = b + 432
	return g
c:
	Fn54369(m, e)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		g = s
		goto b
	}
a:
	return 0
e:
	z = -120
	goto f
i:
	av = *I(p.Add(a, k[43]))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	ax = i(*B(p.Add(a, v(u(d))+46)))
	ay = i(*B(p.Add(a, v(u(d))+41)))
	az = i(*B(p.Add(a, v(u(d))+40)))
	q = i(*S(p.Add(a, v(u(d))+42)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	aB = i(*B(p.Add(a, v(u(d))+54)))
	aC = *I(p.Add(a, u(l0)))
	Fn57713(m, P, aC, f, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 1
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	if R&64 != 0 {
		g = r
		goto b
	}
	aE = *I(p.Add(a, v(u(Q))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 48, 4)))
	if aF&256|R&512 != 0 {
		g = r
		goto b
	}
	o = 0
	aG = base.B2i32(q < o)
	if q < o {
		goto k
	}
	T = -137
l:
	U = av + T
	if q < o {
		goto m
	}
	V = -125
n:
	W = 8
	X = U - (V + (az<<(uint(W)%32) | ay) - (ax<<(uint(W)%32) | aw) + i(u(aA<<1|aB<<9+5)>>2))
	if u(U) < u(X) {
		goto o
	}
	Y = X
p:
	Fn56595(m, e, Y, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = r
	goto b
k:
	T = -132
	goto l
m:
	V = -120
	goto n
o:
	Y = o
	goto p
}
func Fn54497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, c, ab, g, ac, o, ad, z, f, A, ae, af, C, ag, D i
	var E, ah, ai, aj, d, t, k, F, G, ak, al, am, K, L, an, ao i
	var ap, n, N, aq, O, P, Q, R, ar, S, w, T, as, x, q, at i
	var r, au, y, av, aw, ax, ay, az, aA, aB, aC, aD, aE, s, aF, aG i
	var V, aH, aI, W, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, X, aW, aX, Y i
	var l, e, aY, aZ, a0, a1 j
	_, _, _, _, _, _, _, _, _, _, _ = ae, ah, ak, an, av, ax, az, aC, aO, aU, aW
	Z = 0
	aa = m.G0
	c = aa - 1312
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	g = Fn53429(m, ab, l0, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	Y = 11
e:
	m.G0 = c + 1312
	return Y
d:
	o = Fn54007(m, l0, l1, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	z = c + 184
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = f
	A = c + 196
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = f
	*J(p.Add(a, v(u(c))+708)) = l
	*I(p.Add(a, v(u(c))+180)) = A
	ae = 188
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4)))))
	C = 1
	ag = af + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4))), u(ag))
	D = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = f
	E = c + 740
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = f
	*J(p.Add(a, v(u(c))+1252)) = l
	*I(p.Add(a, v(u(c))+724)) = E
	ah = 732
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4)))))
	aj = ai + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4))), u(aj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = f
	*B(p.Add(a, v(u(c))+1266)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4))) = f
	d = c + 176
	t = 1
	k = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	F = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = e
	G = c + 740
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = k
	*I(p.Add(a, u(F))) = G
	ak = 556
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	am = al + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(am))
	*J(p.Add(a, u(d))) = e
	K = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = k
	L = c + 196
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	an = 12
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ap = ao + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ap))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	n = c + 168
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	O = i(u(N)>>6) & 15
	if O != 0 {
		goto f
	}
	P = 16384
g:
	Q = P & 130560
	R = aq<<16&-131072 | Q
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = i(u(N)>>1) & 15
	if S != 0 {
		goto h
	}
	w = R & 16645632
	T = Q
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(w)
	as = i(u(w) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))) = b(as)
	*I(p.Add(a, u(n))) = T | ar&-131072
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	q = Fn54455(m, 259, l0, aY, x, c+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4))) = q
	if q != -1 {
		goto j
	}
	r = Fn52838(m, c+16, 1, 11868)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150416
	y = r + 4
	av = Fn9639(m, y, 1524938, 47)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = Fn9639(m, y, 1526361, 15)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = Fn8119(m, y, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aO = Fn59015(m, r)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn57561(m, c+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn54008(m, l0, o, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn53430(m, g)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = 11
k:
	aW = Fn53157(m, c+176)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		Y = X
		goto e
	}
b:
	return 0
a:
	aT = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = Fn53157(m, c+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
f:
	P = i(512) << (uint(O) % 32)
	goto g
h:
	w = R | 131072
	T = i(512) << (uint(S) % 32) & 130048
	goto i
j:
	aE = *I(p.Add(a, v(u(o))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 28, 4))) = q
	s = 0
	*I(p.Add(a, v(u(c))+12)) = s
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+20)) = 4804
	*I(p.Add(a, v(u(c))+16)) = 507366
	a0 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = a0
	aF = Fn53750(m, c+8, n, 4, s, s, c, c+176, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	Fn53330(m, V, n, q, c+176)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(g))+112))
	W = aI | 16384
	Fn57541(m, V+54, W, 4, c+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn57561(m, c+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn53528(m, g, W)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn53890(m, o, l1, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn53430(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = 10
	goto k
c:
	aB = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn59015(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
}
func Fn55852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, O, g, w, x, c, P, Q, j, R, S, d, n, y, z, A i
	var T, C, D, U, V, W, X, o, E, F, q, e, f, Y, Z, k i
	var aa, ab, ac, G, H, r, ad, s, J, ae, af, ag, ah, ai, K, t i
	var L, N, l i
	h = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))) = b(h)
	*I(p.Add(a, v(u(l4))+8)) = h
	*I(p.Add(a, u(l4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	*I(p.Add(a, v(u(l4))+4)) = base.B2i32(x != h)
	if u(l2) <= u(w) {
		goto j
	}
	c = w
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	j = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, l0, g+12, c, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if S&7 != 0 {
		e = c
		goto c
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d == 95 {
		e = c
		goto c
	}
	n = *I(p.Add(a, v(u(l4))+24))
	if d != 34 {
		goto l
	}
	if n == 0 {
		goto f
	}
	y = 3
	*I(p.Add(a, u(l4))) = y
	*I(p.Add(a, u(l1))) = c + 1
	l = y
d:
	m.G0 = g + 16
	return l
g:
	N = 1
	*I(p.Add(a, u(l4))) = N
	*I(p.Add(a, u(l1))) = L
	l = N
	goto d
h:
	*I(p.Add(a, u(l4))) = t
	l = t
	goto d
j:
	if x == 0 {
		l = h
		goto d
	}
	t = 3
	goto h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	if u(e) < u(l2) {
		goto m
	}
	s = e
	J = e
n:
	ae = 65
	*B(p.Add(a, v(u(l4))+20)) = b(ae)
	af = 0
	*B(p.Add(a, v(u(l4))+13)) = b(af)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = s - J
	L = s
	goto g
o:
	e = q
	goto c
e:
	return 0
a:
	if j != 0 {
		goto p
	}
	E = 1
q:
	if 0 < j {
		goto r
	}
	F = E
s:
	q = c + F
	if u(q) < u(l2) {
		c = q
		goto k
	}
	goto o
t:
	*I(p.Add(a, v(u(l4))+4)) = 0
	goto a
b:
	o = 0
	*B(p.Add(a, v(u(l4))+12)) = b(o)
	*B(p.Add(a, v(u(l4))+20)) = b(d)
	*I(p.Add(a, v(u(l4))+8)) = o
	*I(p.Add(a, v(u(l4))+4)) = base.B2i32(n != o)
	goto a
i:
	U = i(*B(p.Add(a, v(u(l4))+20)))
	if U != 32 {
		goto b
	}
	if 59 < d {
		goto u
	}
	switch d + -43 {
	case 0:
		goto v
	case 1:
		goto b
	case 2:
		goto w
	default:
	}
	if d == 32 {
		goto t
	}
	goto b
f:
	*I(p.Add(a, u(l1))) = c + 1
	A = i(*B(p.Add(a, u(c))))
	if A != 34 {
		C = A
		goto x
	}
	*I(p.Add(a, v(u(l4))+24)) = 1
	T = i(*B(p.Add(a, u(c))))
	C = T
x:
	if C&255 == 41 {
		goto y
	}
	D = 2
z:
	t = D
	goto h
l:
	if n != 0 {
		goto b
	}
	z = d + -34
	if 7 < u(z) {
		goto i
	}
	if i(1)<<(uint(z)%32)&193 == 0 {
		goto i
	}
	goto f
y:
	D = 3
	goto z
A:
	if d != 126 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l4))+12)))
	*B(p.Add(a, v(u(l4))+12)) = b(base.B2i32(X == 0))
	goto a
B:
	W = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l4))+8)) = W + -1
	goto a
C:
	V = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l4))+8)) = V + 1
	goto a
w:
	*I(p.Add(a, v(u(l4))+4)) = -1
	goto a
v:
	*I(p.Add(a, v(u(l4))+4)) = 1
	goto a
u:
	switch d + -60 {
	case 0:
		goto B
	case 1:
		goto b
	case 2:
		goto C
	default:
		goto A
	}
p:
	E = 0 - j
	goto q
r:
	F = j
	goto s
D:
	ag = 65
	*B(p.Add(a, v(u(l4))+20)) = b(ag)
	ah = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = f - ah
	ai = i(*B(p.Add(a, u(f))))
	K = base.B2i32(ai == 42)
	*B(p.Add(a, v(u(l4))+13)) = b(K)
	L = f + K
	goto g
m:
	f = e
E:
	Y = *I(p.Add(a, v(u(l0))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	k = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l0, g+12, f, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = i(*B(p.Add(a, v(u(g))+12)))
	if ab&7 != 0 {
		goto F
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ac&255 != 95 {
		goto D
	}
F:
	if k != 0 {
		goto G
	}
	G = 1
H:
	if 0 < k {
		goto I
	}
	H = G
J:
	r = f + H
	if u(r) < u(l2) {
		f = r
		goto E
	}
	ad = *I(p.Add(a, u(l3)))
	s = r
	J = ad
	goto n
G:
	G = 0 - k
	goto H
I:
	H = k
	goto J
}
func Fn56396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, X, b, Y, D, f, E, F, G, K, Z, h, l, aa, d, n i
	var o, q, r, s, ab, ac, ad, ae, af, L, N, c, O, P, ag, Q i
	var ah, ai, aj, R, T, U, V, ak, g, t, al, e, w, x, y, z i
	var A, am, an, ao, ap, aq, W, B i
	var ar j
	_, _, _ = ac, ai, an
	C = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 42, 1))))
	if Y < C {
		goto e
	}
	D = 101
f:
	f = l1 + D
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	F = 8
	G = E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))
	K = G & 65535
	Z = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = f & (Z - h)
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if aa <= -1 {
		goto g
	}
	d = K
c:
	if u(d) < u(h) {
		goto h
	}
	n = *I(p.Add(a, v(u(l))+34))
	o = *I(p.Add(a, v(u(l))+4))
	q = 24
	r = 65280
	s = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = o<<(uint(q)%32) | o&r<<(uint(s)%32) | (i(u(o)>>(uint(s)%32))&r | i(u(o)>>(uint(q)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = f
	*I(p.Add(a, v(u(b))+36)) = (h + -1) & f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n<<(uint(q)%32) | n&r<<(uint(s)%32) | (i(u(n)>>(uint(s)%32))&r | i(u(n)>>(uint(q)%32)))
	ab = *I(p.Add(a, k[44]))
	ac = Fn9386(m, ab, 1557723, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = 99
	goto f
g:
	if G&65535 == 0 {
		d = C
		goto c
	}
	d = (h + -1) & (f + K)
	goto c
h:
	if d != 0 {
		goto k
	}
	L = 0
l:
	N = 0
	c = L
	O = N
	P = N
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 1388
	*I(p.Add(a, v(u(b))+56)) = 518209
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ar = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = ar
	Q = Fn59087(m, c, ag, P, -1, b+24, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn56391(m, l0, c, Q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	T = 8
	U = R<<(uint(T)%32) | i(u(R)>>(uint(T)%32))
	V = U & 65535
	ak = 0
	g = *I(p.Add(a, k[43]))
	t = (ak - g) & c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if -1 < al {
		e = V
		goto d
	}
	if U&65535 != 0 {
		goto n
	}
	e = 0
d:
	if u(e) < u(g) {
		goto o
	}
	w = *I(p.Add(a, v(u(t))+34))
	x = *I(p.Add(a, v(u(t))+4))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = (g + -1) & c
	*I(p.Add(a, v(u(b))+12)) = w<<(uint(y)%32) | w&z<<(uint(A)%32) | (i(u(w)>>(uint(A)%32))&z | i(u(w)>>(uint(y)%32)))
	am = *I(p.Add(a, k[44]))
	an = Fn9386(m, am, 1557723, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
b:
	return 0
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = l + d
	goto l
p:
	m.G0 = b + 64
	return W
o:
	W = O + 1
	if e != 0 {
		goto q
	}
	B = 0
r:
	if (g+-1)&B&-5 != 112 {
		c = B
		O = W
		P = Q
		goto m
	}
	goto p
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = (g + -1) & (c + V)
	goto d
q:
	B = t + e
	goto r
}
func Fn56764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, c, f, s, t, y, z, A, C, D, E, F, U, G, d, g i
	var V, w, W, H, h, K, L, N, X, Y, Z, x, aa, ab, k, b i
	var l, O, P, ac, ad, Q, ae, af i
	var n, e, ag, ah, ai, aj, ak, al, am, an, R, ao, S, ap, o, aq j
	var q, ar, r, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG j
	T = m.G0
	c = T - 64
	m.G0 = c
	base.MemoryFill(m, c, i(0), i(60))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
		goto b
	}
	s = f
	t = c
	y = 60
c:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if z != A {
		goto d
	}
	C = 1
	D = y + -1
	if D != 0 {
		s = s + C
		t = t + C
		y = D
		goto c
	}
	E = 0
e:
	if E != 0 {
		goto f
	}
b:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = n
	F = 0
	*I(p.Add(a, v(u(l1))+24)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = -1
	e = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	*J(p.Add(a, v(u(l1))+36)) = e
	*J(p.Add(a, v(u(l1))+28)) = e
	*J(p.Add(a, v(u(l1))+16)) = e
	*J(p.Add(a, v(u(l1))+8)) = e
	*J(p.Add(a, u(l1))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = n
	Q = F
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4))) = Q
	m.G0 = c + 64
	return
h:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = (U - G) & f
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	ah = j(*B(p.Add(a, v(u(d))+4)))
	ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = ag<<16 | ah<<24 | ai<<8 | aj | base.I64_extend_i32_u(f-d)<<32
	g = *I(p.Add(a, u(l0)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	w = 8
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	H = V<<(uint(w)%32) | W
	h = *I(p.Add(a, u(g)))
	K = 24
	L = 65280
	N = h<<(uint(K)%32) | h&L<<(uint(w)%32) | (i(u(h)>>(uint(w)%32))&L | i(u(h)>>(uint(K)%32)))
	if N == -1 {
		goto j
	}
	if u(H) <= 37 {
		goto i
	}
j:
	if u((G+-1)&g) <= 37 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.I64_extend_i32_u(H)<<32 | base.I64_extend_i32_u(N)
	Fn56719(m, c, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = ak
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn56765(m, c, Y+12, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = al
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 4))) = ab
	k = 8
	am = *J(p.Add(a, base.MemoryEA(m, v(u(x+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = am
	b = *I(p.Add(a, u(l0)))
	an = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 29, 1))))
	R = 32
	ao = j(*B(p.Add(a, v(u(b))+28)))
	S = 40
	ap = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 1))))
	o = 24
	aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	q = 16
	ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	r = 8
	as = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = an<<(uint(R)%64) | ao<<(uint(S)%64) | ap<<(uint(o)%64) | aq<<(uint(q)%64) | ar<<(uint(r)%64) | as
	at = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	au = j(*B(p.Add(a, v(u(b))+34)))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	aw = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 37, 1))))
	ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 38, 1))))
	ay = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = at<<(uint(R)%64) | au<<(uint(S)%64) | av<<(uint(o)%64) | aw<<(uint(q)%64) | ax<<(uint(r)%64) | ay
	az = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 41, 1))))
	aA = j(*B(p.Add(a, v(u(b))+40)))
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	aC = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = az<<(uint(q)%64) | aA<<(uint(o)%64) | aB<<(uint(r)%64) | aC
	aD = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 45, 1))))
	aE = j(*B(p.Add(a, v(u(b))+44)))
	aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 1))))
	aG = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = aD<<(uint(q)%64) | aE<<(uint(o)%64) | aF<<(uint(r)%64) | aG
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	O = 24
	P = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = l<<(uint(O)%32) | l&P<<(uint(k)%32) | (i(u(l)>>(uint(k)%32))&P | i(u(l)>>(uint(O)%32)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 53, 1))))
	Q = ac<<(uint(k)%32) | ad
	goto g
d:
	E = z - A
	goto e
a:
	return
}
func Fn57118(m *base.Module, l0 int32) {
	a := m.M
	var R, b, T, W, X, Y, g, c, Z, s, z, h, A, aa, B, e i
	var C, ab, t, D, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, l i
	var d, an, w, E, n, F, ao, G, f, H, ap, x, K, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL i
	var aM, L, aN, N, O, y, o, q, P, Q, r, aO, aP, aQ j
	_, _ = W, aH
	R = m.G0
	b = R - 32
	m.G0 = b
	T = base.AtomicLoad32_8u(m, l0, i(2745))
	if T != 1 {
		goto b
	}
	W = Fn54952(m, l0+384, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if g == Y {
		goto c
	}
	c = Fn9646(m, b+20, 540094)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = g + 100
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+96)), 4, 4)))
	if z == 0 {
		goto d
	}
	h = z
	A = s
g:
	aa = Fn15126(m, h+16, c)
	a = m.M
	B = base.I32_extend8_s(aa)
	if B < 0 {
		goto h
	}
	e = h
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(B)>>29)&4)), 0, 4)))
	if C != 0 {
		h = C
		A = e
		goto g
	}
	if e == s {
		goto d
	}
	ab = Fn15126(m, c, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ab) {
		t = e
		goto j
	}
d:
	t = s
j:
	if t == g+100 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	m.T0[ad].(func(*base.Module, i))(m, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
k:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aj {
		goto c
	}
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
c:
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	am = 0
	l = *I(p.Add(a, k[45]))
	if l == am {
		goto e
	}
	d = Fn9646(m, b+20, 305892)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = l + 100
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 4, 4)))
	if E == 0 {
		goto f
	}
	n = E
	F = w
m:
	ao = Fn15126(m, n+16, d)
	a = m.M
	G = base.I32_extend8_s(ao)
	if G < 0 {
		goto n
	}
	f = n
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		n = H
		F = f
		goto m
	}
	if f == w {
		goto f
	}
	ap = Fn15126(m, d, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(ap) {
		x = f
		goto p
	}
f:
	x = w
p:
	if x == l+100 {
		goto q
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	m.T0[ar].(func(*base.Module, i))(m, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto r
	}
q:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ax {
		goto e
	}
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
e:
	N = Fn53696(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if v(N+-1) < v(L) {
		goto s
	}
	y = L
t:
	if v(O) < v(y) {
		goto u
	}
	o = y
v:
	if o&511 == 0 {
		goto w
	}
	q = o
x:
	P = q & 508
	if v(P) <= 11 {
		goto y
	}
	if P == 508 {
		goto z
	}
	Q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(Q) < v(q) {
		goto A
	}
	r = Q
B:
	aO = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if v(aO) < v(r) {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 283
	*I(p.Add(a, v(u(b))+12)) = 510257
	aP = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = aP
	Fn52839(m, l0+2688, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2720, 8)))
	if v(r) <= v(aQ) {
		goto D
	}
	*J(p.Add(a, v(u(l0))+2720)) = r
D:
	aC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(aC))
	aD = base.AtomicLoad32_8u(m, l0, i(2716))
	if aD != 1 {
		goto b
	}
	aE = 0
	base.AtomicStore32_8(m, l0, i(2716), aE)
	aF = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = aI + 1
b:
	m.G0 = b + 32
	return
C:
	Fn58989(m, 1471562, 510257, 264)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 908169, 510257, 257)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 907009, 510257, 254)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	af = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ag {
		goto E
	}
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
h:
	e = A
	goto i
r:
	at = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < au {
		goto F
	}
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
n:
	f = F
	goto o
s:
	y = N
	goto t
u:
	o = O
	goto v
w:
	q = o + -500
	goto x
A:
	r = q
	goto B
}
func Fn57542(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ay, az, ae, af, ag, ah, aA, aB, ai, aj, aC, aD, aE, l, aF, G i
	var c, aG, K, n, z, ak, C, al, L, o, N, f, O, A, D, P i
	var q, Q, g, am, an, ao, ap, r, R, aH, aI, aJ, aK, aL, aq, aM i
	var aN, s, t, e, aO, aP, aQ, aR, aS, ar, aT, aU, w, aV, d, aW i
	var as, at, aX, au, y, aY, E, aZ, av, a0, a1, a2, a3, a4, x, F i
	var S, a5, aw, a6, ax i
	T = 56
	U = 65280
	V = 40
	W = 16711680
	X = 24
	Y = 4278190080
	Z = 8
	aa = j(v(l1) >> (uint(Z) % 64))
	ab = j(v(l1) >> (uint(X) % 64))
	ac = j(v(l1) >> (uint(V) % 64))
	ad = j(v(l1) >> (uint(T) % 64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l1<<(uint(T)%64) | l1&U<<(uint(V)%64) | (l1&W<<(uint(X)%64) | l1&Y<<(uint(Z)%64)) | (aa&Y | ab&W | (ac&U | ad))
	if l2 == 0 {
		goto d
	}
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1089, 1))) = b(ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1100, 4)))
	ae = -3
	if u(ae) < u(az+ae) {
		goto d
	}
	af = *I(p.Add(a, v(u(l2))+552))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 520, 4)))
	if u(ag+22) < 513 {
		ai = af
		aj = ag
		goto e
	}
	ah = Fn53450(m, l2+544)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 520, 4)))
	ai = ah
	aj = aB
e:
	aC = base.I32_wrap_i64(aa)
	aD = base.I32_wrap_i64(j(v(l1) >> 16))
	aE = base.I32_wrap_i64(ab)
	l = base.I32_wrap_i64(j(v(l1) >> 32))
	aF = base.I32_wrap_i64(l1)
	G = 8
	c = ai + aj
	aG = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = (aG - K) & l0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	ak = 16
	C = i(*B(p.Add(a, v(u(n))+4)))
	al = 24
	L = z<<(uint(ak)%32) | C<<(uint(al)%32)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	N = L | o<<(uint(G)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))))
	O = N | f
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 35, 1))))
	D = i(*B(p.Add(a, v(u(n))+34)))
	P = A<<(uint(ak)%32) | D<<(uint(al)%32)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))))
	Q = P | q<<(uint(G)%32)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 37, 1))))
	am = Q | g
	if am != 0 {
		goto g
	}
	if u(K) < 32769 {
		goto h
	}
	an = 4194304
i:
	if u(K) < 16385 {
		goto j
	}
	ao = an
k:
	ap = base.I32_div_u_s(ao, K)
	if u(O) < u(ap) {
		goto l
	}
	if u(O) < u(ap*3) {
		d = c
		goto m
	}
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
	R = c + 1
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(g)
	s = R
	t = 1
a:
	e = s + t
	if 127 < u(O) {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	w = 1
b:
	aV = *I(p.Add(a, v(u(l2))+1096))
	*I(p.Add(a, v(u(l2))+1096)) = aV + 1
	d = e + w
m:
	aW = *I(p.Add(a, k[43]))
	as = (aW + -1) & l0
	at = 8
	aX = as<<(uint(at)%32) | i(u(as&65280)>>(uint(at)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(aX)
	au = d + 2
	if 549755813887 < v(l1) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(l)
	x = 1
c:
	F = au + x
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 3, 1))) = b(aF)
	*B(p.Add(a, v(u(F))+2)) = b(aC)
	*B(p.Add(a, v(u(F))+1)) = b(aD)
	*B(p.Add(a, u(F))) = b(aE)
	S = *I(p.Add(a, v(u(l2))+552))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 520, 4)))
	aw = F - S + 4
	*I(p.Add(a, v(u(S))+520)) = aw
	a6 = *I(p.Add(a, v(u(l2))+560))
	ax = -16777217
	*I(p.Add(a, v(u(l2))+560)) = a6 - a5&ax + aw&ax
d:
	return
f:
	return
q:
	if 16383 < u(Q) {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(g)
	aH = q | 128
	*B(p.Add(a, v(u(c))+1)) = b(aH)
	s = r
	t = 2
	goto a
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
	r = c + 1
	if 127 < u(am) {
		goto q
	}
	R = r
	goto n
h:
	an = 2097152
	goto i
j:
	ao = 1048576
	goto k
r:
	if !(2097151 < u(P)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(g)
		*B(p.Add(a, v(u(c))+2)) = b(q)
		aI = A | 192
		*B(p.Add(a, v(u(c))+1)) = b(aI)
		s = r
		t = 3
		goto a
	}
	if !(15 < u(D&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(g)
		*B(p.Add(a, v(u(c))+3)) = b(q)
		*B(p.Add(a, v(u(c))+2)) = b(A)
		aJ = D | 224
		*B(p.Add(a, v(u(c))+1)) = b(aJ)
		s = r
		t = 4
		goto a
	}
	if !(u(Q) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(g)
		aK = q & 251
		*B(p.Add(a, v(u(c))+1)) = b(aK)
		s = r
		t = 2
		goto a
	}
	if !(u(P) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(g)
		*B(p.Add(a, v(u(c))+2)) = b(q)
		aL = A & 253
		*B(p.Add(a, v(u(c))+1)) = b(aL)
		s = r
		t = 3
		goto a
	}
	aq = 255
	if D&aq == aq {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(g)
		*B(p.Add(a, v(u(c))+3)) = b(q)
		*B(p.Add(a, v(u(c))+2)) = b(A)
		aM = 254
		*B(p.Add(a, v(u(c))+1)) = b(aM)
		s = r
		t = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(g)
	*B(p.Add(a, v(u(c))+4)) = b(q)
	*B(p.Add(a, v(u(c))+3)) = b(A)
	*B(p.Add(a, v(u(c))+2)) = b(D)
	aN = 240
	*B(p.Add(a, v(u(c))+1)) = b(aN)
	s = r
	t = 5
	goto a
o:
	if !(16383 < u(N)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(f)
		aO = o | 128
		*B(p.Add(a, u(e))) = b(aO)
		w = 2
		goto b
	}
	if !(2097151 < u(L)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(f)
		*B(p.Add(a, v(u(e))+1)) = b(o)
		aP = z | 192
		*B(p.Add(a, u(e))) = b(aP)
		w = 3
		goto b
	}
	if !(15 < u(C&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(e))+2)) = b(o)
		*B(p.Add(a, v(u(e))+1)) = b(z)
		aQ = C | 224
		*B(p.Add(a, u(e))) = b(aQ)
		w = 4
		goto b
	}
	if !(u(N) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(f)
		aR = o & 251
		*B(p.Add(a, u(e))) = b(aR)
		w = 2
		goto b
	}
	if !(u(L) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(f)
		*B(p.Add(a, v(u(e))+1)) = b(o)
		aS = z & 253
		*B(p.Add(a, u(e))) = b(aS)
		w = 3
		goto b
	}
	ar = 255
	if C&ar == ar {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(e))+2)) = b(o)
		*B(p.Add(a, v(u(e))+1)) = b(z)
		aT = 254
		*B(p.Add(a, u(e))) = b(aT)
		w = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(f)
	*B(p.Add(a, v(u(e))+3)) = b(o)
	*B(p.Add(a, v(u(e))+2)) = b(z)
	*B(p.Add(a, v(u(e))+1)) = b(C)
	aU = 240
	*B(p.Add(a, u(e))) = b(aU)
	w = 5
	goto b
p:
	y = base.I32_wrap_i64(ac)
	if !(70368744177663 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(l)
		aY = y | 128
		*B(p.Add(a, v(u(d))+2)) = b(aY)
		x = 2
		goto c
	}
	E = base.I32_wrap_i64(j(v(l1) >> 48))
	if !(9007199254740991 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(l)
		*B(p.Add(a, v(u(d))+3)) = b(y)
		aZ = E | 192
		*B(p.Add(a, v(u(d))+2)) = b(aZ)
		x = 3
		goto c
	}
	av = base.I32_wrap_i64(ad)
	if !(1152921504606846975 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(l)
		*B(p.Add(a, v(u(d))+4)) = b(y)
		*B(p.Add(a, v(u(d))+3)) = b(E)
		a0 = av | 224
		*B(p.Add(a, v(u(d))+2)) = b(a0)
		x = 4
		goto c
	}
	if !(v(l1) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(l)
		a1 = y & 251
		*B(p.Add(a, v(u(d))+2)) = b(a1)
		x = 2
		goto c
	}
	if !(v(l1) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(l)
		*B(p.Add(a, v(u(d))+3)) = b(y)
		a2 = E & 253
		*B(p.Add(a, v(u(d))+2)) = b(a2)
		x = 3
		goto c
	}
	if !(v(l1) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(l)
		*B(p.Add(a, v(u(d))+4)) = b(y)
		*B(p.Add(a, v(u(d))+3)) = b(E)
		a3 = 254
		*B(p.Add(a, v(u(d))+2)) = b(a3)
		x = 4
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(l)
	*B(p.Add(a, v(u(d))+5)) = b(y)
	*B(p.Add(a, v(u(d))+4)) = b(E)
	*B(p.Add(a, v(u(d))+3)) = b(av)
	a4 = 240
	*B(p.Add(a, v(u(d))+2)) = b(a4)
	x = 5
	goto c
}
func Fn57734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, Z, c, aa, t, ab, ac, ad, ae, af, w, x, ag, r, ah, ai i
	var y, aj, z, A, ak, C, e, D, E, F, G, al, f, g, am, d i
	var l, n, an, K, L, N, ao, ap, O, P, aq, Q, ar, as, at, R i
	var au, o, T, U, V, q, W, X, Y, av, aw, ax, ay i
	var az j
	_ = aw
	s = 0
	Z = m.G0
	c = Z - 480
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+464)), 0, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8))) = 0
	*I(p.Add(a, v(u(c))+48)) = 100
	*I(p.Add(a, v(u(c))+44)) = s
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	t = (aa + -1) & l0
	switch t + -99 {
	case 0, 2:
		goto b
	default:
	}
	if t&-5 != 112 {
		goto f
	}
	Fn57723(m, l1, l2, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c + 480
	return
g:
	o = *I(p.Add(a, v(u(g))+34))
	T = 24
	U = 65280
	V = 8
	q = *I(p.Add(a, v(u(g))+4))
	W = 24
	X = 65280
	Y = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = q<<(uint(W)%32) | q&X<<(uint(Y)%32) | (i(u(q)>>(uint(Y)%32))&X | i(u(q)>>(uint(W)%32)))
	*I(p.Add(a, v(u(c))+28)) = o<<(uint(T)%32) | o&U<<(uint(V)%32) | (i(u(o)>>(uint(V)%32))&U | i(u(o)>>(uint(T)%32)))
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = (f + -1) & e
	av = *I(p.Add(a, k[44]))
	aw = Fn9386(m, av, 1557723, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = 0
	ac = Fn57547(m, l3, l0, l2, 76, 2, c+476)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(c))+476))
	af = *I(p.Add(a, k[43]))
	w = (af + -1) & l0
	x = 8
	ag = w<<(uint(x)%32) | i(u(w&65280)>>(uint(x)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))) = h(ag)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 552, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 520, 4)))
	ai = *I(p.Add(a, v(u(c))+476))
	y = ai - r + 2
	*I(p.Add(a, v(u(r))+520)) = y
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 560, 4)))
	z = -16777217
	*I(p.Add(a, v(u(l3))+560)) = aj - ah&z + y&z
h:
	*I(p.Add(a, v(u(c))+468)) = l1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if ak < 0 {
		goto i
	}
	C = 101
j:
	e = A + C
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	E = 8
	F = D<<(uint(E)%32) | i(u(D)>>(uint(E)%32))
	G = F & 65535
	al = 0
	f = *I(p.Add(a, k[43]))
	g = e & (al - f)
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if -1 < am {
		d = G
		goto c
	}
	if F&65535 != 0 {
		goto k
	}
	d = 0
c:
	if u(f) <= u(d) {
		goto g
	}
	if d != 0 {
		goto l
	}
	l = 0
m:
	*I(p.Add(a, v(u(c))+460)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 14862257, 1))))
	if an != 1 {
		goto n
	}
	*I(p.Add(a, v(u(l3))+1100)) = 1
n:
	if l == l0 {
		goto d
	}
	K = l
	L = c + 48
o:
	*I(p.Add(a, v(u(c))+40)) = 1132
	*I(p.Add(a, v(u(c))+36)) = 515924
	az = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+8)) = az
	N = Fn59087(m, K, l2, L, -1, c+8, c+44)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn57713(m, c+456, l2, N, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+460))
	if O != l0 {
		K = O
		L = N
		goto o
	}
	P = *I(p.Add(a, v(u(c))+44))
	if P == 0 {
		goto d
	}
	Fn57725(m, P)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	Q = *I(p.Add(a, v(u(l3))+1100))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q<<2+n)), 14862256, 1))))
	if ar != 1 {
		goto p
	}
	*I(p.Add(a, v(u(l3))+1100)) = n
p:
	if n != 2 {
		goto b
	}
	if Q != 2 {
		goto b
	}
	as = i(*B(p.Add(a, v(u(l3))+1090)))
	if as != 1 {
		goto e
	}
	at = *I(p.Add(a, v(u(l3))+1092))
	Fn57557(m, 18416520, at)
	a = m.M
	R = 0
	*I(p.Add(a, v(u(l3))+1092)) = R
	*B(p.Add(a, v(u(l3))+1090)) = b(R)
	au = *I(p.Add(a, v(u(l3))+1100))
	if au != 2 {
		goto e
	}
	*I(p.Add(a, v(u(l3))+1100)) = 0
e:
	*I(p.Add(a, v(u(l3))+1100)) = 2
	goto b
a:
	return
i:
	C = 99
	goto j
k:
	d = (f + -1) & (e + G)
	goto c
l:
	l = g + d
	goto m
}
func Fn57740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, b, l, c, z, A, n, C, D, E, F, G, H, J, o i
	var K, L, N, O, P, q, r, s, e, Q, f, R, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, t, ae, af, g, ag, d, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, w i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, x i
	var aK, aL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, R, V, X, Z, ac, ah, ak, am, ao, aq, au, ax, aA, aG, aI
	h = 0
	y = m.G0
	b = y - 304
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = (h - l) & l0
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if base.B2i32(z < h) != base.B2i32(A < h) {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	n = (l + -1) & l0
	C = i(*B(p.Add(a, v(u(c))+40)))
	D = i(*B(p.Add(a, v(u(c))+41)))
	if u(C<<8|D) < u(n) {
		goto g
	}
	if u(n) <= 93 {
		goto h
	}
	E = Fn57943(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, k[43]))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u((G-H)&l0)), 42, 1))))
	if -1 < J {
		goto i
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if 192 <= u(o) {
		goto j
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	q = o
	r = K<<8 | L
k:
	s = q & 15
	if u(s) < 9 {
		goto l
	}
	e = Fn52838(m, b, 2, 12690)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	f = e + 4
	R = Fn9639(m, f, 1528636, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *I(p.Add(a, k[43]))
	V = Fn8123(m, f, (U+-1)&l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = Fn9639(m, f, 1520244, 18)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = Fn8123(m, f, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	aI = Fn59015(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	x = 0
m:
	m.G0 = b + 304
	return x
n:
	aG = Fn59015(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
h:
	Fn58989(m, 1009880, 501520, 535)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1447301, 501520, 534)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 502297, 501520, 532)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1417380, 515924, 1705)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	w = Fn52838(m, b+152, 1, 13989)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150416
	aA = Fn59015(m, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	q = P
	r = N<<8 | O
	goto k
l:
	t = i(u(r) >> 3)
	ae = i(*B(p.Add(a, v(u(c))+42)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if u(t) < u(ae<<8&32512|af) {
		x = 1
		goto m
	}
	g = Fn52838(m, b, 2, 12691)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150336
	d = g + 4
	ah = Fn9639(m, d, 1528653, 15)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, k[43]))
	ak = Fn8123(m, d, (aj+-1)&l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = Fn9639(m, d, 1520253, 9)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = Fn8123(m, d, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = Fn9639(m, d, 1555618, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = i(*B(p.Add(a, v(u(c))+42)))
	at = i(*B(p.Add(a, v(u(c))+43)))
	au = Fn8115(m, d, as<<8&32512|at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto n
c:
	ab = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn59015(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
b:
	aw = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn59015(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
}
func Fn58431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aw, h, V, t, W, w, X, x, ax, ay, y, z, b, Y, Z, A i
	var aa, az, l, C, n, d, D, aA, aB, ab, aC, ac, aD, ad, o, aE i
	var E, q, c, k, aF, e, ae, F, aG, G, K, aH, af, aI, aJ, aK i
	var g, ag, ah, aL, aM, aN, aO, aP, ai, r, aj, aQ, L, N, O, ak i
	var al, am, an, ao, P, aR, Q, R, S, ap, aq, ar, as, at, T, aS i
	var s, aT, aU, f, au, aV, av, aW i
	var aX, aY, aZ j
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aw&64 != 0 {
		goto j
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 2))))
	V = h * 96
	t = V + 36
	W = (V + 43) & 16777192
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	aX = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(W)+base.I64_extend_i32_u(X)) <= v(aX) {
		y = w
		z = X
		goto f
	}
	x = Fn59052(m, l4, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	if x != 0 {
		goto k
	}
	b = 0
l:
	if t == 0 {
		goto m
	}
	base.MemoryFill(m, b, i(0), t)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 36
	*I(p.Add(a, v(u(b))+24)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = h
	Y = 0
	*I(p.Add(a, v(u(b))+4)) = Y
	*I(p.Add(a, u(b))) = l4
	if h == Y {
		goto n
	}
	Z = h
	A = b + 124
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = l4
	aa = Z + -1
	if aa != 0 {
		Z = aa
		A = A + 96
		goto o
	}
n:
	az = i(*H(p.Add(a, v(u(l3))+2)))
	if az != 0 {
		goto p
	}
	av = 0
q:
	*I(p.Add(a, v(u(b))+24)) = av
	return b
j:
	Fn58989(m, 1471015, 516888, 780)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + W
	b = y + z
	goto l
k:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = ay
	goto f
d:
	return 0
p:
	l = 0
	C = l
	n = l
	d = l
	D = l
r:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if aA&4 == 0 {
		o = n
		goto s
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	ab = aB + D
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 4)))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab+8)), 0, 2))))
	if aD&4095 != 0 {
		goto t
	}
	ad = ac & 32767
u:
	o = ad
s:
	if o != 0 {
		goto v
	}
	E = 0
w:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+12+o<<2)), 0, 4)))
	if 0 <= q {
		goto x
	}
	c = -1
e:
	k = l0 + E
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	e = aF + C
	ae = e + 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+13)), 0, 1))))
	if aG&64 == 0 {
		goto y
	}
	if F != -4 {
		goto z
	}
	if c != -4 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if K != aH {
		r = 0
		goto c
	}
	af = 1
	if K == 0 {
		r = af
		goto c
	}
	aI = *I(p.Add(a, u(G)))
	aJ = *I(p.Add(a, v(u(k))+4))
	aK = *I(p.Add(a, v(u(G))+4))
	g = 0
	ag = K
A:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aK+g)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+g)), 0, 4)))
	if ah != aL {
		goto g
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aI+g)), 0, 4)))
	aN = *I(p.Add(a, u(k)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+g)), 0, 4)))
	aP = Fn9463(m, aM, aO, ah)
	a = m.M
	if aP != 0 {
		goto g
	}
	ai = ag + -1
	if ai == 0 {
		r = af
		goto c
	}
	g = g + 4
	ag = ai
	goto A
B:
	av = f
	goto q
t:
	ad = i(u(ac) >> 16)
	goto u
v:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8+o<<2)), 0, 4)))
	E = aE & 268435455
	goto w
x:
	if q&536870912 != 0 {
		c = -2
		goto e
	}
	if q&268435456 != 0 {
		c = -5
		goto e
	}
	c = q&268435455 - E
	goto e
b:
	au = n + 1
	aV = i(*H(p.Add(a, v(u(l3))+2)))
	if u(au) < u(aV) {
		C = C + 20
		n = au
		d = f
		D = D + 12
		goto r
	}
	goto B
a:
	aS = *I(p.Add(a, v(u(b))+28))
	s = aS + d*96
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 8))) = aY
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 4))) = aT
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+36)), 0, 8))) = aZ
	Fn53995(m, s, n, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	f = d + 1
	goto b
y:
	if c != F {
		goto a
	}
	if u(c+1) < 2 {
		f = d
		goto b
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = 0
	if c == Q {
		T = Q
		goto h
	}
	R = aR
	S = k
	ap = c
C:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if aq != ar {
		goto D
	}
	as = 1
	at = ap + -1
	if at != 0 {
		R = R + as
		S = S + as
		ap = at
		goto C
	}
	T = Q
h:
	if T == 0 {
		f = d
		goto b
	}
	goto a
z:
	if F != c {
		goto a
	}
	aj = -3
	if c&aj == aj {
		f = d
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = 0
	if c == L {
		P = L
		goto i
	}
	N = aQ
	O = k
	ak = c
E:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if al != am {
		goto F
	}
	an = 1
	ao = ak + -1
	if ao != 0 {
		N = N + an
		O = O + an
		ak = ao
		goto E
	}
	P = L
i:
	if P != 0 {
		goto a
	}
	f = d
	goto b
G:
	if r == 0 {
		goto a
	}
	f = d
	goto b
c:
	goto G
g:
	r = 0
	goto c
F:
	P = al - am
	goto i
D:
	T = aq - ar
	goto h
}
func Fn59522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, e, x, r, l, an, y, b, ao, ap, Q, f, aq, R, ar, as i
	var at, au, av, aw, n, z, ax, ay, az, aA, T, A, aB, aC, s, C i
	var D, U, aD, aE, aF, aG, t, aH, aI, aJ, c, aK, aL, aM, g, aN i
	var V, aO, aP, aQ, aR, aS, aT, o, E, aU, aV, aW, aX, W, F, X i
	var Y, aY, Z, aZ, G, K, a0, a1, a2, a3, a4, a5, a6, L, d, a7 i
	var a8, a9, h, ba, aa, bb, bc, bd, be, bf, bg, q, N, bh, bi, bj i
	var bk, ab, O, bl, ac, ad, bm, bn, ae, bo, bp, k, bq, br, af, bs i
	var bt, bu, ag, ah, bv, bw, ai, w, P, aj, bx, by, ak i
	var bz, bA, al j
	_, _ = aH, aI
	am = m.G0
	e = am - 16
	m.G0 = e
	if l2-l1 < 2 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = 0
	*I(p.Add(a, v(u(l0))+24)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	*I(p.Add(a, v(u(l0))+36)) = l3
	x = 0
	*I(p.Add(a, v(u(l0))+8)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = x
	r = *I(p.Add(a, u(l0)))
	l = r + 16
	Fn60583(m, l, base.I64_extend_i32_s(l1))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = l0 + 4
	b = Fn60585(m, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 128, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	if u(b) < 128 {
		n = b
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 1))))
	if aq != 0 {
		goto m
	}
	R = 65535
n:
	if u(R) < u(b) {
		goto o
	}
	ar = *I(p.Add(a, u(f)))
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(b)>>5)&134217726)), 0, 2))))
	n = b&63 + as
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	switch ax {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		T = -1
	}
s:
	A = T
f:
	aB = *I(p.Add(a, v(u(Q))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	s = x
	C = b
	D = A
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	aD = *I(p.Add(a, v(u(r))+44))
	if aD < U {
		goto t
	}
	bz = *J(p.Add(a, v(u(r))+48))
	al = bz + base.I64_extend_i32_u(U)
u:
	t = base.I32_wrap_i64(al)
	aH = base.B2i32(l2 <= t)
	if l2 <= t {
		goto h
	}
	if u(aC) <= u(D&65535) {
		goto h
	}
	aI = Fn60581(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = Fn60585(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 128, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	if u(c) < 128 {
		o = c
		goto c
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 1))))
	if aN != 0 {
		goto v
	}
	V = 65535
w:
	if u(V) < u(c) {
		goto x
	}
	aO = *I(p.Add(a, u(g)))
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(c)>>5)&134217726)), 0, 2))))
	o = c&63 + aP
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 23, 1))))
	switch aU {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		W = -1
	}
B:
	F = W
i:
	C = c
	D = F
	goto g
e:
	m.G0 = e + 16
	return
a:
	return
o:
	if 1114111 < u(b) {
		goto C
	}
	at = *I(p.Add(a, v(u(f))+16))
	if b < at {
		goto D
	}
	au = *I(p.Add(a, v(u(f))+12))
	n = au + -2
	goto b
m:
	R = 4095
	goto n
C:
	aw = *I(p.Add(a, v(u(f))+12))
	n = aw + -1
	goto b
D:
	av = Fn60021(m, f, b)
	a = m.M
	n = av
	goto b
r:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+n)), 0, 1))))
	T = aA
	goto s
q:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z+n<<2)), 0, 4)))
	A = az
	goto f
p:
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+n<<1)), 0, 2))))
	A = ay
	goto f
E:
	if ac < 1 {
		goto e
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	if 1 <= ad {
		goto F
	}
	ae = 0
G:
	if ae <= l1 {
		k = ad
		goto H
	}
	Fn60650(m, y, l1, 0, e+12)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(l0))+8))
	k = bp
H:
	if 1 <= k {
		goto I
	}
	af = 0
J:
	if l2 <= af {
		w = k
		goto j
	}
	if k < -1 {
		goto K
	}
	bs = *I(p.Add(a, v(u(l0))+12))
	if k < bs {
		ah = k
		goto L
	}
K:
	bt = Fn60648(m, y, k+1, e+12)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+8))
	if bt == 0 {
		w = ag
		goto j
	}
	ah = ag
L:
	bv = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(bv+ah<<2)), 0, 4))) = l2
	bw = *I(p.Add(a, v(u(l0))+8))
	ai = bw + 1
	*I(p.Add(a, v(u(l0))+8)) = ai
	w = ai
j:
	P = 0
	*I(p.Add(a, v(u(l0))+24)) = P
	if P < w {
		goto M
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
	ak = P
N:
	*I(p.Add(a, v(u(l0))+32)) = ak
	goto e
t:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	bA = m.T0[aF].(func(*base.Module, i) j)(m, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	al = bA
	goto u
h:
	if l2 <= t {
		ac = s
		goto O
	}
	X = 0
	Y = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, v(u(e))+12))
	if X < aY {
		G = X
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	if Z != 0 {
		goto P
	}
	G = 9359917
k:
	K = Fn59518(m, Y, C, G)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if K == 0 {
		L = s
		goto Q
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a1)), 200, 1))))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i, i, i, i, i) i)(m, K, l, t, l2, y, a2, e+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	L = a5 + s
Q:
	d = Fn60585(m, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 24, 4)))
	if u(d) < 128 {
		q = d
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 1))))
	if ba != 0 {
		goto R
	}
	aa = 65535
S:
	if u(aa) < u(d) {
		goto T
	}
	bb = *I(p.Add(a, u(h)))
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb+i(u(d)>>5)&134217726)), 0, 2))))
	q = d&63 + bc
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 23, 1))))
	switch bh {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
		ab = -1
	}
X:
	O = ab
l:
	bl = *I(p.Add(a, v(u(e))+12))
	if bl < 1 {
		s = L
		C = d
		D = O
		goto g
	}
	ac = L
O:
	goto E
x:
	if 1114111 < u(c) {
		goto Y
	}
	aQ = *I(p.Add(a, v(u(g))+16))
	if c < aQ {
		goto Z
	}
	aR = *I(p.Add(a, v(u(g))+12))
	o = aR + -2
	goto c
v:
	V = 4095
	goto w
Y:
	aT = *I(p.Add(a, v(u(g))+12))
	o = aT + -1
	goto c
Z:
	aS = Fn60021(m, g, c)
	a = m.M
	o = aS
	goto c
A:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+o)), 0, 1))))
	W = aX
	goto B
z:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E+o<<2)), 0, 4)))
	F = aW
	goto i
y:
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+o<<1)), 0, 2))))
	F = aV
	goto i
P:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	G = aZ
	goto k
T:
	if 1114111 < u(d) {
		goto aa
	}
	bd = *I(p.Add(a, v(u(h))+16))
	if d < bd {
		goto ab
	}
	be = *I(p.Add(a, v(u(h))+12))
	q = be + -2
	goto d
R:
	aa = 4095
	goto S
aa:
	bg = *I(p.Add(a, v(u(h))+12))
	q = bg + -1
	goto d
ab:
	bf = Fn60021(m, h, d)
	a = m.M
	q = bf
	goto d
W:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+q)), 0, 1))))
	ab = bk
	goto X
V:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(N+q<<2)), 0, 4)))
	O = bj
	goto l
U:
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+q<<1)), 0, 2))))
	O = bi
	goto l
F:
	bm = *I(p.Add(a, v(u(l0))+20))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	ae = bn
	goto G
I:
	bq = *I(p.Add(a, v(u(l0))+20))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+k<<2+-4)), 0, 4)))
	af = br
	goto J
M:
	aj = *I(p.Add(a, v(u(l0))+20))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = bx
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aj+w<<2+-4)), 0, 4)))
	ak = by
	goto N
}
func Fn59803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, K, L, N, O, P, r, b, Q, s, t, w, x, R, S, T i
	var V, h, k, y, z, l, W, X, A, B, Y, Z, aa, ab, ac, ad i
	var c, C, D, ae, af, n, ag, ah, d, ai, e, aj, E, ak, o, F i
	var f, G, H, al, q, am, an, ao, ap, aq, ar, J, as, at, au, av i
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH j
	_ = R
	g = m.G0
	Fn60623(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < L {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = 24359
	Fn60173(m, 18525888)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, u(l3)))
	if 0 < P {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if r != 0 {
		n = r
		goto d
	}
	b = Fn60392(m, 56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	t = *I(p.Add(a, u(l3)))
	if s < t {
		k = t
		goto e
	}
	w = 4
	x = b + w
	R = Fn60052(m, x, 24356, 24357, 0, w, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
	h = *I(p.Add(a, u(l3)))
	if 0 < h {
		k = h
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 24359
	*I(p.Add(a, u(b))) = x
	k = h
e:
	*I(p.Add(a, v(u(l0))+84)) = b
	y = *I(p.Add(a, v(u(l0))+76))
	if y == 0 {
		n = b
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z < 1 {
		c = b
		C = k
		goto l
	}
	l = z
m:
	W = *I(p.Add(a, v(u(l0))+76))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	A = l + -1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(X+A<<2)), 0, 4)))
	Y = *I(p.Add(a, v(u(l0))+84))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	m.T0[aa].(func(*base.Module, i, i, i))(m, B, Y, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 1 < u(l) {
		l = A
		goto m
	}
	ac = *I(p.Add(a, u(l3)))
	ad = *I(p.Add(a, v(u(l0))+84))
	c = ad
	C = ac
l:
	if C < 1 {
		goto n
	}
	if c == 0 {
		goto o
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D == 0 {
		goto p
	}
	Fn60054(m, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto q
	}
p:
	Fn60393(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
o:
	*I(p.Add(a, v(u(l0))+84)) = 0
c:
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, u(l3)))
	if aE < 1 {
		goto r
	}
	Fn60623(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
r:
	*I(p.Add(a, v(u(l1))+16)) = N
i:
	return l1
b:
	return 0
f:
	if d == 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto c
a:
	av = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto b
d:
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	d = m.T0[ah].(func(*base.Module, i, i, i) i)(m, l0, l2, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = -1
g:
	aj = *I(p.Add(a, u(l3)))
	if 0 < aj {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	o = e*12 + 8
	F = e
s:
	f = F + 1
	if ak <= f {
		goto f
	}
	G = *I(p.Add(a, u(E)))
	H = o + 12
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G+o+4)), 0, 4)))
	if al < 0 {
		o = H
		F = f
		goto s
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G+H)), 0, 4)))
	if d == 0 {
		goto t
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, i) i)(m, d, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		e = f
		goto g
	}
t:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 28, 4)))
	J = m.T0[ar].(func(*base.Module, i) i)(m, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	at = *I(p.Add(a, u(l3)))
	if 0 < at {
		goto h
	}
	*I(p.Add(a, u(l3))) = 7
h:
	Fn60631(m, l1, J, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = f
	goto g
j:
	*I(p.Add(a, u(l3))) = 7
	*I(p.Add(a, v(u(l0))+84)) = 0
	goto c
k:
	T = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
n:
	if c == 0 {
		goto c
	}
	n = c
	goto d
q:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g, R, C, S, D, T, U, V, W, X, Y, c, s, E, F i
	var Z, aa, t, G, ab, ac, ad, ae, af, d, H, K, ag, ah, ai, aj i
	var ak, w, L, al, N, am, an, ao, e, f, ap, aq, ar, as, at, au i
	var av, n, o, x, O, y, z, A, aw, P, ax, ay, az, h, l, aA i
	var Q, aB, aC, aD, q i
	var aE, aF, aG, aH j
	_ = aj
	r = 0
	g = m.G0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r < R {
		q = r
		goto c
	}
	C = 0
	S = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if D == S {
		goto g
	}
	T = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	V = m.T0[D].(func(*base.Module, i, i) i)(m, U, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		e = C
		f = T
		goto a
	}
	c = V
h:
	s = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if E == s {
		goto i
	}
	F = 0
	Z = *I(p.Add(a, k[46]))
	m.T0[E].(func(*base.Module, i, i))(m, Z, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		e = s
		f = F
		goto a
	}
i:
	t = 0
	G = *I(p.Add(a, k[47]))
	if G == t {
		goto j
	}
	ab = *I(p.Add(a, k[46]))
	ac = m.T0[G].(func(*base.Module, i, i) i)(m, ab, 28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		e = c
		f = t
		goto a
	}
	d = ac
k:
	H = 0
	K = *I(p.Add(a, k[48]))
	if K == H {
		goto l
	}
	ag = 0
	ah = *I(p.Add(a, k[46]))
	m.T0[K].(func(*base.Module, i, i))(m, ah, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		e = c
		f = H
		goto a
	}
l:
	if c == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	aj = 0
	ak = *I(p.Add(a, k[49]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = ak
	aE = *J(p.Add(a, k[50]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = aE
	aF = *J(p.Add(a, k[51]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aF
	aG = *J(p.Add(a, k[52]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aG
	w = l1 + 1
	if w != 0 {
		goto m
	}
	L = 11206224
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = L
	o = L
n:
	if l1 == 0 {
		goto o
	}
	base.MemoryCopy(m, o, l0, l1)
o:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+l1)), 0, 1))) = b(x)
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
	y = d
	z = x
	A = x
p:
	aw = 0
	P = *I(p.Add(a, k[48]))
	if P == aw {
		goto q
	}
	ax = *I(p.Add(a, k[46]))
	m.T0[P].(func(*base.Module, i, i))(m, ax, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto r
	}
	h = y
	l = z
e:
	if l == 11206224 {
		q = h
		goto c
	}
	aA = 0
	Q = *I(p.Add(a, k[48]))
	if Q == aA {
		goto s
	}
	aB = *I(p.Add(a, k[46]))
	m.T0[Q].(func(*base.Module, i, i))(m, aB, l)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto t
	}
	q = h
c:
	return q
d:
	*I(p.Add(a, u(l2))) = 7
	O = 0
	if d == 11206224 {
		h = O
		l = c
		goto e
	}
	y = O
	z = c
	A = d
	goto p
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	if n == 0 {
		goto d
	}
	o = n
	goto n
u:
	au = Fn9055(m, w)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	n = au
	goto f
a:
	ap = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn59310(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto v
	}
	Fn59310(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto w
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
b:
	return 0
g:
	X = Fn9055(m, 8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		e = C
		f = r
		goto a
	}
	c = X
	goto h
j:
	ae = Fn9055(m, 28)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		e = s
		f = t
		goto a
	}
	d = ae
	goto k
m:
	al = 0
	N = *I(p.Add(a, k[47]))
	if N == al {
		goto u
	}
	am = *I(p.Add(a, k[46]))
	an = m.T0[N].(func(*base.Module, i, i) i)(m, am, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		e = c
		f = d
		goto a
	}
	n = an
	goto f
v:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn9058(m, A)
	a = m.M
	h = y
	l = z
	goto e
r:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn9058(m, l)
	a = m.M
	q = h
	goto c
t:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60108(m *base.Module) int32 {
	a := m.M
	var Z, e, w, aa, ab, ac, b, x, y, f, z, A, ad, g, ae, af i
	var ag, ah, h, C, ai, j, aj, D, ak, al, am, an, E, c, F, G i
	var l, H, J, ao, K, ap, aq, n, L, ar, o, as, N, at, au, av i
	var aw, O, d, P, Q, q, R, S, ax, T, ay, az, r, V, aA, s i
	var aB, W, aC, aD, aE, aF, X, Y, aG, aH, aI, t i
	_ = ae
	Z = 0
	e = m.G0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18526232, 4)))
	if w == Z {
		goto e
	}
	Fn60054(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	*I(p.Add(a, k[53])) = ab
e:
	ac = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18526248, 4)))
	if b == ac {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x < 1 {
		goto g
	}
	y = 0
	f = y
	z = x
	A = y
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ad+f)), 0, 4)))
	if g == 0 {
		h = z
		goto i
	}
	ae = Fn59428(m, g+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn60393(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(b)))
	h = ah
i:
	C = A + 1
	if C < h {
		f = f + 4
		z = h
		A = C
		goto h
	}
g:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if ai == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(b))+4))
	if j == 11206224 {
		goto b
	}
	aj = 0
	D = *I(p.Add(a, k[48]))
	if D == aj {
		goto j
	}
	ak = *I(p.Add(a, k[46]))
	m.T0[D].(func(*base.Module, i, i))(m, ak, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto k
	}
b:
	Fn60393(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	E = 0
	*I(p.Add(a, k[54])) = E
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18526252, 4)))
	if c == E {
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if F < 1 {
		goto m
	}
	G = 0
	l = G
	H = F
	J = G
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ao+l)), 0, 4)))
	if K == 0 {
		n = H
		goto o
	}
	Fn60393(m, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(c)))
	n = aq
o:
	L = J + 1
	if L < n {
		l = l + 4
		H = n
		J = L
		goto n
	}
m:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if ar == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o == 11206224 {
		goto c
	}
	as = 0
	N = *I(p.Add(a, k[48]))
	if N == as {
		goto p
	}
	at = *I(p.Add(a, k[46]))
	m.T0[N].(func(*base.Module, i, i))(m, at, o)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto q
	}
c:
	Fn60393(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	O = 0
	*I(p.Add(a, k[55])) = O
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18526256, 4)))
	if d == O {
		goto r
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if P < 1 {
		goto s
	}
	Q = 0
	q = Q
	R = P
	S = Q
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ax+q)), 0, 4)))
	if T == 0 {
		r = R
		goto u
	}
	Fn60393(m, T)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, u(d)))
	r = az
u:
	V = S + 1
	if V < r {
		q = q + 4
		R = r
		S = V
		goto t
	}
s:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aA == 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(d))+4))
	if s == 11206224 {
		goto d
	}
	aB = 0
	W = *I(p.Add(a, k[48]))
	if W == aB {
		goto v
	}
	aC = *I(p.Add(a, k[46]))
	m.T0[W].(func(*base.Module, i, i))(m, aC, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto w
	}
d:
	Fn60393(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
r:
	X = 0
	*I(p.Add(a, k[56])) = X
	Y = *I(p.Add(a, k[57]))
	if Y == X {
		goto x
	}
	aG = Fn60118(m, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn60393(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
x:
	t = 0
	*I(p.Add(a, k[57])) = t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(18526236), 4))), u(t))
	return 1
a:
	return 0
j:
	Fn9058(m, j)
	a = m.M
	goto b
k:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9058(m, o)
	a = m.M
	goto c
q:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9058(m, s)
	a = m.M
	goto d
w:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60692(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, s, L, N, O, ai, t, P, Q, aj, R, ak, al, am, w, x i
	var S, d, an, ao, e, l, ap, T, aq, ar, as, at, au, g, U, av i
	var n, y, V, z, aw, ax, ay, az, aA, aB, aC, A, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, W, aV i
	var aW, X, Y, o, aX, Z, aa, aY, aZ, a0, a1, a2, a3, a4, c, f i
	var ab, C, q, r, D, ac, h, a5, ad, a6, a7, ae, E, F, a8, G j
	var H, af, ag, a9, ba, K, bb, bc j
	_ = a1
	ah = m.G0
	s = ah - 512
	m.G0 = s
	f = l0 + i(k[58])
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if L == 0 {
		goto d
	}
	N = 0
	*I(p.Add(a, u(f))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = N
	O = 18399584
	*I(p.Add(a, v(u(f))+8)) = O
	*I(p.Add(a, v(u(f))+4)) = O
	ai = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+12)) = ai
	t = L
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if P != 0 {
		t = P
		goto e
	}
d:
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12884, 1))) = b(Q)
	aj = *I(p.Add(a, v(u(l0))+v(k[59])))
	R = *I(p.Add(a, v(u(l0))+v(k[60])))
	if Q <= aj-R {
		goto f
	}
	c = 0
b:
	m.G0 = s + 512
	return c
f:
	ak = *I(p.Add(a, v(u(l0))+v(k[61])))
	al = *I(p.Add(a, v(u(l0))+v(k[62])))
	Fn60720(m, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+v(k[60])))
	x = *I(p.Add(a, v(u(l0))+v(k[59])))
	if x == w {
		goto g
	}
	S = 62 - base.I32_clz((x-w)>>4)<<1
h:
	Fn60693(m, w, x, S, 1)
	a = m.M
	d = -1
	an = Fn60682(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = d
		goto b
	}
	ab = 0
	e = R
	C = ab
	q = ab
i:
	l = *I(p.Add(a, v(u(l0))+v(k[61])))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	ap = *I(p.Add(a, v(u(l0))+v(k[59])))
	if e != ap {
		goto j
	}
	T = 0
	h = r
k:
	if h == q {
		g = l
		goto l
	}
	aq = *I(p.Add(a, v(u(l0))+v(k[63])))
	ar = *I(p.Add(a, v(u(l))+4))
	a5 = *J(p.Add(a, v(u(l))+8))
	ad = h - q
	as = Fn52246(m, aq, ar+base.I32_wrap_i64(q-a5), base.I32_wrap_i64(ad), 20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto m
	}
	a6 = *J(p.Add(a, v(u(l0))+536))
	*J(p.Add(a, v(u(l0))+536)) = a6 + ad
	au = *I(p.Add(a, v(u(l0))+v(k[61])))
	g = au
l:
	if T != 0 {
		goto n
	}
	V = e
	z = g
	af = C
	ag = h
o:
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	if h != a9 {
		K = af
		goto p
	}
	ba = Fn60721(m, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = ba
p:
	if K != -1 {
		e = V
		C = K
		q = ag
		goto i
	}
	ax = *I(p.Add(a, v(u(l0))+v(k[63])))
	ay = Fn52238(m, ax, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		c = d
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+v(k[63])))
	aB = Fn52215(m, aA, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = d
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+508))
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 664, 1))) = b(aD)
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 665, 1))))
	if aE != 1 {
		goto q
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 672, 4)))
	aG = Fn52215(m, aF, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		c = d
		goto b
	}
	aI = *I(p.Add(a, v(u(l0))+508))
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 665, 1))) = b(aJ)
q:
	aK = *I(p.Add(a, v(u(l0))+v(k[62])))
	aL = Fn52215(m, aK, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		c = d
		goto b
	}
	aN = *I(p.Add(a, v(u(l0))+508))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aP = Fn52070(m, s, aO, 9359917, 843881, 6)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(l0))+508))
	aS = Fn52219(m, aP, aR+4, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = d
		goto b
	}
	aU = *I(p.Add(a, v(u(l0))+508))
	W = Fn52214(m, aU+4, 67108864, 16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[62]))) = W
	if W != -1 {
		goto r
	}
	aW = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aW+496)), 0, 4)))
	if X != 0 {
		goto s
	}
	Y = -1
t:
	c = Y
	goto b
a:
	return 0
g:
	S = 0
	goto h
m:
	a0 = *I(p.Add(a, v(u(l0))+v(k[63])))
	a1 = Fn52215(m, a0, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+508))
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 664, 1))) = b(a4)
	c = d
	goto b
j:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if v(D) < v(r) {
		goto u
	}
	ac = r
v:
	T = base.B2i32(v(D) <= v(r))
	h = ac
	goto k
u:
	ac = D
	goto v
n:
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if v(ae) < v(a7) {
		y = g
		G = C
		H = ae
		goto c
	}
	U = g
w:
	E = Fn60721(m, U)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = *J(p.Add(a, v(u(e))+8))
	n = *I(p.Add(a, v(u(l0))+v(k[61])))
	if E == -1 {
		y = n
		G = E
		H = F
		goto c
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	if v(a8) <= v(F) {
		U = n
		goto w
	}
	y = n
	G = E
	H = F
c:
	V = e + 16
	z = y
	af = G
	ag = H
	goto o
r:
	o = *I(p.Add(a, v(u(l0))+508))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 688, 4)))
	Z = aX + 1
	*I(p.Add(a, v(u(o))+688)) = Z
	*I(p.Add(a, v(u(l0))+v(k[64]))) = Z
	aa = 0
	aY = *I(p.Add(a, v(u(o))+668))
	bb = *J(p.Add(a, v(u(o))+680))
	Fn60667(m, aY, bb, aa)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bc = *J(p.Add(a, v(u(l0))+536))
	*J(p.Add(a, v(u(l0))+528)) = bc
	c = aa
	goto b
s:
	Y = X
	goto t
}
func Fn62886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, h, f, F, G, H, k, K, l, n, o, L, N, q i
	var O, r, s, P, Q, R, t, S, w, T, x, V, c i
	var W, y, g, z, A, d, C, X, e, Y, Z, aa, ab, ac, ad, ae j
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	D = m.G0
	b = D - 224
	m.G0 = b
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if E&2 != 0 {
		c = 134
		goto a
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = W
	f = l2 + 24
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if F != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
b:
	s = 128
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = P
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	*I(p.Add(a, u(b))) = 11545148
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	base.MemoryFill(m, b+32, i(0), i(192))
	Q = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = Q
	R = i(*B(p.Add(a, v(u(l1))+3)))
	if R != 1 {
		goto c
	}
	t = *I(p.Add(a, v(u(l1))+16))
	if t == 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(b))+4))
	Fn61867(m, b+8, t+S*216)
	a = m.M
c:
	w = 134
	if h&3 != 2 {
		c = w
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if h != T {
		c = w
		goto a
	}
	x = l0 + 40
	g = *J(p.Add(a, v(u(b))+8))
	if g == 0 {
		goto f
	}
	V = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = g
	z = *J(p.Add(a, v(u(b))+24))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	if v(A) < v(z) {
		goto g
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = d * A
	*J(p.Add(a, v(u(l0))+56)) = d * z
	C = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+48)) = d * C
	X = base.I64_div_u_s(C, g)
	*J(p.Add(a, v(u(l0))+64)) = d * X
h:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = af
	ag = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l0))+104)) = ag * 1000000
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = ar * 1000
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = au
	c = 0
a:
	m.G0 = b + 224
	return c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	H = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	if k != 0 {
		goto i
	}
	l = 0
j:
	n = *I(p.Add(a, v(u(l2))+156))
	if u(l+-1) < u(G) {
		goto k
	}
	o = f
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	if n == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l2))+164))
	N = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if q != 0 {
		goto m
	}
	r = 0
n:
	if u(r+-1) < u(L) {
		s = 136
		goto e
	}
	goto b
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1968, 4)))
	l = K
	goto j
k:
	o = n
	goto l
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = O
	goto n
f:
	base.MemoryFill(m, x, i(0), i(224))
	c = 0
	goto a
g:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = e
	goto h
}
func Fn64490(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, d, t, k, w, g, l, ah, ai, aj, ak, x, y, z, b, al i
	var A, C, D, E, am, F, an, ao, G, ap, H, aq, J, ar, as, at i
	var K, n, o, L, au, N, O, P, av, h, Q, R, e, q, aw, r i
	var S, T, U, c, ax, V, s, W, X, Y, ay, Z, az, aA, aa, aB i
	var aC, f, aD, aE, ab, ac, ad, ae, j, af, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO i
	_, _, _, _, _ = aj, aF, aH, aJ, aN
	ag = m.G0
	d = ag - 16
	m.G0 = d
	t = l0 + 64
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if k == w {
		J = k
		goto f
	}
	g = k
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	y = l + -4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b = y - z
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	A = al + -1
	*I(p.Add(a, v(u(b))+8)) = A
	if A == 0 {
		goto h
	}
	C = (x+3)&-4 + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if C+z != D {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = D - C
b:
	G = *I(p.Add(a, v(u(l0))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(G))+4)) = ap - x
	H = g + 8
	if H != w {
		g = H
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	J = aq
f:
	*I(p.Add(a, v(u(l0))+68)) = J
	ar = i(*B(p.Add(a, v(u(l0))+56)))
	if ar != 0 {
		goto d
	}
	as = *I(p.Add(a, v(u(l0))+40))
	if as == 0 {
		goto d
	}
	at = *I(p.Add(a, v(u(l0))+44))
	K = 4
	n = at + K
	o = *I(p.Add(a, v(u(l0))+28))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))))
	if L&K == 0 {
		R = n
		goto i
	}
	au = *I(p.Add(a, v(u(l0))+32))
	N = n
	O = L
j:
	P = N + au
	if O&2 == 0 {
		h = P
		goto k
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	h = av + 4
k:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 1))))
	if Q&4 != 0 {
		N = h
		O = Q
		goto j
	}
	R = h
i:
	e = R
	q = o
l:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if aw != 0 {
		f = q
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if r == 0 {
		f = q
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = r + -4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	c = T - U
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	V = ax + -1
	*I(p.Add(a, v(u(c))+8)) = V
	s = *I(p.Add(a, u(e)))
	if V == 0 {
		goto m
	}
	W = (S+3)&-4 + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if W+U != X {
		goto c
	}
	*I(p.Add(a, v(u(c))+12)) = X - W
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(aa))+4)) = aB - S
	aC = *I(p.Add(a, v(u(l0))+28))
	f = aC
e:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	aE = *I(p.Add(a, v(u(l0))+32))
	ab = e
	ac = aD
n:
	ad = ab + aE
	if ac&2 == 0 {
		j = ad
		goto o
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae == 0 {
		goto d
	}
	j = ae + 4
o:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+f)), 0, 1))))
	if af&4 == 0 {
		e = j
		q = f
		goto l
	}
	ab = j
	ac = af
	goto n
a:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	E = *I(p.Add(a, v(u(l0))+16))
	if E == 0 {
		goto p
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if b == am {
		goto b
	}
p:
	F = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	an = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if b == an {
		goto b
	}
	Fn64412(m, F, d+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	aF = Fn64484(m, l0+120)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn64485(m, l0+92)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn64486(m, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn64388(m, l0+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto q
	}
	aN = Fn64478(m, l0+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.G0 = d + 16
	return l0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if Y == 0 {
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if c == ay {
		goto c
	}
r:
	Z = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if c == az {
		goto c
	}
	Fn64412(m, Z, d+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
q:
	m.ExcPending = 0
	m.G0 = d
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
func Fn64504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, W, y, z, f, A, X, C, Y, g, D, Z, aa, ab, E, l i
	var n, F, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, o i
	var q, ao, G, ap, K, aq, ar, e, r, c, as, k, L, N, b, at i
	var au, av, aw, ax, O, P, s, t, ay, Q, az, aA, aB, R, S, w i
	var aC, aD, aE, aF, aG, aH, aI, T, U i
	var aJ, aK, V j
	_ = aC
	x = m.G0
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 1))))
	if W != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+404))
	if y == 0 {
		goto c
	}
	z = l0 + 404
	f = y
	A = z
j:
	X = *I(p.Add(a, v(u(l0))+428))
	C = Fn64455(m, f+16, l1, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C < 0 {
		goto k
	}
	g = f
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		f = D
		A = g
		goto j
	}
	if g == z {
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+428))
	aa = Fn64455(m, l1, g+16, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if -1 < aa {
		U = 121
		goto d
	}
c:
	E = l0 + 408
	l = *I(p.Add(a, v(u(l0))+416))
	if l == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n != 0 {
		goto m
	}
	F = Fn64461(m, 1048576)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if F != 1 {
		goto n
	}
	ad = Fn64462(m, 1048576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	d = ad
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 16
	*J(p.Add(a, v(u(d))+4)) = 1048576
	*I(p.Add(a, u(d))) = F
	ah = *I(p.Add(a, v(u(l0))+416))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = d
	ai = *I(p.Add(a, v(u(l0))+416))
	o = ai
f:
	q = *I(p.Add(a, v(u(l0))+420))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	G = ao + 24
	ap = *I(p.Add(a, u(q)))
	if u(G) <= u(ap) {
		goto p
	}
	K = Fn9036(m, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 135
	Fn9040(m, K, 11578000, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return U
a:
	return 0
k:
	g = A
	goto l
g:
	U = T
	goto d
b:
	R = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if R == 0 {
		goto q
	}
	m.ExcPending = 1
	goto a
e:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = Fn64464(m, al, 24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	o = am
	goto f
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ak = *I(p.Add(a, v(u(n))+4))
	if u(aj+28) <= u(ak) {
		o = l
		goto f
	}
	goto e
n:
	af = Fn64463(m, 1048576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = af
	goto o
p:
	*I(p.Add(a, v(u(q))+4)) = G
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	c = e + r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	*I(p.Add(a, v(u(e))+12)) = r + 28
	as = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = as + 1
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = aJ
	k = c + 4
	L = *I(p.Add(a, v(u(l0))+404))
	if L != 0 {
		goto r
	}
	N = l0 + 404
	s = N
	t = N
h:
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, v(u(c))+12)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = k
	ay = *I(p.Add(a, v(u(l0))+400))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if Q == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+400)) = Q
s:
	az = *I(p.Add(a, v(u(l0))+404))
	Fn13373(m, az, k)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = k
	aA = 257
	*H(p.Add(a, u(l2))) = h(aA)
	aB = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+424)) = aB + 1
	T = 0
	goto g
r:
	b = L
i:
	at = *I(p.Add(a, v(u(l0))+428))
	au = Fn64455(m, c+20, b+16, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto t
	}
	if -1 < au {
		goto u
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if O != 0 {
		b = O
		goto i
	}
	s = b
	t = b
	goto h
v:
	s = b + 4
	t = b
	goto h
t:
	aw = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	Fn64505(m, E, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
u:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		b = P
		goto i
	}
	goto v
q:
	S = i(V)
	m.G0 = x
	w = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 11578268
	*I(p.Add(a, u(w))) = 0
	aC = Fn9026(m, S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aE != 1 {
		goto w
	}
	aF = Fn9042(m, S)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	Fn9043(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = aH
	goto g
w:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn64766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var l, q, aa, ab, ac, r, ad, F, G, K, L, s, ae, N, n, f i
	var c, e, af, ag, O, ah, d, P, Q, ai, t, aj, ak, w, al, R i
	var o, x, am, S, T, U, an, ao, ap, aq, y, V, z, ar, as, A i
	var W, C, g, D, X, Y, Z, k i
	var at, E j
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = l
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 512, 4)))
	if u(l1) < u(q+4) {
		k = l
		goto a
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 516, 2))) = h(aa)
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 518, 2))) = h(ab)
	if q == 0 {
		goto f
	}
	base.MemoryCopy(m, l4, l0+4, q)
f:
	ac = *I(p.Add(a, v(u(l4))+512))
	r = ac + 4
	ad = i(*H(p.Add(a, v(u(l4))+516)))
	F = r + ad
	*I(p.Add(a, u(l7))) = F
	if u(F) <= u(l1) {
		goto g
	}
	G = 0
	*I(p.Add(a, u(l7))) = G
	return G
b:
	return 1690
a:
	return k
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if K == L {
		k = l
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	if s == 0 {
		k = l
		goto a
	}
	ae = i(*H(p.Add(a, v(u(l4))+518)))
	N = 0
	n = N
	f = l1 - r
	c = K + 36
	e = l0 + r
h:
	if l2 != 0 {
		O = n
		goto i
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-29)), 0, 1))))
	if af != 0 {
		D = n
		X = f
		Y = e
		goto e
	}
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 2))))
	O = ag
i:
	ah = *I(p.Add(a, u(l5)))
	d = ah + s*l6*24 + O*24
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(P)
	Q = c + -31
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ai != 1 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	t = 0
	*B(p.Add(a, v(u(d))+4)) = b(t)
	*I(p.Add(a, v(u(d))+8)) = t
	*H(p.Add(a, v(u(d))+2)) = h(t)
k:
	o = d + 2
	x = d + 8
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
	if 1 < u(am) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = e
	if P&65535 != 8 {
		goto m
	}
	S = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(S)
	if u(S) <= u(f) {
		goto n
	}
	goto b
o:
	k = Z
	goto a
e:
	Z = 0
	if c == L {
		k = Z
		goto a
	}
	if u(D) < u(s) {
		n = D
		f = X
		c = c + 36
		e = Y
		goto h
	}
	goto o
c:
	D = n + 1
	X = f - g
	Y = e + g
	goto e
j:
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 2))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+aj)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	w = 0
	*I(p.Add(a, v(u(d))+8)) = w
	*H(p.Add(a, v(u(d))+2)) = h(w)
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 2))))
	R = i(u(ak)>>(uint(al)%32)) & 1
	*B(p.Add(a, v(u(d))+4)) = b(R)
	if R != 0 {
		g = w
		goto c
	}
	goto k
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = E
	g = C
	goto c
n:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	C = 8
	E = at
	goto d
l:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 1))))
	if ao != 0 {
		goto p
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-19)), 0, 1))))
	aq = i(*B(p.Add(a, u(Q))))
	if base.B2i32(ae&2 != N)&ap&(aq^1) == 0 {
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = e
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(y)
	if u(f) < u(y) {
		goto b
	}
	g = y
	goto c
m:
	T = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(T)
	if u(f) < u(T) {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-20)), 0, 1))))
	if an == 1 {
		C = 4
		E = base.I64_extend_i32_u(U)
		goto d
	}
	C = 4
	E = base.I64_extend_i32_s(U)
	goto d
q:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-18)), 0, 1))))
	if V != 0 {
		goto r
	}
	z = 2
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = e + z
	if V == 0 {
		goto t
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	A = ar
u:
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(A)
	W = z + A&65535
	if u(f) < u(W) {
		goto b
	}
	g = W
	goto c
r:
	z = 1
	goto s
t:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	A = as
	goto u
}
func Fn65418(m *base.Module, l0 int32) {
	a := m.M
	var F, Z, j, o, e, b, f, q, G, r, k, l, aa, H, s, J i
	var K, t, L, n, N, ab, O, w, x, ac, ad, ae, af, P, h, Q i
	var g, R, T, y, U, z, V, A, W, X, ag, ah, Y, ai, aj, C i
	var D, E, c, d, ak i
	F = 0
	Z = m.G0
	j = Z - 16
	m.G0 = j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(o) {
		C = F
		D = o
		goto c
	}
	b = o
k:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 59 < f {
		goto l
	}
	q = f + -9
	if 29 < u(q) {
		goto f
	}
	if i(1)<<(uint(q)%32)&8388627 != 0 {
		goto m
	}
	if q != 29 {
		goto f
	}
	c = 4
	d = b + 1
a:
	*I(p.Add(a, u(l0))) = c
	ak = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = ak
	*I(p.Add(a, v(u(l0))+4)) = d
	m.G0 = j + 16
	return
d:
	c = 5
	d = E
	goto a
c:
	c = C
	d = D
	goto a
n:
	X = 6
	if -1 < W {
		C = X
		D = b
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 108, 16043876, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	Y = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, 16043876, j+12, b, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	if Y < 1 {
		C = X
		D = b
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = aj
	E = b + Y
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = f
	E = b + 1
	goto d
g:
	W = base.I32_extend8_s(f)
	if u((W+-127)&255) < 162 {
		goto n
	}
	goto b
f:
	if f != 47 {
		goto g
	}
	c = 8
	d = b + 1
	goto a
e:
	c = A
	d = e
	goto a
p:
	c = 9
	d = b + 1
	goto a
m:
	V = b + 1
	if V != e {
		b = V
		goto k
	}
	A = F
	goto e
l:
	switch f + -60 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	switch f + -91 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if f == 124 {
		goto p
	}
	goto g
t:
	x = b + 2
	if u(e) <= u(x) {
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if ac != 117 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad+ae)), 1, 1))))
	if -1 < af {
		goto b
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = P
	h = x
	Q = P
u:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	R = g + -48
	if u(R) < 10 {
		y = R
		goto h
	}
	if 5 < u(g+-97) {
		goto v
	}
	y = g + -87
h:
	U = y + Q<<4
	*I(p.Add(a, v(u(l0))+20)) = U
	z = h + 1
	if u(z) < u(e) {
		h = z
		Q = U
		goto u
	}
	E = z
	goto d
q:
	t = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = t
	L = b + t
	if u(e) <= u(L) {
		c = t
		d = L
		goto a
	}
	n = 1
w:
	N = b + n
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ab != 60 {
		goto i
	}
	if 4 <= u(n) {
		goto i
	}
	O = 1
	w = n + O
	*I(p.Add(a, v(u(l0))+16)) = w
	if u(e) <= u(b+w) {
		A = O
		goto e
	}
	n = w
	goto w
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	K = 1
	c = K
	d = b + K
	goto a
s:
	G = 6
	r = b + 1
	if u(e) <= u(r) {
		c = G
		d = r
		goto a
	}
	k = 1
	l = r
x:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	switch aa + -91 {
	case 0:
		goto y
	default:
		s = k
	case 2:
		goto z
	}
j:
	J = l + 1
	if u(J) < u(e) {
		k = s
		l = J
		goto x
	}
	A = G
	goto e
y:
	s = k + 1
	goto j
z:
	H = k + -1
	if H != 0 {
		s = H
		goto j
	}
	c = 7
	d = l + 1
	goto a
i:
	c = 1
	d = N
	goto a
v:
	T = 5
	if g < 55 {
		c = T
		d = h
		goto a
	}
	if 5 < u(g+-65) {
		c = T
		d = h
		goto a
	}
	y = g + -55
	goto h
o:
	return
}
